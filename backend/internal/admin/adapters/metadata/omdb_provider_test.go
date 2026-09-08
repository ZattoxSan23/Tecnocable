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
		_, _ = w.Write([]byte(`{"Title":"Interstellar","Year":"2014","imdbID":"tt0816692","Plot":"Viaje","Runtime":"169 min","Genre":"Adventure, Drama","Director":"Christopher Nolan","Actors":"Matthew McConaughey, Anne Hathaway","imdbRating":"8.7","imdbVotes":"2,200,000","Poster":"https://img/poster.jpg","Response":"True"}`))
	}))
	defer server.Close()
	provider := OMDbProvider{Endpoint: server.URL, APIKey: "key", HTTPClient: server.Client()}
	items, err := provider.SearchMovie(context.Background(), "Interstellar")
	if err != nil || len(items) != 1 || items[0].ProviderID != "tt0816692" {
		t.Fatalf("search=%#v err=%v", items, err)
	}
	item, err := provider.GetMovie(context.Background(), items[0].ProviderID)
	if err != nil || item.IMDbID != "tt0816692" || item.ProviderRating == nil || item.RuntimeMinutes != 169 {
		t.Fatalf("get=%#v err=%v", item, err)
	}
}
