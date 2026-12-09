package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	nethttp "net/http"
	"strconv"
	"strings"
	"time"

	"tecnocable-go/backend/internal/admin/application"
	"tecnocable-go/backend/internal/admin/domain"
	"tecnocable-go/backend/internal/platform/httpapi"
	profiledomain "tecnocable-go/backend/internal/profile/domain"
	"tecnocable-go/backend/internal/trailer"
)

type authUseCase interface {
	Login(context.Context, string, string) (application.AdminSession, domain.Admin, error)
	Refresh(context.Context, string) (application.AdminSession, domain.Admin, error)
}

const adminRefreshCookie = "tcgo_admin_refresh"

type contentUseCase interface {
	ListProfileTemplates(context.Context, application.Actor) ([]application.ProfileTemplate, error)
	CreateProfileTemplate(context.Context, application.Actor, application.CreateProfileTemplateCommand) (application.ProfileTemplate, error)
	UpdateProfileTemplate(context.Context, application.Actor, string, application.UpdateProfileTemplateCommand) (application.ProfileTemplate, error)
	SearchMovies(context.Context, application.Actor, string) ([]application.MetadataMovie, error)
	GetMovieMetadata(context.Context, application.Actor, string) (application.MetadataMovie, error)
	SearchSeriesMetadata(context.Context, application.Actor, string) ([]application.MetadataSeries, error)
	GetSeriesMetadata(context.Context, application.Actor, string) (application.MetadataSeries, error)
	ListMovies(context.Context, application.Actor) ([]application.Movie, error)
	CreateMovie(context.Context, application.Actor, application.CreateMovieCommand) (application.Movie, error)
	UpdateMovie(context.Context, application.Actor, string, application.UpdateMovieCommand) (application.Movie, error)
	ListCategories(context.Context, application.Actor) ([]application.Category, error)
	CreateCategory(context.Context, application.Actor, application.CreateCategoryCommand) (application.Category, error)
	UpdateCategory(context.Context, application.Actor, string, application.UpdateCategoryCommand) (application.Category, error)
	ListChannels(context.Context, application.Actor) ([]application.Channel, error)
	CreateChannel(context.Context, application.Actor, application.CreateChannelCommand) (application.Channel, error)
	UpdateChannel(context.Context, application.Actor, string, application.UpdateChannelCommand) (application.Channel, error)
	ListSeries(context.Context, application.Actor) ([]application.Series, error)
	CreateSeries(context.Context, application.Actor, application.CreateSeriesCommand) (application.Series, error)
	UpdateSeries(context.Context, application.Actor, string, application.UpdateSeriesCommand) (application.Series, error)
	ListSeasons(context.Context, application.Actor, string) ([]application.Season, error)
	CreateSeason(context.Context, application.Actor, string, application.CreateSeasonCommand) (application.Season, error)
	UpdateSeason(context.Context, application.Actor, string, application.UpdateSeasonCommand) (application.Season, error)
	ListEpisodes(context.Context, application.Actor, string) ([]application.Episode, error)
	CreateEpisode(context.Context, application.Actor, string, application.CreateEpisodeCommand) (application.Episode, error)
	UpdateEpisode(context.Context, application.Actor, string, application.UpdateEpisodeCommand) (application.Episode, error)
	QueueSeasonIntroDetection(context.Context, application.Actor, string) error
	GetIntroDetectionProgress(context.Context, application.Actor, string) (application.IntroDetectionProgress, error)
	GetMarkerAnalysisProgress(context.Context, application.Actor, string, string) (application.MarkerAnalysisProgress, error)
	ListMarkerCertifications(context.Context, application.Actor, string, string) ([]application.MarkerCertificationAudit, error)
	ReviewMarkerCertification(context.Context, application.Actor, string, string, application.MarkerCertificationReviewCommand) error
	ValidateSource(context.Context, application.Actor, string, string) (application.SourceValidation, error)
	RecaptureThumbnail(context.Context, application.Actor, string, string) (string, error)
	ListMediaProcessing(context.Context, application.Actor, string, string) ([]application.MediaProcessingJob, error)
	RetryMediaProcessing(context.Context, application.Actor, string, string) (application.MediaProcessingQueueResult, error)
	PreviewSource(context.Context, application.Actor, string, string) (application.PlaybackSource, error)
	ArchiveContent(context.Context, application.Actor, string, string) error
	DeleteMovie(context.Context, application.Actor, string) error
	DeleteContent(context.Context, application.Actor, string, string) error
}

