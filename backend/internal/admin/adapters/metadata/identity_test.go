package metadata

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"tecnocable-go/backend/internal/admin/application"
	"testing"
)

func TestOMDbRejectsHomonymousWrongIdentityOrMedia(t *testing.T) {
	for _, fixture := range []string{
		`{"Title":"Same title","imdbID":"tt1","Rated":"R","Response":"True"}`,
		`{"Title":"Same title","imdbID":"tt2","Type":"movie","Rated":"R","Response":"True"}`,
		`{"Title":"Same title","imdbID":"tt1","Type":"series","Rated":"TV-MA","Response":"True"}`,
	} {
		t.Run(fixture, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(fixture)) }))
			defer server.Close()
			p := OMDbProvider{Endpoint: server.URL, APIKey: "key", HTTPClient: server.Client()}
			if _, err := p.GetMovie(context.Background(), "tt1"); err == nil {
				t.Fatal("accepted rating from wrong work")
			}
		})
	}
}
func TestTMDBRejectsWrongIdentity(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"id":2,"title":"Same title","name":"Same title","release_dates":{"results":[{"iso_3166_1":"PE","release_dates":[{"certification":"ATP"}]}]}}`))
	}))
	defer server.Close()
	p := IMDbProvider{Endpoint: server.URL, APIKey: "key", HTTPClient: server.Client()}
	if _, err := p.GetMovie(context.Background(), "1"); err == nil {
		t.Fatal("accepted other movie")
	}
	if _, err := p.GetSeries(context.Background(), "1"); err == nil {
		t.Fatal("accepted other series")
	}
}

func TestProvidersRateLimitedWithoutRetryingOrInventingRatings(t *testing.T) {
	for _, providerName := range []string{"TMDB", "OMDB"} {
		t.Run(providerName, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.Header().Set("Retry-After", "120")
				w.WriteHeader(429)
			}))
			defer server.Close()
			client := &http.Client{Transport: NewCachedTransport(memoryResponseCache{})}
			var provider application.MetadataProvider
			if providerName == "TMDB" {
				provider = IMDbProvider{Endpoint: server.URL, APIKey: "key", HTTPClient: client}
			} else {
				provider = OMDbProvider{Endpoint: server.URL, APIKey: "key", HTTPClient: client}
			}
			id := "1"
			if providerName == "OMDB" {
				id = "tt1"
			}
			for i := 0; i < 2; i++ {
				detail, err := provider.GetMovie(context.Background(), id)
				if err == nil || len(detail.RatingCandidates) != 0 {
					t.Fatalf("detail=%+v err=%v", detail, err)
				}
			}
			if calls != 1 {
				t.Fatalf("ignored provider cooldown: %d calls", calls)
			}
		})
	}
}

func TestOMDbHomonymousMovieAndSeriesKeepIndependentRatings(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("i") == "tt1" {
			w.Write([]byte(`{"imdbID":"tt1","Title":"Same title","Type":"movie","Rated":"R","Response":"True"}`))
			return
		}
		w.Write([]byte(`{"imdbID":"tt2","Title":"Same title","Type":"series","Rated":"TV-PG","Response":"True"}`))
	}))
	defer server.Close()
	provider := OMDbProvider{Endpoint: server.URL, APIKey: "key", HTTPClient: &http.Client{Transport: NewCachedTransport(memoryResponseCache{})}}
	movie, err := provider.GetMovie(context.Background(), "tt1")
	if err != nil {
		t.Fatal(err)
	}
	series, err := provider.GetSeries(context.Background(), "tt2")
	if err != nil {
		t.Fatal(err)
	}
	if movie.RatingCandidates[0].RawRating != "R" || series.RatingCandidates[0].RawRating != "TV-PG" || movie.AgeRating != "UNRATED" || series.AgeRating != "UNRATED" {
		t.Fatalf("movie=%+v series=%+v", movie, series)
	}
	if movie.RatingCandidates[0].QueriedAt == "" || movie.RatingCandidates[0].ExpiresAt == "" {
		t.Fatal("missing cache freshness")
	}
}

func TestTMDBHomonymousMovieAndSeriesWithSameNumericID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/movie/42" {
			w.Write([]byte(`{"id":42,"title":"Same title","release_dates":{"results":[{"iso_3166_1":"PE","release_dates":[{"certification":"13+"}]}]}}`))
			return
		}
		w.Write([]byte(`{"id":42,"name":"Same title","content_ratings":{"results":[{"iso_3166_1":"PE","rating":"18+"}]}}`))
	}))
	defer server.Close()
	provider := IMDbProvider{Endpoint: server.URL, APIKey: "key", HTTPClient: &http.Client{Transport: NewCachedTransport(memoryResponseCache{})}}
	movie, err := provider.GetMovie(context.Background(), "42")
	if err != nil {
		t.Fatal(err)
	}
	series, err := provider.GetSeries(context.Background(), "42")
	if err != nil {
		t.Fatal(err)
	}
	if movie.AgeRating != "13+" || series.AgeRating != "18+" {
		t.Fatalf("ratings movie=%s series=%s", movie.AgeRating, series.AgeRating)
	}
}

func TestOMDbSeriesRejectsMissingMediaType(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"imdbID":"tt1","Title":"Same title","Rated":"R","Response":"True"}`))
	}))
	defer server.Close()
	p := OMDbProvider{Endpoint: server.URL, APIKey: "key", HTTPClient: server.Client()}
	if _, err := p.GetSeries(context.Background(), "tt1"); err == nil {
		t.Fatal("unknown media treated as series")
	}
}
func TestFallbackEnrichesMissingPeruOnlyByIMDbID(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/movie/") {
			w.Write([]byte(`{"id":42,"imdb_id":"tt123","title":"Same title"}`))
			return
		}
		if strings.HasPrefix(r.URL.Path, "/tv/") {
			w.Write([]byte(`{"id":42,"name":"Same title","external_ids":{"imdb_id":"tt456"}}`))
			return
		}
		calls++
		id := r.URL.Query().Get("i")
		if r.URL.Query().Get("s") != "" {
			t.Error("title lookup forbidden")
		}
		if id == "tt123" {
			w.Write([]byte(`{"imdbID":"tt123","Type":"movie","Rated":"R","Response":"True"}`))
			return
		}
		if id == "tt456" {
			w.Write([]byte(`{"imdbID":"tt456","Type":"series","Rated":"TV-MA","Response":"True"}`))
			return
		}
		t.Errorf("unexpected lookup %s", id)
	}))
	defer server.Close()
	p := FallbackProvider{Primary: IMDbProvider{Endpoint: server.URL, APIKey: "key", HTTPClient: server.Client()}, Secondary: OMDbProvider{Endpoint: server.URL, APIKey: "key", HTTPClient: server.Client()}}
	movie, err := p.GetMovie(context.Background(), "42")
	if err != nil {
		t.Fatal(err)
	}
	series, err := p.GetSeries(context.Background(), "42")
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || len(movie.RatingCandidates) != 1 || len(series.RatingCandidates) != 1 || movie.Provider != "TMDB" || series.Provider != "TMDB" {
		t.Fatalf("calls=%d movie=%+v series=%+v", calls, movie, series)
	}
}
