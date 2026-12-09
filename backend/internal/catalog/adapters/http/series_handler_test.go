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

type seriesUseCaseStub struct {
	episode domain.Episode
	series  []domain.Series
	detail  domain.SeriesDetail
	queries *[]application.Query
}

func (stub seriesUseCaseStub) ListSeries(_ context.Context, query application.Query) ([]domain.Series, error) {
	if stub.queries != nil {
		*stub.queries = append(*stub.queries, query)
	}
	if query.Limit > 0 {
		if query.Offset >= len(stub.series) {
			return []domain.Series{}, nil
		}
		end := query.Offset + query.Limit + 1
		if end > len(stub.series) {
			end = len(stub.series)
		}
		return stub.series[query.Offset:end], nil
	}
	return stub.series, nil
}

func TestSeriesListIncludesManagedGenresAndCast(t *testing.T) {
	handler := NewSeriesHandler(seriesUseCaseStub{series: []domain.Series{{ID: "series-1", Title: "Dark", Genres: []string{"Drama"}, Cast: []string{"Actor"}}}}, ordinaryQueryResolver{})
	request := httptest.NewRequest(http.MethodGet, "/v1/series", nil)
	request.Header.Set("X-Profile-ID", "00000000-0000-4000-8000-000000000001")
	response := httptest.NewRecorder()
	handler.List(response, request)
	if body := response.Body.String(); !strings.Contains(body, `"genres":["Drama"]`) || !strings.Contains(body, `"cast":["Actor"]`) {
		t.Fatalf("managed metadata missing: %s", body)
	}
}

func TestSeriesListRejectsInvalidSearchParameters(t *testing.T) {
	handler := NewSeriesHandler(seriesUseCaseStub{}, ordinaryQueryResolver{})
	for _, suffix := range []string{"?q=x", "?limit=25", "?cursor=broken", "?genre=%20"} {
		request := httptest.NewRequest(http.MethodGet, "/v1/series"+suffix, nil)
		request.Header.Set("X-Profile-ID", "00000000-0000-4000-8000-000000000001")
		response := httptest.NewRecorder()
		handler.List(response, request)
		if response.Code != http.StatusBadRequest {
			t.Errorf("%s: status=%d body=%s", suffix, response.Code, response.Body.String())
		}
	}
}