func (handler Handler) GetIntroDetectionProgress(w nethttp.ResponseWriter, r *nethttp.Request) {
	progress, err := handler.content.GetIntroDetectionProgress(r.Context(), Actor(r.Context()), r.PathValue("season_id"))
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusOK, progress)
}

// StreamIntroDetectionProgress provides low-latency status updates for Admin.
// The connection is intentionally bounded so reverse proxies and browser tabs
// can reconnect cleanly; the regular JSON endpoint remains a fallback.
func (handler Handler) StreamIntroDetectionProgress(w nethttp.ResponseWriter, r *nethttp.Request) {
	flusher, ok := w.(nethttp.Flusher)
	if !ok {
		writeError(w, nethttp.StatusInternalServerError, "STREAM_UNAVAILABLE", "La conexión en tiempo real no está disponible.")
		return
	}
	actor := Actor(r.Context())
	seasonID := r.PathValue("season_id")
	progress, err := handler.content.GetIntroDetectionProgress(r.Context(), actor, seasonID)
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	if err := writeIntroDetectionProgressEvent(w, progress); err != nil {
		return
	}
	flusher.Flush()
	last, _ := json.Marshal(progress)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()
	deadline := time.NewTimer(25 * time.Second)
	defer deadline.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-deadline.C:
			return
		case <-heartbeat.C:
			if err := writeSSEEvent(w, "heartbeat", map[string]bool{"ok": true}); err != nil {
				return
			}
			flusher.Flush()
		case <-ticker.C:
			next, getErr := handler.content.GetIntroDetectionProgress(r.Context(), actor, seasonID)
			if getErr != nil {
				return
			}
			encoded, marshalErr := json.Marshal(next)
			if marshalErr != nil || string(encoded) == string(last) {
				continue
			}
			if err := writeIntroDetectionProgressEvent(w, next); err != nil {
				return
			}
			last = encoded
			flusher.Flush()
			if next.Status == "COMPLETED" || next.Status == "FAILED" || next.Status == "IDLE" {
				return
			}
		}
	}
}

func writeIntroDetectionProgressEvent(w nethttp.ResponseWriter, progress application.IntroDetectionProgress) error {
	return writeSSEEvent(w, "intro-detection-progress", progress)
}

func (handler Handler) GetMarkerAnalysisProgress(w nethttp.ResponseWriter, r *nethttp.Request) {
	progress, err := handler.content.GetMarkerAnalysisProgress(r.Context(), Actor(r.Context()), processingEntityType(r), r.PathValue("entity_id"))
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusOK, progress)
}

func (handler Handler) ListMarkerCertifications(w nethttp.ResponseWriter, r *nethttp.Request) {
	items, err := handler.content.ListMarkerCertifications(r.Context(), Actor(r.Context()), processingEntityType(r), r.PathValue("entity_id"))
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusOK, map[string]any{"items": items})
}

func (handler Handler) ReviewMarkerCertification(w nethttp.ResponseWriter, r *nethttp.Request) {
	var input application.MarkerCertificationReviewCommand
	if decode(w, r, &input) != nil {
		writeError(w, nethttp.StatusBadRequest, "INVALID_REQUEST", "La decisión de auditoría no es válida.")
		return
	}
	actor := Actor(r.Context())
	actor.RequestID = httpapi.RequestIDFromContext(r.Context())
	if err := handler.content.ReviewMarkerCertification(r.Context(), actor, processingEntityType(r), r.PathValue("entity_id"), input); err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusOK, map[string]bool{"ok": true})
}

func (handler Handler) StreamMarkerAnalysisProgress(w nethttp.ResponseWriter, r *nethttp.Request) {
	flusher, ok := w.(nethttp.Flusher)
	if !ok {
		writeError(w, nethttp.StatusInternalServerError, "STREAM_UNAVAILABLE", "La conexión en tiempo real no está disponible.")
		return
	}
	actor := Actor(r.Context())
	entityType, entityID := processingEntityType(r), r.PathValue("entity_id")
	progress, err := handler.content.GetMarkerAnalysisProgress(r.Context(), actor, entityType, entityID)
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	if err := writeMarkerAnalysisProgressEvent(w, progress); err != nil {
		return
	}
	flusher.Flush()
	last, _ := json.Marshal(progress)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()
	deadline := time.NewTimer(25 * time.Second)
	defer deadline.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-deadline.C:
			return
		case <-heartbeat.C:
			if err := writeSSEEvent(w, "heartbeat", map[string]bool{"ok": true}); err != nil {
				return
			}
			flusher.Flush()
		case <-ticker.C:
			next, getErr := handler.content.GetMarkerAnalysisProgress(r.Context(), actor, entityType, entityID)
			if getErr != nil {
				return
			}
			encoded, marshalErr := json.Marshal(next)
			if marshalErr != nil || string(encoded) == string(last) {
				continue
			}
			if err := writeMarkerAnalysisProgressEvent(w, next); err != nil {
				return
			}
			last = encoded
			flusher.Flush()
			if !next.Active() {
				return
			}
		}
	}
}

