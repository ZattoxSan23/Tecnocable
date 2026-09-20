package http

import (
	"context"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"tecnocable-go/backend/internal/catalog/application"
	"tecnocable-go/backend/internal/catalog/domain"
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
	movies, err := handler.movies.ListMovies(request.Context(), query)
	if err != nil {
		writeError(response, http.StatusInternalServerError, "INTERNAL_ERROR", "No pudimos cargar las películas")
		return
	}
	items := make([]map[string]any, 0, len(movies))
	for _, movie := range movies {
		items = append(items, movieJSON(request, movie))
	}
	writeJSON(response, http.StatusOK, map[string]any{"items": items})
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
	payload := map[string]any{
		"id": movie.ID, "imdb_id": movie.IMDbID, "title": movie.Title, "original_title": movie.OriginalTitle,
		"description": movie.Description, "year": movie.Year, "runtime_minutes": movie.RuntimeMinutes,
		"age_rating": movie.AgeRating, "genres": movie.Genres, "cast": movie.Cast, "director": movie.Director,
		"poster_url": absoluteAssetURL(request, movie.PosterURL), "backdrop_url": absoluteAssetURL(request, movie.BackdropURL), "artwork_url": absoluteAssetURL(request, movie.ArtworkURL), "trailer_url": movie.TrailerURL,
		"imdb_rating": movie.IMDbRating, "imdb_vote_count": movie.IMDbVoteCount, "featured": movie.Featured,
		"content_advisories": contentAdvisoriesJSON(movie.ContentAdvisories),
	}
	if presentation := videoPresentationJSON(movie.VideoPresentation); presentation != nil {
		payload["video_presentation"] = presentation
	}
	return payload
}
