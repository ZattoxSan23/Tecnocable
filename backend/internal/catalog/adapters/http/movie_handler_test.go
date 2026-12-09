package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tecnocable-go/backend/internal/catalog/application"
	"tecnocable-go/backend/internal/catalog/domain"
)

type movieUseCaseStub struct {
	movies  []domain.Movie
	queries *[]application.Query
}

func (stub movieUseCaseStub) ListMovies(_ context.Context, query application.Query) ([]domain.Movie, error) {
	if stub.queries != nil {
		*stub.queries = append(*stub.queries, query)
	}
	if query.Limit > 0 {
		if query.Offset >= len(stub.movies) {
			return []domain.Movie{}, nil
		}
		end := query.Offset + query.Limit + 1
		if end > len(stub.movies) {
			end = len(stub.movies)
		}
		return stub.movies[query.Offset:end], nil
	}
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
	if body := response.Body.String(); strings.Contains(body, "next_cursor") || strings.Contains(body, "available_genres") {
		t.Fatalf("unfiltered response changed: %s", body)
	}
}

func TestEmptyMovieSearchKeepsUnfilteredResponse(t *testing.T) {
	handler := NewMovieHandler(movieUseCaseStub{movies: []domain.Movie{{ID: "one", Title: "Spider"}}}, ordinaryQueryResolver{})
	request := httptest.NewRequest(http.MethodGet, "/v1/movies?q=%20%20", nil)
	request.Header.Set("X-Profile-ID", "00000000-0000-4000-8000-000000000001")
	response := httptest.NewRecorder()
	handler.List(response, request)
	if response.Code != 200 || strings.Contains(response.Body.String(), "next_cursor") || !strings.Contains(response.Body.String(), `"id":"one"`) {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestMovieListRejectsInvalidSearchParameters(t *testing.T) {
	handler := NewMovieHandler(movieUseCaseStub{}, ordinaryQueryResolver{})
	for _, suffix := range []string{"?q=a", "?q=" + strings.Repeat("a", 81), "?limit=0", "?limit=25", "?limit=no", "?cursor=broken", "?genre=%20"} {
		request := httptest.NewRequest(http.MethodGet, "/v1/movies"+suffix, nil)
		request.Header.Set("X-Profile-ID", "00000000-0000-4000-8000-000000000001")
		response := httptest.NewRecorder()
		handler.List(response, request)
		if response.Code != http.StatusBadRequest {
			t.Errorf("%s: status=%d body=%s", suffix, response.Code, response.Body.String())
		}
	}
}

func TestMovieSearchPaginatesAndKeepsAuthorizedFacets(t *testing.T) {
	var queries []application.Query
	handler := NewMovieHandler(movieUseCaseStub{movies: []domain.Movie{
		{ID: "one", Title: "Spider one", Genres: []string{"Acción"}},
		{ID: "two", Title: "Spider two", Genres: []string{"acción", "Drama"}},
		{ID: "three", Title: "Spider three", Genres: []string{"Comedia"}},
	}, queries: &queries}, ordinaryQueryResolver{})
	request := httptest.NewRequest(http.MethodGet, "/v1/movies?q=spider&genre=Acci%C3%B3n&limit=2", nil)
	request.Header.Set("X-Profile-ID", "00000000-0000-4000-8000-000000000001")
	response := httptest.NewRecorder()
	handler.List(response, request)
	var first struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
		Next   string   `json:"next_cursor"`
		Genres []string `json:"available_genres"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &first); err != nil {
		t.Fatal(err)
	}
	if response.Code != 200 || len(first.Items) != 2 || first.Next == "" || len(first.Genres) != 3 || queries[0].Search != "spider" || queries[0].Genre != "Acción" || queries[0].Limit != 2 || queries[1].Limit != 0 {
		t.Fatalf("first page: status=%d body=%s queries=%+v", response.Code, response.Body.String(), queries)
	}
	request = httptest.NewRequest(http.MethodGet, "/v1/movies?q=spider&genre=Acci%C3%B3n&limit=2&cursor="+first.Next, nil)
	request.Header.Set("X-Profile-ID", "00000000-0000-4000-8000-000000000001")
	response = httptest.NewRecorder()
	handler.List(response, request)
	var second struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
		Next string `json:"next_cursor"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &second); err != nil {
		t.Fatal(err)
	}
	if response.Code != 200 || len(second.Items) != 1 || second.Items[0].ID == first.Items[0].ID || second.Items[0].ID == first.Items[1].ID || second.Next != "" || queries[2].Offset != 2 {
		t.Fatalf("second page: status=%d body=%s queries=%+v", response.Code, response.Body.String(), queries)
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