func writeMarkerAnalysisProgressEvent(w nethttp.ResponseWriter, progress application.MarkerAnalysisProgress) error {
	return writeSSEEvent(w, "marker-analysis-progress", progress)
}

func writeSSEEvent(w nethttp.ResponseWriter, event string, value any) error {
	payload, err := json.Marshal(value)
	if err != nil {
		return err
	}
	headers := w.Header()
	headers.Set("Content-Type", "text/event-stream")
	headers.Set("Cache-Control", "no-cache, no-transform")
	headers.Set("Connection", "keep-alive")
	_, err = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, payload)
	return err
}

type managementUseCase interface {
	ListAdmins(context.Context, application.Actor) ([]domain.Admin, error)
	CreateAdmin(context.Context, application.Actor, application.CreateAdminCommand) (domain.Admin, error)
	UpdateAdmin(context.Context, application.Actor, string, application.UpdateAdminCommand) (domain.Admin, error)
}

func (handler Handler) ValidateSource(w nethttp.ResponseWriter, r *nethttp.Request) {
	entityType := pathEntityType(r.PathValue("entity_type"))
	result, err := handler.content.ValidateSource(r.Context(), Actor(r.Context()), entityType, r.PathValue("entity_id"))
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusOK, result)
}

func (handler Handler) GetMovieMetadata(w nethttp.ResponseWriter, r *nethttp.Request) {
	item, err := handler.content.GetMovieMetadata(r.Context(), Actor(r.Context()), r.PathValue("provider_id"))
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusOK, item)
}

func (handler Handler) RecaptureThumbnail(w nethttp.ResponseWriter, r *nethttp.Request) {
	entityType := pathEntityType(r.PathValue("entity_type"))
	url, err := handler.content.RecaptureThumbnail(r.Context(), Actor(r.Context()), entityType, r.PathValue("entity_id"))
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, 200, map[string]string{"artwork_url": url})
}

func (handler Handler) ListMediaProcessing(w nethttp.ResponseWriter, r *nethttp.Request) {
	jobs, err := handler.content.ListMediaProcessing(r.Context(), Actor(r.Context()), processingEntityType(r), r.PathValue("entity_id"))
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusOK, map[string]any{"jobs": jobs})
}

func (handler Handler) RetryMediaProcessing(w nethttp.ResponseWriter, r *nethttp.Request) {
	actor := Actor(r.Context())
	actor.RequestID = httpapi.RequestIDFromContext(r.Context())
	result, err := handler.content.RetryMediaProcessing(r.Context(), actor, processingEntityType(r), r.PathValue("entity_id"))
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusAccepted, result)
}

func processingEntityType(r *nethttp.Request) string {
	if strings.Contains(r.URL.Path, "/movies/") {
		return "MOVIE"
	}
	if strings.Contains(r.URL.Path, "/episodes/") {
		return "EPISODE"
	}
	return pathEntityType(r.PathValue("entity_type"))
}

func (handler Handler) PreviewSource(w nethttp.ResponseWriter, r *nethttp.Request) {
	entityType := pathEntityType(r.PathValue("entity_type"))
	source, err := handler.content.PreviewSource(r.Context(), Actor(r.Context()), entityType, r.PathValue("entity_id"))
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, 200, map[string]string{"url": source.URL, "type": source.Type})
}
func (handler Handler) ArchiveContent(w nethttp.ResponseWriter, r *nethttp.Request) {
	entityType := pathEntityType(r.PathValue("entity_type"))
	actor := Actor(r.Context())
	actor.RequestID = httpapi.RequestIDFromContext(r.Context())
	if err := handler.content.ArchiveContent(r.Context(), actor, entityType, r.PathValue("entity_id")); err != nil {
		writeUseCaseError(w, err)
		return
	}
	w.WriteHeader(nethttp.StatusNoContent)
}

func (handler Handler) DeleteMovie(w nethttp.ResponseWriter, r *nethttp.Request) {
	actor := Actor(r.Context())
	actor.RequestID = httpapi.RequestIDFromContext(r.Context())
	if err := handler.content.DeleteMovie(r.Context(), actor, r.PathValue("movie_id")); err != nil {
		writeUseCaseError(w, err)
		return
	}
	w.WriteHeader(nethttp.StatusNoContent)
}

