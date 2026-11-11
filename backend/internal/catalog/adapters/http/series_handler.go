package http

import (
	"context"
	"github.com/google/uuid"
	"net/http"
	"tecnocable-go/backend/internal/catalog/application"
	"tecnocable-go/backend/internal/catalog/domain"
)

type seriesUseCase interface {
	ListSeries(context.Context, application.Query) ([]domain.Series, error)
	GetSeriesDetail(context.Context, application.Query, string) (domain.SeriesDetail, error)
	GetEpisode(context.Context, application.Query, string) (domain.Episode, error)
	GetNextEpisode(context.Context, application.Query, string) (domain.Episode, error)
	GetSimilarSeries(context.Context, application.Query, string) ([]domain.Series, error)
}

func (handler SeriesHandler) GetNextEpisode(w http.ResponseWriter, r *http.Request) {
	profileID := r.Header.Get("X-Profile-ID")
	if _, err := uuid.Parse(profileID); err != nil {
		writeError(w, 400, "INVALID_PROFILE", "Perfil inválido")
		return
	}
	query, ok := catalogQuery(w, r, handler.access)
	if !ok {
		return
	}
	item, err := handler.service.GetNextEpisode(r.Context(), query, r.PathValue("episode_id"))
	if err != nil {
		writeError(w, 404, "CONTENT_UNAVAILABLE", "No hay siguiente episodio")
		return
	}
	writeJSON(w, 200, map[string]any{"id": item.ID, "title": item.Title, "episode_number": item.EpisodeNumber, "season_number": item.SeasonNumber, "adult": item.Adult})
}

type SeriesHandler struct {
	service seriesUseCase
	access  catalogQueryResolver
}

func NewSeriesHandler(service seriesUseCase, access catalogQueryResolver) SeriesHandler {
	return SeriesHandler{service: service, access: access}
}
func (handler SeriesHandler) Similar(w http.ResponseWriter, r *http.Request) {
	profileID := r.Header.Get("X-Profile-ID")
	if _, err := uuid.Parse(profileID); err != nil {
		writeError(w, 400, "INVALID_PROFILE", "Perfil inválido")
		return
	}
	query, ok := catalogQuery(w, r, handler.access)
	if !ok {
		return
	}
	items, err := handler.service.GetSimilarSeries(r.Context(), query, r.PathValue("series_id"))
	if err != nil {
		writeError(w, 500, "INTERNAL_ERROR", "No pudimos cargar títulos similares")
		return
	}
	payload := make([]map[string]any, 0, len(items))
	for _, item := range items {
		if item.ID == r.PathValue("series_id") {
			continue
		}
		payload = append(payload, seriesPayload(r, item))
	}
	writeJSON(w, 200, map[string]any{"items": payload})
}
func (handler SeriesHandler) List(w http.ResponseWriter, r *http.Request) {
	profileID := r.Header.Get("X-Profile-ID")
	if _, err := uuid.Parse(profileID); err != nil {
		writeError(w, 400, "INVALID_PROFILE", "Perfil inválido")
		return
	}
	query, ok := catalogQuery(w, r, handler.access)
	if !ok {
		return
	}
	query, filtered, err := parseCatalogListQuery(r, query)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_FILTER", "Filtro inválido")
		return
	}
	items, err := handler.service.ListSeries(r.Context(), query)
	if err != nil {
		writeError(w, 500, "INTERNAL_ERROR", "No pudimos cargar las series")
		return
	}
	var genres []string
	if filtered {
		all, err := handler.service.ListSeries(r.Context(), application.Query{CustomerRef: query.CustomerRef, ProfileID: query.ProfileID, AdultVisible: query.AdultVisible, AdultAccess: query.AdultAccess})
		if err != nil {
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "No pudimos cargar los géneros")
			return
		}
		genres = authorizedGenres(all, func(item domain.Series) []string { return item.Genres })
	}
	next := ""
	if filtered && len(items) > query.Limit {
		items = items[:query.Limit]
		next = catalogCursor(query)
	}
	payload := make([]map[string]any, 0, len(items))
	for _, x := range items {
		payload = append(payload, seriesPayload(r, x))
	}
	result := map[string]any{"items": payload}
	if filtered {
		result["next_cursor"] = next
		result["available_genres"] = genres
	}
	writeJSON(w, 200, result)
}

