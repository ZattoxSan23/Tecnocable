package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tecnocable-go/backend/internal/catalog/domain"
)

type movieUseCaseStub struct{ movies []domain.Movie }

func (stub movieUseCaseStub) ListMovies(context.Context, string, string) ([]domain.Movie, error) {
	return stub.movies, nil
}
func (stub movieUseCaseStub) GetMovie(context.Context, string, string, string) (domain.Movie, error) {
	return stub.movies[0], nil
}

func TestMovieListDoesNotExposePlaybackSources(t *testing.T) {
	handler := NewMovieHandler(movieUseCaseStub{movies: []domain.Movie{{ID: "movie-1", Title: "Interstellar", IMDbID: "tt0816692", Published: true}}})
	request := httptest.NewRequest(http.MethodGet, "/v1/movies", nil)
	request.Header.Set("X-Profile-ID", "00000000-0000-4000-8000-000000000001")
	response := httptest.NewRecorder()
	handler.List(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d", response.Code)
	}
	if body := response.Body.String(); strings.Contains(body, "source_url") || strings.Contains(body, "playback") {
		t.Fatalf("catalog leaked playback source: %s", body)
	}
}