func (handler Handler) DeleteChannel(w nethttp.ResponseWriter, r *nethttp.Request) {
	actor := Actor(r.Context())
	actor.RequestID = httpapi.RequestIDFromContext(r.Context())
	if err := handler.content.DeleteContent(r.Context(), actor, "CHANNEL", r.PathValue("channel_id")); err != nil {
		writeUseCaseError(w, err)
		return
	}
	w.WriteHeader(nethttp.StatusNoContent)
}

func (handler Handler) ArchiveChannel(w nethttp.ResponseWriter, r *nethttp.Request) {
	actor := Actor(r.Context())
	actor.RequestID = httpapi.RequestIDFromContext(r.Context())
	if err := handler.content.ArchiveContent(r.Context(), actor, "CHANNEL", r.PathValue("channel_id")); err != nil {
		writeUseCaseError(w, err)
		return
	}
	w.WriteHeader(nethttp.StatusNoContent)
}

func (handler Handler) DeleteContent(w nethttp.ResponseWriter, r *nethttp.Request) {
	actor := Actor(r.Context())
	actor.RequestID = httpapi.RequestIDFromContext(r.Context())
	entityType := pathEntityType(r.PathValue("entity_type"))
	if err := handler.content.DeleteContent(r.Context(), actor, entityType, r.PathValue("entity_id")); err != nil {
		writeUseCaseError(w, err)
		return
	}
	w.WriteHeader(nethttp.StatusNoContent)
}

func pathEntityType(value string) string {
	return map[string]string{
		"movies": "MOVIE", "channels": "CHANNEL", "categories": "CATEGORY",
		"series": "SERIES", "seasons": "SEASON", "episodes": "EPISODE",
	}[value]
}

func (handler Handler) ListSeries(w nethttp.ResponseWriter, r *nethttp.Request) {
	items, err := handler.content.ListSeries(r.Context(), Actor(r.Context()))
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": items})
}
func (handler Handler) CreateSeries(w nethttp.ResponseWriter, r *nethttp.Request) {
	var input application.CreateSeriesCommand
	if decode(w, r, &input) != nil {
		writeError(w, 400, "INVALID_REQUEST", "Datos de serie inválidos")
		return
	}
	item, err := handler.content.CreateSeries(r.Context(), Actor(r.Context()), input)
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, 201, item)
}
func (handler Handler) UpdateSeries(w nethttp.ResponseWriter, r *nethttp.Request) {
	var input application.UpdateSeriesCommand
	if decode(w, r, &input) != nil {
		writeError(w, 400, "INVALID_REQUEST", "Datos de serie inválidos")
		return
	}
	item, err := handler.content.UpdateSeries(r.Context(), Actor(r.Context()), r.PathValue("series_id"), input)
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, 200, item)
}
func (handler Handler) ListSeasons(w nethttp.ResponseWriter, r *nethttp.Request) {
	items, err := handler.content.ListSeasons(r.Context(), Actor(r.Context()), r.PathValue("series_id"))
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": items})
}
func (handler Handler) CreateSeason(w nethttp.ResponseWriter, r *nethttp.Request) {
	var input application.CreateSeasonCommand
	if decode(w, r, &input) != nil {
		writeError(w, 400, "INVALID_REQUEST", "Datos de temporada inválidos")
		return
	}
	item, err := handler.content.CreateSeason(r.Context(), Actor(r.Context()), r.PathValue("series_id"), input)
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, 201, item)
}
func (handler Handler) UpdateSeason(w nethttp.ResponseWriter, r *nethttp.Request) {
	var input application.UpdateSeasonCommand
	if decode(w, r, &input) != nil {
		writeError(w, 400, "INVALID_REQUEST", "Datos de temporada inválidos")
		return
	}
	item, err := handler.content.UpdateSeason(r.Context(), Actor(r.Context()), r.PathValue("season_id"), input)
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, 200, item)
}
func (handler Handler) ListEpisodes(w nethttp.ResponseWriter, r *nethttp.Request) {
	items, err := handler.content.ListEpisodes(r.Context(), Actor(r.Context()), r.PathValue("season_id"))
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": items})
}
func (handler Handler) CreateEpisode(w nethttp.ResponseWriter, r *nethttp.Request) {
	var input application.CreateEpisodeCommand
	if decode(w, r, &input) != nil {
		writeError(w, 400, "INVALID_REQUEST", "Datos de episodio inválidos")
		return
	}
	item, err := handler.content.CreateEpisode(r.Context(), Actor(r.Context()), r.PathValue("season_id"), input)
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, 201, item)
}
func (handler Handler) UpdateEpisode(w nethttp.ResponseWriter, r *nethttp.Request) {
	var input application.UpdateEpisodeCommand
	if decode(w, r, &input) != nil {
		writeError(w, 400, "INVALID_REQUEST", "Datos de episodio inválidos")
		return
	}
	item, err := handler.content.UpdateEpisode(r.Context(), Actor(r.Context()), r.PathValue("episode_id"), input)
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, 200, item)
}

