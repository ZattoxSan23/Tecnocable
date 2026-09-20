package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tecnocable-go/backend/internal/catalog/application"
	"tecnocable-go/backend/internal/catalog/domain"
)

type movieUseCaseStub struct{ movies []domain.Movie }

func (stub movieUseCaseStub) ListMovies(context.Context, application.Query) ([]domain.Movie, error) {
	return stub.movies, nil
}
func (stub movieUseCaseStub) GetMovie(context.Context, application.Query, string) (domain.Movie, error) {
	return stub.movies[0], nil
}
func (stub movieUseCaseStub) ListTopMovies(context.Context, application.Query, int) ([]domain.RankedMovie, error) {
	return []domain.RankedMovie{{Movie: stub.movies[0], Rank: 1, ViewCount: 44}}, nil
}

func TestMovieListDoesNotExposePlaybackSources(t *testing.T) {
	handler := NewMovieHandler(movieUseCaseStub{movies: []domain.Movie{{ID: "movie-1", Title: "Interstellar", IMDbID: "tt0816692", Published: true}}}, ordinaryQueryResolver{})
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

func TestMovieTopRequiresAProfileHeader(t *testing.T) {
	handler := NewMovieHandler(movieUseCaseStub{movies: []domain.Movie{{ID: "movie-1"}}}, ordinaryQueryResolver{})
	request := httptest.NewRequest(http.MethodGet, "/v1/movies/top", nil)
	response := httptest.NewRecorder()

	handler.Top(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", response.Code)
	}
}

func TestMovieTopDoesNotExposeProfileID(t *testing.T) {
	handler := NewMovieHandler(movieUseCaseStub{movies: []domain.Movie{{ID: "movie-1", Title: "Top movie"}}}, ordinaryQueryResolver{})
	request := httptest.NewRequest(http.MethodGet, "/v1/movies/top?limit=99", nil)
	request.Header.Set("X-Profile-ID", "00000000-0000-4000-8000-000000000001")
	response := httptest.NewRecorder()

	handler.Top(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", response.Code, response.Body.String())
	}
	body := response.Body.String()
	if strings.Contains(body, "profile_id") || !strings.Contains(body, "view_count") || !strings.Contains(body, "rank") {
		t.Fatalf("unexpected payload: %s", body)
	}
}
