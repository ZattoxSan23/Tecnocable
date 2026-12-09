package metadata

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOMDbProviderSearchAndGetMovie(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("apikey") != "key" {
			t.Fatal("missing key")
		}
		if r.URL.Query().Get("s") != "" {
			_, _ = w.Write([]byte(`{"Search":[{"Title":"Interstellar","Year":"2014","imdbID":"tt0816692","Poster":"https://img/poster.jpg"}],"Response":"True"}`))
			return
		}
		_, _ = w.Write([]byte(`{"Title":"Interstellar","Type":"movie","Year":"2014","imdbID":"tt0816692","Plot":"Viaje","Runtime":"169 min","Genre":"Adventure, Drama","Director":"Christopher Nolan","Actors":"Matthew McConaughey, Anne Hathaway","imdbRating":"8.7","imdbVotes":"2,200,000","Poster":"https://img/poster.jpg","Response":"True"}`))
	}))
	defer server.Close()
	provider := OMDbProvider{Endpoint: server.URL, APIKey: "key", HTTPClient: server.Client()}
	items, err := provider.SearchMovie(context.Background(), "Interstellar")
	if err != nil || len(items) != 1 || items[0].ProviderID != "tt0816692" {
		t.Fatalf("search=%#v err=%v", items, err)
	}
	item, err := provider.GetMovie(context.Background(), items[0].ProviderID)
	if err != nil || item.IMDbID != "tt0816692" || item.ProviderRating == nil || item.RuntimeMinutes != 169 || item.AgeRating != "UNRATED" {
		t.Fatalf("get=%#v err=%v", item, err)
	}
}

func TestOMDbRatedRequiresReviewAndNAStaysUnknown(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("i") == "" {
			t.Error("detail must use IMDb ID")
		}
		if r.URL.Query().Get("i") == "tt1" {
			_, _ = w.Write([]byte(`{"Title":"Film","Type":"movie","imdbID":"tt1","Rated":"R","Response":"True"}`))
			return
		}
		_, _ = w.Write([]byte(`{"Title":"Show","imdbID":"tt2","Type":"series","Rated":"N/A","Response":"True"}`))
	}))
	defer server.Close()
	provider := OMDbProvider{Endpoint: server.URL, APIKey: "key", HTTPClient: server.Client()}
	movie, err := provider.GetMovie(context.Background(), "tt1")
	if err != nil || movie.AgeRating != "UNRATED" || len(movie.RatingCandidates) != 1 || movie.RatingCandidates[0].RawRating != "R" {
		t.Fatalf("movie=%#v err=%v", movie, err)
	}
	series, err := provider.GetSeries(context.Background(), "tt2")
	if err != nil || series.AgeRating != "UNRATED" || len(series.RatingCandidates) != 0 {
		t.Fatalf("series=%#v err=%v", series, err)
	}
}