func (handler Handler) QueueSeasonIntroDetection(w nethttp.ResponseWriter, r *nethttp.Request) {
	actor := Actor(r.Context())
	actor.RequestID = httpapi.RequestIDFromContext(r.Context())
	if err := handler.content.QueueSeasonIntroDetection(r.Context(), actor, r.PathValue("season_id")); err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, nethttp.StatusAccepted, map[string]string{"status": "PENDING"})
}

func (handler Handler) UpdateCategory(response nethttp.ResponseWriter, request *nethttp.Request) {
	var input application.UpdateCategoryCommand
	if decode(response, request, &input) != nil {
		writeError(response, 400, "INVALID_REQUEST", "Datos de categoría inválidos")
		return
	}
	item, err := handler.content.UpdateCategory(request.Context(), Actor(request.Context()), request.PathValue("category_id"), input)
	if err != nil {
		writeUseCaseError(response, err)
		return
	}
	writeJSON(response, nethttp.StatusOK, item)
}

func (handler Handler) ListCategories(response nethttp.ResponseWriter, request *nethttp.Request) {
	items, err := handler.content.ListCategories(request.Context(), Actor(request.Context()))
	if err != nil {
		writeUseCaseError(response, err)
		return
	}
	writeJSON(response, nethttp.StatusOK, map[string]any{"items": items})
}
func (handler Handler) CreateCategory(response nethttp.ResponseWriter, request *nethttp.Request) {
	var input struct {
		Name    string `json:"name"`
		Publish bool   `json:"publish"`
		Adult   bool   `json:"adult"`
		Order   int    `json:"order"`
	}
	if decode(response, request, &input) != nil {
		writeError(response, 400, "INVALID_REQUEST", "Datos de categoría inválidos")
		return
	}
	item, err := handler.content.CreateCategory(request.Context(), Actor(request.Context()), application.CreateCategoryCommand{Name: input.Name, Publish: input.Publish, Adult: input.Adult, Order: input.Order})
	if err != nil {
		writeUseCaseError(response, err)
		return
	}
	writeJSON(response, nethttp.StatusCreated, item)
}
func (handler Handler) ListChannels(response nethttp.ResponseWriter, request *nethttp.Request) {
	items, err := handler.content.ListChannels(request.Context(), Actor(request.Context()))
	if err != nil {
		writeUseCaseError(response, err)
		return
	}
	writeJSON(response, nethttp.StatusOK, map[string]any{"items": items})
}
func (handler Handler) CreateChannel(response nethttp.ResponseWriter, request *nethttp.Request) {
	var input application.CreateChannelCommand
	if err := decode(response, request, &input); err != nil {
		writeRequestDecodeError(response, err, "canal")
		return
	}
	item, err := handler.content.CreateChannel(request.Context(), Actor(request.Context()), input)
	if err != nil {
		writeUseCaseError(response, err)
		return
	}
	writeJSON(response, nethttp.StatusCreated, item)
}
func (handler Handler) UpdateChannel(response nethttp.ResponseWriter, request *nethttp.Request) {
	var input application.UpdateChannelCommand
	if decode(response, request, &input) != nil {
		writeError(response, 400, "INVALID_REQUEST", "Datos de canal inválidos")
		return
	}
	item, err := handler.content.UpdateChannel(request.Context(), Actor(request.Context()), request.PathValue("channel_id"), input)
	if err != nil {
		writeUseCaseError(response, err)
		return
	}
	writeJSON(response, nethttp.StatusOK, item)
}

type Handler struct {
	auth       authUseCase
	content    contentUseCase
	management managementUseCase
}

func NewHandler(auth authUseCase, content contentUseCase) Handler {
	return Handler{auth: auth, content: content}
}

func (handler Handler) WithManagement(management managementUseCase) Handler {
	handler.management = management
	return handler
}