func TestSeriesSearchPassesAuthorizedQueryAndFacets(t *testing.T) {
	var queries []application.Query
	handler := NewSeriesHandler(seriesUseCaseStub{series: []domain.Series{
		{ID: "one", Title: "Dark", Genres: []string{"Drama"}},
		{ID: "two", Title: "Darkness", Genres: []string{"Comedia"}},
	}, queries: &queries}, ordinaryQueryResolver{})
	request := httptest.NewRequest(http.MethodGet, "/v1/series?q=dark&genre=Drama&limit=1", nil)
	request.Header.Set("X-Profile-ID", "00000000-0000-4000-8000-000000000001")
	response := httptest.NewRecorder()
	handler.List(response, request)
	var result struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
		Next   string   `json:"next_cursor"`
		Genres []string `json:"available_genres"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if response.Code != 200 || len(result.Items) != 1 || result.Next == "" || len(result.Genres) != 2 || len(queries) != 2 || queries[0].Search != "dark" || queries[0].Genre != "Drama" || queries[1].Limit != 0 {
		t.Fatalf("status=%d body=%s queries=%+v", response.Code, response.Body.String(), queries)
	}
}

func TestSimilarSeriesExcludesCurrentSeries(t *testing.T) {
	handler := NewSeriesHandler(seriesUseCaseStub{series: []domain.Series{
		{ID: "series-1", Title: "Actual"},
		{ID: "series-2", Title: "Otra comedia", AgeRating: "+13"},
	}}, ordinaryQueryResolver{})
	request := httptest.NewRequest(http.MethodGet, "/v1/series/series-1/similar", nil)
	request.SetPathValue("series_id", "series-1")
	request.Header.Set("X-Profile-ID", "00000000-0000-4000-8000-000000000001")
	response := httptest.NewRecorder()

	handler.Similar(response, request)

	if body := response.Body.String(); response.Code != http.StatusOK || strings.Contains(body, `"id":"series-1"`) || !strings.Contains(body, `"id":"series-2"`) {
		t.Fatalf("unexpected similar payload: status=%d body=%s", response.Code, body)
	}
}

func (stub seriesUseCaseStub) GetEpisode(context.Context, application.Query, string) (domain.Episode, error) {
	return stub.episode, nil
}

func (stub seriesUseCaseStub) GetSeriesDetail(context.Context, application.Query, string) (domain.SeriesDetail, error) {
	if stub.detail.Series.ID != "" {
		return stub.detail, nil
	}
	return domain.SeriesDetail{Series: domain.Series{ID: "series-1", Title: "Dark"}, Seasons: []domain.Season{{
		ID: "season-1", Number: 1, Title: "Temporada 1",
		Episodes: []domain.Episode{{ID: "episode-1", Title: "Merlina", EpisodeNumber: 1, Playable: true}},
	}}}, nil
}

func (stub seriesUseCaseStub) GetSimilarSeries(context.Context, application.Query, string) ([]domain.Series, error) {
	return stub.series, nil
}

func TestSeriesPayloadIncludesPlayerPresentationMetadata(t *testing.T) {
	handler := NewSeriesHandler(seriesUseCaseStub{detail: domain.SeriesDetail{Series: domain.Series{
		ID: "series-1", Title: "Comedia", AgeRating: "+16", Genres: []string{"Comedia"},
		ContentAdvisories: []string{"Violencia", "Lenguaje inapropiado"},
		VideoPresentation: domain.VideoPresentation{Resolution: "4K", DynamicRange: "Dolby Vision"},
	}}}, ordinaryQueryResolver{})
	request := httptest.NewRequest(http.MethodGet, "/v1/series/series-1", nil)
	request.SetPathValue("series_id", "series-1")
	request.Header.Set("X-Profile-ID", "00000000-0000-4000-8000-000000000001")
	response := httptest.NewRecorder()

	handler.Get(response, request)

	body := response.Body.String()
	if response.Code != http.StatusOK || !strings.Contains(body, `"content_advisories":["Violencia","Lenguaje inapropiado"]`) || !strings.Contains(body, `"dynamic_range":"Dolby Vision"`) {
		t.Fatalf("series response missing presentation metadata: status=%d body=%s", response.Code, body)
	}
}

func (stub seriesUseCaseStub) GetNextEpisode(context.Context, application.Query, string) (domain.Episode, error) {
	return domain.Episode{}, nil
}

func TestSeriesDetailIncludesSeasonsAndEpisodeTitles(t *testing.T) {
	handler := NewSeriesHandler(seriesUseCaseStub{}, ordinaryQueryResolver{})
	request := httptest.NewRequest(http.MethodGet, "/v1/series/series-1", nil)
	request.SetPathValue("series_id", "series-1")
	request.Header.Set("X-Profile-ID", "00000000-0000-4000-8000-000000000001")
	response := httptest.NewRecorder()
	handler.Get(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d", response.Code)
	}
	if body := response.Body.String(); !strings.Contains(body, `"title":"Merlina"`) || !strings.Contains(body, `"season_number":1`) {
		t.Fatalf("series detail missing episodes: %s", body)
	}
}

func TestEpisodeWithoutCreditsReturnsNullTimestamp(t *testing.T) {
	handler := NewSeriesHandler(seriesUseCaseStub{episode: domain.Episode{ID: "episode-1", Title: "Piloto"}}, ordinaryQueryResolver{})
	request := httptest.NewRequest(http.MethodGet, "/v1/episodes/episode-1", nil)
	request.SetPathValue("episode_id", "episode-1")
	request.Header.Set("X-Profile-ID", "00000000-0000-4000-8000-000000000001")
	response := httptest.NewRecorder()

	handler.GetEpisode(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d", response.Code)
	}
	if body := response.Body.String(); !strings.Contains(body, `"credits_start_seconds":null`) {
		t.Fatalf("unconfigured credits must be null: %s", body)
	}
}

func TestEpisodePayloadHidesUnconfirmedDetectionSegments(t *testing.T) {
	handler := NewSeriesHandler(seriesUseCaseStub{episode: domain.Episode{
		ID:                  "episode-1",
		Title:               "Piloto",
		IntroStartSeconds:   300,
		IntroEndSeconds:     360,
		CreditsStartSeconds: 528,
	}}, ordinaryQueryResolver{})
	request := httptest.NewRequest(http.MethodGet, "/v1/episodes/episode-1", nil)
	request.SetPathValue("episode_id", "episode-1")
	request.Header.Set("X-Profile-ID", "00000000-0000-4000-8000-000000000001")
	response := httptest.NewRecorder()

	handler.GetEpisode(response, request)

	body := response.Body.String()
	if strings.Contains(body, `"intro_start_seconds":300`) || strings.Contains(body, `"intro_end_seconds":360`) || !strings.Contains(body, `"credits_start_seconds":null`) {
		t.Fatalf("unconfirmed detector data must never reach the player: %s", body)
	}
}

func TestEpisodePayloadExposesVerifiedManualAndAutomaticSegments(t *testing.T) {
	handler := NewSeriesHandler(seriesUseCaseStub{episode: domain.Episode{
		ID:                     "episode-1",
		Title:                  "Piloto",
		IntroStartSeconds:      300,
		IntroEndSeconds:        360,
		IntroDetectionMethod:   "AUTOMATIC",
		IntroDetectionStatus:   "DETECTED",
		CreditsStartSeconds:    528,
		CreditsDetectionMethod: "MANUAL",
		CreditsDetectionStatus: "CONFIRMED",
	}}, ordinaryQueryResolver{})
	request := httptest.NewRequest(http.MethodGet, "/v1/episodes/episode-1", nil)
	request.SetPathValue("episode_id", "episode-1")
	request.Header.Set("X-Profile-ID", "00000000-0000-4000-8000-000000000001")
	response := httptest.NewRecorder()

	handler.GetEpisode(response, request)

	body := response.Body.String()
	if !strings.Contains(body, `"intro_start_seconds":300`) || !strings.Contains(body, `"intro_end_seconds":360`) || !strings.Contains(body, `"credits_start_seconds":528`) {
		t.Fatalf("verified detector data must reach the player: %s", body)
	}
}
