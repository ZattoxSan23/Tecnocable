package http

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	authhttp "tecnocable-go/backend/internal/auth/adapters/http"
	"tecnocable-go/backend/internal/catalog/domain"
)

type movieUseCase interface {
	ListMovies(context.Context, string, string) ([]domain.Movie, error)
	GetMovie(context.Context, string, string, string) (domain.Movie, error)
}

type MovieHandler struct{ movies movieUseCase }

func NewMovieHandler(movies movieUseCase) MovieHandler { return MovieHandler{movies: movies} }

func (handler MovieHandler) List(response http.ResponseWriter, request *http.Request) {
	profileID := request.Header.Get("X-Profile-ID")
	if _, err := uuid.Parse(profileID); err != nil {
		writeError(response, http.StatusBadRequest, "INVALID_PROFILE", "Perfil inválido")
		return
	}
	movies, err := handler.movies.ListMovies(request.Context(), authhttp.CustomerRef(request.Context()), profileID)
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
	movie, err := handler.movies.GetMovie(request.Context(), authhttp.CustomerRef(request.Context()), profileID, movieID)
	if err != nil {
		writeError(response, http.StatusNotFound, "CONTENT_NOT_FOUND", "Película no disponible")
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