func (handler Handler) ListAdmins(w nethttp.ResponseWriter, r *nethttp.Request) {
	items, err := handler.management.ListAdmins(r.Context(), Actor(r.Context()))
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"items": items})
}
func (handler Handler) CreateAdmin(w nethttp.ResponseWriter, r *nethttp.Request) {
	var input application.CreateAdminCommand
	if decode(w, r, &input) != nil {
		writeError(w, 400, "INVALID_REQUEST", "Datos de administrador inválidos")
		return
	}
	actor := Actor(r.Context())
	actor.RequestID = httpapi.RequestIDFromContext(r.Context())
	item, err := handler.management.CreateAdmin(r.Context(), actor, input)
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, 201, item)
}
func (handler Handler) UpdateAdmin(w nethttp.ResponseWriter, r *nethttp.Request) {
	var input application.UpdateAdminCommand
	if decode(w, r, &input) != nil {
		writeError(w, 400, "INVALID_REQUEST", "Datos de administrador inválidos")
		return
	}
	actor := Actor(r.Context())
	actor.RequestID = httpapi.RequestIDFromContext(r.Context())
	item, err := handler.management.UpdateAdmin(r.Context(), actor, r.PathValue("admin_id"), input)
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, 200, item)
}

func (handler Handler) Login(response nethttp.ResponseWriter, request *nethttp.Request) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decode(response, request, &input); err != nil || strings.TrimSpace(input.Username) == "" || input.Password == "" {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Usuario y contraseña son requeridos")
		return
	}
	session, admin, err := handler.auth.Login(request.Context(), input.Username, input.Password)
	if errors.Is(err, application.ErrInvalidAdminCredentials) {
		writeError(response, nethttp.StatusUnauthorized, "INVALID_CREDENTIALS", "Credenciales inválidas")
		return
	}
	if err != nil {
		writeError(response, nethttp.StatusInternalServerError, "INTERNAL_ERROR", "No pudimos iniciar sesión")
		return
	}
	setAdminRefreshCookie(response, request, session.RefreshToken, session.RefreshExpiresAt)
	writeAdminSession(response, session.AccessToken, admin)
}

func (handler Handler) RefreshSession(response nethttp.ResponseWriter, request *nethttp.Request) {
	cookie, err := request.Cookie(adminRefreshCookie)
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		clearAdminRefreshCookie(response, request)
		writeError(response, nethttp.StatusUnauthorized, "INVALID_ADMIN_SESSION", "Inicia sesión nuevamente")
		return
	}
	session, admin, err := handler.auth.Refresh(request.Context(), cookie.Value)
	if errors.Is(err, application.ErrInvalidAdminSession) {
		clearAdminRefreshCookie(response, request)
		writeError(response, nethttp.StatusUnauthorized, "INVALID_ADMIN_SESSION", "Inicia sesión nuevamente")
		return
	}
	if err != nil {
		writeError(response, nethttp.StatusServiceUnavailable, "AUTH_UNAVAILABLE", "No se pudo renovar la sesión")
		return
	}
	setAdminRefreshCookie(response, request, session.RefreshToken, session.RefreshExpiresAt)
	writeAdminSession(response, session.AccessToken, admin)
}

func (handler Handler) Logout(response nethttp.ResponseWriter, request *nethttp.Request) {
	clearAdminRefreshCookie(response, request)
	response.WriteHeader(nethttp.StatusNoContent)
}

func writeAdminSession(response nethttp.ResponseWriter, accessToken string, admin domain.Admin) {
	response.Header().Set("Cache-Control", "no-store")
	writeJSON(response, nethttp.StatusOK, map[string]any{"access_token": accessToken, "admin": map[string]any{"id": admin.ID, "username": admin.Username, "role": admin.Role}})
}

func setAdminRefreshCookie(response nethttp.ResponseWriter, request *nethttp.Request, token string, expiresAt time.Time) {
	nethttp.SetCookie(response, &nethttp.Cookie{
		Name: adminRefreshCookie, Value: token, Path: "/v1/admin/auth", Expires: expiresAt,
		HttpOnly: true, Secure: request.TLS != nil || strings.EqualFold(request.Header.Get("X-Forwarded-Proto"), "https"),
		SameSite: nethttp.SameSiteStrictMode,
	})
}

func clearAdminRefreshCookie(response nethttp.ResponseWriter, request *nethttp.Request) {
	nethttp.SetCookie(response, &nethttp.Cookie{
		Name: adminRefreshCookie, Path: "/v1/admin/auth", MaxAge: -1, Expires: time.Unix(1, 0),
		HttpOnly: true, Secure: request.TLS != nil || strings.EqualFold(request.Header.Get("X-Forwarded-Proto"), "https"),
		SameSite: nethttp.SameSiteStrictMode,
	})
}

