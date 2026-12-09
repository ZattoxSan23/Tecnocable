package http

import (
	"context"
	"encoding/json"
	"errors"
	nethttp "net/http"
	"time"

	authhttp "tecnocable-go/backend/internal/auth/adapters/http"
	"tecnocable-go/backend/internal/playback/application"
	"tecnocable-go/backend/internal/playback/domain"
)

type playbackUseCase interface {
	Create(context.Context, application.CreateCommand) (domain.Info, error)
	Heartbeat(context.Context, string, string, ...string) error
	Release(context.Context, string, string) error
}

type Handler struct{ playback playbackUseCase }

func NewHandler(playback playbackUseCase) Handler { return Handler{playback: playback} }

type createRequest struct {
	ProfileID string `json:"profile_id"`
	Content   struct {
		Type domain.ContentType `json:"type"`
		ID   string             `json:"id"`
	} `json:"content"`
	ParentalGrant *string `json:"parental_grant"`
}

func (handler Handler) Create(response nethttp.ResponseWriter, request *nethttp.Request) {
	var input createRequest
	decoder := json.NewDecoder(nethttp.MaxBytesReader(response, request.Body, 8*1024))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || !validUUID(input.ProfileID) || !validUUID(input.Content.ID) || !validContentType(input.Content.Type) {
		writeError(response, nethttp.StatusBadRequest, "INVALID_REQUEST", "Solicitud de reproducción inválida")
		return
	}
	parentalGrant := ""
	if input.ParentalGrant != nil {
		parentalGrant = *input.ParentalGrant
	}
	info, err := handler.playback.Create(request.Context(), application.CreateCommand{CustomerRef: authhttp.CustomerRef(request.Context()), ProfileID: input.ProfileID, ContentType: input.Content.Type, ContentID: input.Content.ID, ParentalGrant: parentalGrant})
	if err != nil {
		writePlaybackError(response, err)
		return
	}
	payload := map[string]any{
		"playback_id": info.ID, "url": info.URL, "protocol": info.Protocol,
		"expires_at":                 info.ExpiresAt.UTC().Format(time.RFC3339),
		"heartbeat_interval_seconds": max(1, int64(info.HeartbeatInterval.Seconds())),
	}
	if info.Preview != nil {
		payload["preview_thumbnails"] = map[string]any{
			"vtt_url": info.Preview.VTTURL, "interval_seconds": info.Preview.IntervalSeconds,
			"tile_width": info.Preview.TileWidth, "tile_height": info.Preview.TileHeight,
		}
	}
	if info.VideoPresentation.Resolution != "" || info.VideoPresentation.DynamicRange != "" {
		var resolution, dynamicRange any
		if info.VideoPresentation.Resolution != "" {
			resolution = info.VideoPresentation.Resolution
		}
		if info.VideoPresentation.DynamicRange != "" {
			dynamicRange = info.VideoPresentation.DynamicRange
		}
		payload["video_presentation"] = map[string]any{"resolution": resolution, "dynamic_range": dynamicRange}
	}
	if len(info.Subtitles) > 0 {
		subtitles := make([]map[string]any, 0, len(info.Subtitles))
		for _, subtitle := range info.Subtitles {
			subtitles = append(subtitles, map[string]any{
				"id": subtitle.ID, "label": subtitle.Label, "language": subtitle.Language,
				"url": subtitle.URL, "mime_type": subtitle.MIMEType,
				"default": subtitle.Default, "forced": subtitle.Forced,
			})
		}
		payload["subtitle_tracks"] = subtitles
	}
	writeJSON(response, nethttp.StatusCreated, payload)
}

func (handler Handler) Heartbeat(response nethttp.ResponseWriter, request *nethttp.Request) {
	playbackID := request.PathValue("playback_id")
	if !validUUID(playbackID) {
		writeError(response, nethttp.StatusBadRequest, "INVALID_PLAYBACK", "Playback inválido")
		return
	}
	if err := handler.playback.Heartbeat(request.Context(), authhttp.CustomerRef(request.Context()), playbackID, request.Header.Get("X-Parental-Grant")); err != nil {
		writePlaybackError(response, err)
		return
	}
	response.WriteHeader(nethttp.StatusNoContent)
}

func (handler Handler) Release(response nethttp.ResponseWriter, request *nethttp.Request) {
	playbackID := request.PathValue("playback_id")
	if !validUUID(playbackID) {
		writeError(response, nethttp.StatusBadRequest, "INVALID_PLAYBACK", "Playback inválido")
		return
	}
	if err := handler.playback.Release(request.Context(), authhttp.CustomerRef(request.Context()), playbackID); err != nil && !errors.Is(err, application.ErrPlaybackNotFound) {
		writePlaybackError(response, err)
		return
	}
	response.WriteHeader(nethttp.StatusNoContent)
}

func writePlaybackError(response nethttp.ResponseWriter, err error) {
	switch {
	case errors.Is(err, application.ErrConcurrentStreamLimit):
		writeError(response, nethttp.StatusConflict, "CONCURRENT_STREAM_LIMIT", "Se alcanzó el límite de pantallas")
	case errors.Is(err, application.ErrParentalAuthorizationRequired):
		writeError(response, nethttp.StatusForbidden, "PARENTAL_AUTHORIZATION_REQUIRED", "Se requiere autorización parental")
	case errors.Is(err, application.ErrParentalSetupRequired):
		writeError(response, nethttp.StatusForbidden, "PARENTAL_SETUP_REQUIRED", "Se requiere configurar un PIN parental")
	case errors.Is(err, application.ErrCustomerInactive), errors.Is(err, application.ErrUnauthorized):
		writeError(response, nethttp.StatusForbidden, "UNAUTHORIZED", "Servicio no autorizado")
	case errors.Is(err, application.ErrContentUnavailable):
		writeError(response, nethttp.StatusNotFound, "CONTENT_UNAVAILABLE", "Contenido no disponible")
	case errors.Is(err, application.ErrPlaybackNotFound):
		writeError(response, nethttp.StatusNotFound, "PLAYBACK_NOT_FOUND", "Playback no encontrado")
	default:
		writeError(response, nethttp.StatusInternalServerError, "INTERNAL_ERROR", "No pudimos completar la reproducción")
	}
}
