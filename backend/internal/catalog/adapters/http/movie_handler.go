package http

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"tecnocable-go/backend/internal/catalog/application"
	"tecnocable-go/backend/internal/catalog/domain"
	"tecnocable-go/backend/internal/trailer"
)

type movieUseCase interface {
	ListMovies(context.Context, application.Query) ([]domain.Movie, error)
	GetMovie(context.Context, application.Query, string) (domain.Movie, error)
	ListTopMovies(context.Context, application.Query, int) ([]domain.RankedMovie, error)
}

func (handler MovieHandler) Top(response http.ResponseWriter, request *http.Request) {
	profileID := request.Header.Get("X-Profile-ID")
	if _, err := uuid.Parse(profileID); err != nil {
		writeError(response, http.StatusBadRequest, "INVALID_PROFILE", "Perfil inválido")
		return
	}
	limit := 10
	if rawLimit := request.URL.Query().Get("limit"); rawLimit != "" {
		parsedLimit, err := strconv.Atoi(rawLimit)
		if err != nil {
			writeError(response, http.StatusBadRequest, "INVALID_LIMIT", "Límite inválido")
			return
		}
		limit = parsedLimit
	}
	query, ok := catalogQuery(response, request, handler.access)
	if !ok {
		return
	}
	items, err := handler.movies.ListTopMovies(request.Context(), query, limit)
	if err != nil {
		writeError(response, http.StatusInternalServerError, "INTERNAL_ERROR", "No pudimos cargar las películas más vistas")
		return
	}
	payload := make([]map[string]any, 0, len(items))
	for _, item := range items {
		entry := movieJSON(request, item.Movie)
		entry["rank"] = item.Rank
		entry["view_count"] = item.ViewCount
		payload = append(payload, entry)
	}
	writeJSON(response, http.StatusOK, map[string]any{"items": payload})
}

type MovieHandler struct {
	movies movieUseCase
	access catalogQueryResolver
}

func NewMovieHandler(movies movieUseCase, access catalogQueryResolver) MovieHandler {
	return MovieHandler{movies: movies, access: access}
}

func (handler MovieHandler) List(response http.ResponseWriter, request *http.Request) {
	profileID := request.Header.Get("X-Profile-ID")
	if _, err := uuid.Parse(profileID); err != nil {
		writeError(response, http.StatusBadRequest, "INVALID_PROFILE", "Perfil inválido")
		return
	}
	query, ok := catalogQuery(response, request, handler.access)
	if !ok {
		return
	}
	query, filtered, err := parseCatalogListQuery(request, query)
	if err != nil {
		writeError(response, http.StatusBadRequest, "INVALID_FILTER", "Filtro inválido")
		return
	}
	movies, err := handler.movies.ListMovies(request.Context(), query)
	if err != nil {
		writeError(response, http.StatusInternalServerError, "INTERNAL_ERROR", "No pudimos cargar las películas")
		return
	}
	var genres []string
	if filtered {
		all, err := handler.movies.ListMovies(request.Context(), application.Query{CustomerRef: query.CustomerRef, ProfileID: query.ProfileID, AdultVisible: query.AdultVisible, AdultAccess: query.AdultAccess})
		if err != nil {
			writeError(response, http.StatusInternalServerError, "INTERNAL_ERROR", "No pudimos cargar los géneros")
			return
		}
		genres = authorizedGenres(all, func(movie domain.Movie) []string { return movie.Genres })
	}
	next := ""
	if filtered && len(movies) > query.Limit {
		movies = movies[:query.Limit]
		next = catalogCursor(query)
	}
	items := make([]map[string]any, 0, len(movies))
	for _, movie := range movies {
		items = append(items, movieJSON(request, movie))
	}
	result := map[string]any{"items": items}
	if filtered {
		result["next_cursor"] = next
		result["available_genres"] = genres
	}
	writeJSON(response, http.StatusOK, result)
}

type listCursor struct {
	Search string `json:"q"`
	Genre  string `json:"genre"`
	Offset int    `json:"offset"`
}

