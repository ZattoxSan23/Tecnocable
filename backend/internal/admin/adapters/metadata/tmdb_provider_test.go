package metadata

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestTMDBProviderSearchAndGetMovie(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Fatalf("Authorization = %q", got)
		}
		switch r.URL.Path {
		case "/search/movie":
			_, _ = w.Write([]byte(`{"results":[{"id":157336,"title":"Interstellar","original_title":"Interstellar","overview":"Viaje espacial","release_date":"2014-11-05","poster_path":"/poster.jpg","backdrop_path":"/backdrop.jpg","vote_average":8.7,"vote_count":2200000}]}`))
		case "/movie/157336":
			_, _ = w.Write([]byte(`{"id":157336,"imdb_id":"tt0816692","title":"Interstellar","original_title":"Interstellar","overview":"Viaje espacial","release_date":"2014-11-05","runtime":169,"poster_path":"/poster.jpg","backdrop_path":"/backdrop.jpg","vote_average":8.7,"vote_count":2200000,"genres":[{"name":"Ciencia ficción"}],"credits":{"cast":[{"name":"Matthew McConaughey"}],"crew":[{"job":"Director","name":"Christopher Nolan"}]}}`))
		case "/search/tv":
			_, _ = w.Write([]byte(`{"results":[{"id":70523,"name":"Dark","original_name":"Dark","overview":"Misterio","first_air_date":"2017-12-01","poster_path":"/dark.jpg","backdrop_path":"/dark-bg.jpg","vote_average":8.4,"vote_count":6500}]}`))
		case "/tv/70523":
			_, _ = w.Write([]byte(`{"id":70523,"name":"Dark","original_name":"Dark","overview":"Misterio","first_air_date":"2017-12-01","poster_path":"/dark.jpg","backdrop_path":"/dark-bg.jpg","vote_average":8.4,"vote_count":6500,"genres":[{"name":"Drama"}],"created_by":[{"name":"Baran bo Odar"}],"credits":{"cast":[{"name":"Louis Hofmann"}]},"seasons":[{"season_number":0,"name":"Especiales"},{"season_number":1,"name":"Temporada 1","episode_count":2}]}`))
		case "/tv/70523/season/1":
			_, _ = w.Write([]byte(`{"season_number":1,"name":"Temporada 1","episodes":[{"episode_number":1,"name":"Secretos","overview":"Un niño desaparece.","still_path":"/e1.jpg","runtime":51},{"episode_number":2,"name":"Mentiras","overview":"La búsqueda continúa.","still_path":"/e2.jpg","runtime":44}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	provider := IMDbProvider{Endpoint: server.URL, ReadAccessToken: "test-token", HTTPClient: server.Client()}
	items, err := provider.SearchMovie(context.Background(), "Interstellar")
	if err != nil || len(items) != 1 || items[0].Provider != "TMDB" || items[0].ProviderID != "157336" || items[0].IMDbID != "" || items[0].PosterURL == "" {
		t.Fatalf("SearchMovie() = %#v, %v", items, err)
	}
	movie, err := provider.GetMovie(context.Background(), items[0].ProviderID)
	if err != nil || movie.Provider != "TMDB" || movie.ProviderID != "157336" || movie.IMDbID != "tt0816692" || movie.ProviderRating == nil || movie.RuntimeMinutes != 169 || movie.Director != "Christopher Nolan" || len(movie.Cast) != 1 {
		t.Fatalf("GetMovie() = %#v, %v", movie, err)
	}
	series, err := provider.SearchSeries(context.Background(), "Dark")
	if err != nil || len(series) != 1 || series[0].ProviderID != "70523" {
		t.Fatalf("SearchSeries()=%#v,%v", series, err)
	}
	detail, err := provider.GetSeries(context.Background(), "70523")
	if err != nil || detail.Director != "Baran bo Odar" || len(detail.Cast) != 1 || len(detail.Genres) != 1 || len(detail.Seasons) != 1 || len(detail.Seasons[0].Episodes) != 2 || detail.Seasons[0].Episodes[0].Title != "Secretos" {
		t.Fatalf("GetSeries()=%#v,%v", detail, err)
	}
}

func TestTMDBConflictingPeruEditionsRequireReview(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"id":42,"title":"Prueba","release_dates":{"results":[{"iso_3166_1":"PE","release_dates":[{"certification":"13+","release_date":"2020-01-01"},{"certification":"18+","release_date":"2022-01-01"}]}]}}`))
	}))
	defer server.Close()
	provider := IMDbProvider{Endpoint: server.URL, APIKey: "key", HTTPClient: server.Client()}
	item, err := provider.GetMovie(context.Background(), "42")
	if err != nil || item.AgeRating != "UNRATED" || len(item.RatingCandidates) != 2 || item.RatingCandidates[0].Edition == item.RatingCandidates[1].Edition {
		t.Fatalf("item=%#v err=%v", item, err)
	}
}