func (handler Handler) SearchMetadata(response nethttp.ResponseWriter, request *nethttp.Request) {
	actor := Actor(request.Context())
	actor.RequestID = httpapi.RequestIDFromContext(request.Context())
	items, err := handler.content.SearchMovies(request.Context(), actor, request.URL.Query().Get("q"))
	if err != nil {
		writeUseCaseError(response, err)
		return
	}
	writeJSON(response, nethttp.StatusOK, map[string]any{"items": items})
}

func (handler Handler) SearchSeriesMetadata(response nethttp.ResponseWriter, request *nethttp.Request) {
	items, err := handler.content.SearchSeriesMetadata(request.Context(), Actor(request.Context()), request.URL.Query().Get("q"))
	if err != nil {
		writeUseCaseError(response, err)
		return
	}
	writeJSON(response, nethttp.StatusOK, map[string]any{"items": items})
}

func (handler Handler) GetSeriesMetadata(response nethttp.ResponseWriter, request *nethttp.Request) {
	item, err := handler.content.GetSeriesMetadata(request.Context(), Actor(request.Context()), request.PathValue("provider_id"))
	if err != nil {
		writeUseCaseError(response, err)
		return
	}
	writeJSON(response, nethttp.StatusOK, item)
}

func (handler Handler) ListMovies(response nethttp.ResponseWriter, request *nethttp.Request) {
	items, err := handler.content.ListMovies(request.Context(), Actor(request.Context()))
	if err != nil {
		writeUseCaseError(response, err)
		return
	}
	writeJSON(response, nethttp.StatusOK, map[string]any{"items": items})
}

func (handler Handler) CreateMovie(response nethttp.ResponseWriter, request *nethttp.Request) {
	var input application.CreateMovieCommand
	if err := decode(response, request, &input); err != nil {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Datos de película inválidos")
		return
	}
	actor := Actor(request.Context())
	actor.RequestID = httpapi.RequestIDFromContext(request.Context())
	movie, err := handler.content.CreateMovie(request.Context(), actor, input)
	if err != nil {
		writeUseCaseError(response, err)
		return
	}
	writeJSON(response, nethttp.StatusCreated, movie)
}
func (handler Handler) UpdateMovie(response nethttp.ResponseWriter, request *nethttp.Request) {
	var input application.UpdateMovieCommand
	if decode(response, request, &input) != nil {
		writeError(response, 400, "INVALID_REQUEST", "Datos de película inválidos")
		return
	}
	actor := Actor(request.Context())
	actor.RequestID = httpapi.RequestIDFromContext(request.Context())
	item, err := handler.content.UpdateMovie(request.Context(), actor, request.PathValue("movie_id"), input)
	if err != nil {
		writeUseCaseError(response, err)
		return
	}
	writeJSON(response, nethttp.StatusOK, item)
}

func (handler Handler) ListProfileTemplates(response nethttp.ResponseWriter, request *nethttp.Request) {
	items, err := handler.content.ListProfileTemplates(request.Context(), Actor(request.Context()))
	if err != nil {
		writeUseCaseError(response, err)
		return
	}
	writeJSON(response, nethttp.StatusOK, map[string]any{"items": items})
}

func (handler Handler) CreateProfileTemplate(response nethttp.ResponseWriter, request *nethttp.Request) {
	var command application.CreateProfileTemplateCommand
	if err := decode(response, request, &command); err != nil {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Datos de plantilla inválidos")
		return
	}
	actor := Actor(request.Context())
	actor.RequestID = httpapi.RequestIDFromContext(request.Context())
	template, err := handler.content.CreateProfileTemplate(request.Context(), actor, command)
	if err != nil {
		writeUseCaseError(response, err)
		return
	}
	writeJSON(response, nethttp.StatusCreated, template)
}

func (handler Handler) UpdateProfileTemplate(response nethttp.ResponseWriter, request *nethttp.Request) {
	var command application.UpdateProfileTemplateCommand
	if err := decode(response, request, &command); err != nil {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Datos de plantilla inválidos")
		return
	}
	actor := Actor(request.Context())
	actor.RequestID = httpapi.RequestIDFromContext(request.Context())
	template, err := handler.content.UpdateProfileTemplate(request.Context(), actor, request.PathValue("template_id"), command)
	if err != nil {
		writeUseCaseError(response, err)
		return
	}
	writeJSON(response, nethttp.StatusOK, template)
}

func decode(response nethttp.ResponseWriter, request *nethttp.Request, target any) error {
	decoder := json.NewDecoder(nethttp.MaxBytesReader(response, request.Body, 32*1024))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}