func parseCatalogListQuery(request *http.Request, query application.Query) (application.Query, bool, error) {
	values := request.URL.Query()
	for _, key := range []string{"q", "genre", "limit", "cursor"} {
		if len(values[key]) > 1 {
			return query, false, errors.New("duplicate parameter")
		}
	}
	query.Search = strings.TrimSpace(values.Get("q"))
	query.Genre = strings.TrimSpace(values.Get("genre"))
	if query.Search != "" && (utf8.RuneCountInString(query.Search) < 2 || utf8.RuneCountInString(query.Search) > 80) {
		return query, false, errors.New("invalid search")
	}
	if _, present := values["genre"]; present && (query.Genre == "" || utf8.RuneCountInString(query.Genre) > 80) {
		return query, false, errors.New("invalid genre")
	}
	filtered := query.Search != "" || query.Genre != "" || values.Has("limit") || values.Has("cursor")
	if !filtered {
		return query, false, nil
	}
	query.Limit = 24
	if values.Has("limit") {
		limit, err := strconv.Atoi(values.Get("limit"))
		if err != nil || limit < 1 || limit > 24 {
			return query, false, errors.New("invalid limit")
		}
		query.Limit = limit
	}
	if values.Has("cursor") {
		raw, err := base64.RawURLEncoding.DecodeString(values.Get("cursor"))
		if err != nil || len(raw) > 512 {
			return query, false, errors.New("invalid cursor")
		}
		var cursor listCursor
		if json.Unmarshal(raw, &cursor) != nil || cursor.Search != query.Search || cursor.Genre != query.Genre || cursor.Offset < 1 || cursor.Offset > 100000 {
			return query, false, errors.New("invalid cursor")
		}
		query.Offset = cursor.Offset
	}
	return query, true, nil
}

func catalogCursor(query application.Query) string {
	raw, _ := json.Marshal(listCursor{Search: query.Search, Genre: query.Genre, Offset: query.Offset + query.Limit})
	return base64.RawURLEncoding.EncodeToString(raw)
}

func authorizedGenres[T any](items []T, genres func(T) []string) []string {
	seen := map[string]string{}
	for _, item := range items {
		for _, raw := range genres(item) {
			name := strings.TrimSpace(raw)
			key := strings.ToLower(name)
			if name != "" && seen[key] == "" {
				seen[key] = name
			}
		}
	}
	result := make([]string, 0, len(seen))
	for _, name := range seen {
		result = append(result, name)
	}
	sort.Slice(result, func(i, j int) bool { return strings.ToLower(result[i]) < strings.ToLower(result[j]) })
	return result
}

func (handler MovieHandler) Get(response http.ResponseWriter, request *http.Request) {
	profileID, movieID := request.Header.Get("X-Profile-ID"), request.PathValue("movie_id")
	if _, err := uuid.Parse(profileID); err != nil {
		writeError(response, http.StatusBadRequest, "INVALID_PROFILE", "Perfil inválido")
		return
	}
	if _, err := uuid.Parse(movieID); err != nil {
		writeError(response, http.StatusBadRequest, "INVALID_MOVIE", "Película inválida")
		return
	}
	query, ok := catalogQuery(response, request, handler.access)
	if !ok {
		return
	}
	movie, err := handler.movies.GetMovie(request.Context(), query, movieID)
	if err != nil {
		writeError(response, http.StatusNotFound, "CONTENT_UNAVAILABLE", "Película no disponible")
		return
	}
	writeJSON(response, http.StatusOK, movieJSON(request, movie))
}

func movieJSON(request *http.Request, movie domain.Movie) map[string]any {
	typed, legacy := requestTrailerPayload(request, movie.TrailerURL)
	payload := map[string]any{
		"id": movie.ID, "imdb_id": movie.IMDbID, "title": movie.Title, "original_title": movie.OriginalTitle,
		"description": movie.Description, "year": movie.Year, "runtime_minutes": movie.RuntimeMinutes,
		"age_rating": movie.AgeRating, "adult": movie.Adult, "genres": movie.Genres, "cast": movie.Cast, "director": movie.Director,
		"poster_url": absoluteAssetURL(request, movie.PosterURL), "backdrop_url": absoluteAssetURL(request, movie.BackdropURL), "artwork_url": absoluteAssetURL(request, movie.ArtworkURL), "trailer_url": legacy, "trailer": typed, "trailer_preview_url": movie.TrailerPreviewURL,
		"imdb_rating": movie.IMDbRating, "imdb_vote_count": movie.IMDbVoteCount, "featured": movie.Featured,
		"content_advisories": contentAdvisoriesJSON(movie.ContentAdvisories),
	}
	if presentation := videoPresentationJSON(movie.VideoPresentation); presentation != nil {
		payload["video_presentation"] = presentation
	}
	return payload
}

func trailerPayload(raw *string) (map[string]any, *string) {
	if raw == nil {
		return nil, nil
	}
	parsed := trailer.FromStored(*raw)
	if parsed == nil {
		return nil, nil
	}
	return map[string]any{"provider": parsed.Provider, "video_id": parsed.VideoID, "url": parsed.URL, "status": parsed.Status}, parsed.LegacyURL()
}