func TestTMDBProviderTimeoutKeepsErrorDistinctFromNoRating(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(30 * time.Millisecond)
		_, _ = w.Write([]byte(`{"id":42,"title":"Prueba"}`))
	}))
	defer server.Close()
	provider := IMDbProvider{Endpoint: server.URL, APIKey: "key", HTTPClient: &http.Client{Timeout: time.Millisecond}}
	if _, err := provider.GetMovie(context.Background(), "42"); err == nil {
		t.Fatal("timeout returned empty rating instead of provider error")
	}
}

func TestTMDBProviderRejectsUpstreamFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "denied", http.StatusUnauthorized) }))
	defer server.Close()
	provider := IMDbProvider{Endpoint: server.URL, APIKey: "test", HTTPClient: server.Client()}
	if _, err := provider.SearchMovie(context.Background(), "x"); err == nil {
		t.Fatal("SearchMovie() error = nil")
	}
}

func TestTMDBProviderReadsPeruAgeCertifications(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/movie/42":
			if got := r.URL.Query().Get("append_to_response"); got != "credits,release_dates,videos" {
				t.Errorf("movie append_to_response = %q", got)
			}
			_, _ = w.Write([]byte(`{"id":42,"title":"Prueba","release_dates":{"results":[{"iso_3166_1":"US","release_dates":[{"certification":"R"}]},{"iso_3166_1":"PE","release_dates":[{"certification":"+13"}]}]}}`))
		case "/tv/43":
			if got := r.URL.Query().Get("append_to_response"); got != "credits,content_ratings,videos,external_ids" {
				t.Errorf("series append_to_response = %q", got)
			}
			_, _ = w.Write([]byte(`{"id":43,"name":"Prueba","content_ratings":{"results":[{"iso_3166_1":"US","rating":"TV-MA"},{"iso_3166_1":"PE","rating":"16+"}]}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	provider := IMDbProvider{Endpoint: server.URL, ReadAccessToken: "test-token", HTTPClient: server.Client()}
	movie, err := provider.GetMovie(context.Background(), "42")
	if err != nil || movie.AgeRating != "13+" {
		t.Fatalf("movie age = %q, err = %v", movie.AgeRating, err)
	}
	if len(movie.RatingCandidates) != 2 || movie.RatingCandidates[0].Country != "PE" || movie.RatingCandidates[1].Country != "US" || movie.RatingCandidates[1].RawRating != "R" {
		t.Fatalf("movie rating candidates = %#v", movie.RatingCandidates)
	}
	series, err := provider.GetSeries(context.Background(), "43")
	if err != nil || series.AgeRating != "16+" {
		t.Fatalf("series age = %q, err = %v", series.AgeRating, err)
	}
	if len(series.RatingCandidates) != 2 || series.RatingCandidates[0].Country != "PE" || series.RatingCandidates[1].Country != "US" {
		t.Fatalf("series rating candidates = %#v", series.RatingCandidates)
	}
}

func TestTMDBProviderConvertsRecognizedForeignRatingsWithoutAssumingAllAges(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/movie/42" {
			_, _ = w.Write([]byte(`{"id":42,"title":"Prueba","release_dates":{"results":[{"iso_3166_1":"US","release_dates":[{"certification":"PG-13"}]}]}}`))
			return
		}
		if r.URL.Path == "/tv/43" {
			_, _ = w.Write([]byte(`{"id":43,"name":"Prueba","content_ratings":{"results":[{"iso_3166_1":"US","rating":"TV-14"}]}}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()
	provider := IMDbProvider{Endpoint: server.URL, ReadAccessToken: "test-token", HTTPClient: server.Client()}
	movie, err := provider.GetMovie(context.Background(), "42")
	if err != nil || movie.AgeRating != "13+" {
		t.Fatalf("movie age = %q, err = %v", movie.AgeRating, err)
	}
	series, err := provider.GetSeries(context.Background(), "43")
	if err != nil || series.AgeRating != "16+" {
		t.Fatalf("series age = %q, err = %v", series.AgeRating, err)
	}
}
