package http

import (
	"net/http/httptest"
	"testing"

	"tecnocable-go/backend/internal/catalog/domain"
)

func TestCatalogPayloadsExposeExplicitAdultFlag(t *testing.T) {
	request := httptest.NewRequest("GET", "/", nil)
	for _, tc := range []struct {
		name    string
		payload map[string]any
		want    bool
	}{
		{"ordinary 18 movie", movieJSON(request, domain.Movie{AgeRating: "+18"}), false},
		{"explicit movie", movieJSON(request, domain.Movie{AgeRating: "ATP", Adult: true}), true},
		{"explicit series", seriesPayload(request, domain.Series{AgeRating: "ATP", Adult: true}), true},
		{"explicit inherited episode", episodePayload(request, domain.Episode{Adult: true}), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, ok := tc.payload["adult"].(bool); !ok || got != tc.want {
				t.Fatalf("adult=%v (present=%v), want %v", got, ok, tc.want)
			}
		})
	}
}

func TestEpisodePayloadIncludesInheritedSeriesRating(t *testing.T) {
	payload := episodePayload(httptest.NewRequest("GET", "/", nil), domain.Episode{AgeRating: "+18"})
	if payload["age_rating"] != "+18" {
		t.Fatalf("age_rating=%v", payload["age_rating"])
	}
}