func (handler SeriesHandler) Get(w http.ResponseWriter, r *http.Request) {
	profileID := r.Header.Get("X-Profile-ID")
	if _, err := uuid.Parse(profileID); err != nil {
		writeError(w, 400, "INVALID_PROFILE", "Perfil inválido")
		return
	}
	query, ok := catalogQuery(w, r, handler.access)
	if !ok {
		return
	}
	item, err := handler.service.GetSeriesDetail(r.Context(), query, r.PathValue("series_id"))
	if err != nil {
		writeError(w, 404, "CONTENT_UNAVAILABLE", "Serie no disponible")
		return
	}
	seasons := make([]map[string]any, 0, len(item.Seasons))
	for _, season := range item.Seasons {
		episodes := make([]map[string]any, 0, len(season.Episodes))
		for _, episode := range season.Episodes {
			episodes = append(episodes, episodePayload(r, episode))
		}
		seasons = append(seasons, map[string]any{"id": season.ID, "season_number": season.Number, "title": season.Title, "episodes": episodes})
	}
	payload := seriesPayload(r, item.Series)
	payload["seasons"] = seasons
	writeJSON(w, 200, payload)
}
func (handler SeriesHandler) GetEpisode(w http.ResponseWriter, r *http.Request) {
	profileID := r.Header.Get("X-Profile-ID")
	if _, err := uuid.Parse(profileID); err != nil {
		writeError(w, 400, "INVALID_PROFILE", "Perfil inválido")
		return
	}
	query, ok := catalogQuery(w, r, handler.access)
	if !ok {
		return
	}
	item, err := handler.service.GetEpisode(r.Context(), query, r.PathValue("episode_id"))
	if err != nil {
		writeError(w, 404, "CONTENT_UNAVAILABLE", "Episodio no disponible")
		return
	}
	writeJSON(w, 200, episodePayload(r, item))
}

func seriesPayload(request *http.Request, item domain.Series) map[string]any {
	typed, legacy := requestTrailerPayload(request, item.TrailerURL)
	payload := map[string]any{
		"id": item.ID, "title": item.Title, "description": item.Description, "year": item.Year, "age_rating": item.AgeRating, "adult": item.Adult,
		"genres": item.Genres, "cast": item.Cast, "poster_url": absoluteAssetURL(request, item.PosterURL), "backdrop_url": absoluteAssetURL(request, item.BackdropURL),
		"trailer_url": legacy, "trailer": typed, "trailer_preview_url": item.TrailerPreviewURL, "featured": item.Featured, "first_episode_id": item.FirstEpisodeID, "content_advisories": contentAdvisoriesJSON(item.ContentAdvisories),
	}
	if presentation := videoPresentationJSON(item.VideoPresentation); presentation != nil {
		payload["video_presentation"] = presentation
	}
	return payload
}

func episodePayload(request *http.Request, item domain.Episode) map[string]any {
	introStartSeconds, introEndSeconds := int64(0), int64(0)
	if isVerifiedPlaybackSegment(item.IntroDetectionMethod, item.IntroDetectionStatus) && item.IntroEndSeconds > item.IntroStartSeconds {
		introStartSeconds, introEndSeconds = item.IntroStartSeconds, item.IntroEndSeconds
	}
	var creditsStartSeconds any
	if isVerifiedPlaybackSegment(item.CreditsDetectionMethod, item.CreditsDetectionStatus) && item.CreditsStartSeconds > 0 {
		creditsStartSeconds = item.CreditsStartSeconds
	}
	payload := map[string]any{
		"id": item.ID, "season_id": item.SeasonID, "series_id": item.SeriesID, "series_title": item.SeriesTitle,
		"season_number": item.SeasonNumber, "episode_number": item.EpisodeNumber, "title": item.Title, "description": item.Description, "adult": item.Adult, "age_rating": item.AgeRating,
		"runtime_minutes": item.RuntimeMinutes, "thumbnail_url": absoluteAssetURL(request, item.ThumbnailURL), "artwork_url": absoluteAssetURL(request, item.ArtworkURL),
		"intro_start_seconds": introStartSeconds, "intro_end_seconds": introEndSeconds, "credits_start_seconds": creditsStartSeconds, "playable": item.Playable, "content_advisories": contentAdvisoriesJSON(item.ContentAdvisories),
	}
	if presentation := videoPresentationJSON(item.VideoPresentation); presentation != nil {
		payload["video_presentation"] = presentation
	}
	return payload
}

func isVerifiedPlaybackSegment(method, status string) bool {
	return (method == "MANUAL" && status == "CONFIRMED") || (method == "AUTOMATIC" && status == "DETECTED")
}