func writeRequestDecodeError(response nethttp.ResponseWriter, err error, resource string) {
	var typeError *json.UnmarshalTypeError
	if errors.As(err, &typeError) {
		field := requestJSONFieldName(typeError.Field)
		if field != "" {
			writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "El campo "+field+" tiene un tipo inválido")
			return
		}
	}
	const unknownFieldPrefix = "json: unknown field "
	if raw := strings.TrimPrefix(err.Error(), unknownFieldPrefix); raw != err.Error() {
		if field, unquoteErr := strconv.Unquote(raw); unquoteErr == nil && field != "" {
			writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Campo no permitido: "+field)
			return
		}
	}
	writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "El JSON del "+resource+" es inválido")
}

func requestJSONFieldName(field string) string {
	switch field {
	case "CategoryID":
		return "category_id"
	default:
		return field
	}
}
func writeUseCaseError(response nethttp.ResponseWriter, err error) {
	switch {
	case errors.Is(err, application.ErrForbidden):
		writeError(response, nethttp.StatusForbidden, "FORBIDDEN", "No tienes permiso para esta acción")
	case errors.Is(err, profiledomain.ErrInvalidTemplate):
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Datos de plantilla inválidos")
	case errors.Is(err, application.ErrProfileTemplateNotFound):
		writeError(response, nethttp.StatusNotFound, "NOT_FOUND", "Plantilla no encontrada")
	case errors.Is(err, trailer.ErrInvalid):
		writeError(response, nethttp.StatusBadRequest, "INVALID_TRAILER", "Enlace de tráiler inválido")
	case errors.Is(err, application.ErrInvalidPlayback):
		writeError(response, nethttp.StatusBadRequest, "INVALID_PLAYBACK_SOURCE", "Usa una URL HTTPS para fuentes públicas. Las URL HTTP solo se admiten para fuentes privadas autorizadas")
	case errors.Is(err, application.ErrSourceNotValid):
		writeError(response, nethttp.StatusConflict, "SOURCE_NOT_VALID", "Valida la fuente antes de publicar")
	case errors.Is(err, application.ErrAgeRatingUnverified):
		writeError(response, nethttp.StatusConflict, "AGE_RATING_UNVERIFIED", "Revisa la clasificación por edades antes de publicar")
	case errors.Is(err, application.ErrRatingReviewRequired):
		writeError(response, nethttp.StatusBadRequest, "RATING_REVIEW_REQUIRED", "Elige una edad válida y escribe el motivo de la revisión editorial")
	case errors.Is(err, application.ErrRatingCandidateStale):
		writeError(response, nethttp.StatusConflict, "RATING_CANDIDATE_STALE", "La certificación cambió o ya no coincide. Reconsulta la ficha antes de confirmar")
	case errors.Is(err, application.ErrMetadataUnavailable):
		writeError(response, nethttp.StatusServiceUnavailable, "METADATA_UNAVAILABLE", "No se pudo consultar la información de películas y series. Revisa la conexión del servidor e inténtalo nuevamente")
	case errors.Is(err, application.ErrSeriesNotPlayable):
		writeError(response, nethttp.StatusConflict, "SERIES_NOT_PLAYABLE", "Publica y valida al menos un episodio antes de publicar la serie")
	case errors.Is(err, application.ErrInvalidThumbnailInterval):
		writeError(response, nethttp.StatusBadRequest, "INVALID_THUMBNAIL_INTERVAL", "El intervalo de miniatura debe estar entre 5 y 1440 minutos")
	case errors.Is(err, application.ErrContentInUse):
		writeError(response, nethttp.StatusConflict, "CONTENT_IN_USE", "Elimina o mueve primero el contenido relacionado")
	case errors.Is(err, application.ErrUnsupportedContentType):
		writeError(response, nethttp.StatusBadRequest, "UNSUPPORTED_CONTENT_TYPE", "Tipo de contenido no permitido")
	case strings.Contains(err.Error(), "episodes_season_id_episode_number_key"):
		writeError(response, nethttp.StatusConflict, "DUPLICATE_EPISODE", "Ese número de episodio ya existe. Ábrelo y pega el enlace ahí, no lo crees otra vez.")
	default:
		slog.Error("admin content request failed", "error", err)
		writeError(response, nethttp.StatusBadRequest, "CONTENT_ERROR", "No se pudo guardar el contenido")
	}
}
func writeError(response nethttp.ResponseWriter, status int, code, message string) {
	writeJSON(response, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}
func writeJSON(response nethttp.ResponseWriter, status int, value any) {
	response.Header().Set("Cache-Control", "no-store")
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}
