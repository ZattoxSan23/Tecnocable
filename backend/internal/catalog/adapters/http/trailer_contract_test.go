package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"tecnocable-go/backend/internal/catalog/domain"
)

func TestMovieTrailerContractHidesYouTubeFromLegacy(t *testing.T) {
	raw := "https://youtu.be/dQw4w9WgXcQ"
	request := httptest.NewRequest("GET", "/", nil)
	request = request.WithContext(context.WithValue(request.Context(), trailerFlagKey{}, true))
	payload := encodedTrailerPayload(t, movieJSON(request, domain.Movie{TrailerURL: &raw}))
	if payload["trailer_url"] != nil {
		t.Fatalf("legacy leaked YouTube: %v", payload["trailer_url"])
	}
	typed, ok := payload["trailer"].(map[string]any)
	if !ok || typed["provider"] != "YOUTUBE" || typed["video_id"] != "dQw4w9WgXcQ" {
		t.Fatalf("typed=%v", payload["trailer"])
	}
}
func TestSeriesTrailerContractKeepsDirectLegacy(t *testing.T) {
	raw := "https://cdn.example.test/trailer.mp4?sig=abc"
	payload := encodedTrailerPayload(t, seriesPayload(httptest.NewRequest("GET", "/", nil), domain.Series{TrailerURL: &raw}))
	if payload["trailer_url"] != raw {
		t.Fatalf("legacy=%v", payload["trailer_url"])
	}
	typed, ok := payload["trailer"].(map[string]any)
	if !ok || typed["provider"] != "DIRECT" || typed["url"] != raw {
		t.Fatalf("typed=%v", payload["trailer"])
	}
}

func encodedTrailerPayload(t *testing.T, payload map[string]any) map[string]any {
	t.Helper()
	encoded, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	return decoded
}

func TestTrailerFlagDisablesOnlyYouTube(t *testing.T) {
	for _, raw := range []string{"https://youtu.be/dQw4w9WgXcQ", "https://cdn.test/trailer.mp4"} {
		var payload map[string]any
		handler := TrailerYouTubeEnabled(false, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { payload = movieJSON(r, domain.Movie{TrailerURL: &raw}) }))
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
		typed := payload["trailer"].(map[string]any)
		if typed["provider"] == "YOUTUBE" && (typed["status"] != "DISABLED" || typed["url"] != "" || typed["video_id"] != "") {
			t.Fatalf("disabled trailer leaks playable reference: %v", typed)
		}
		if typed["provider"] == "DIRECT" && typed["status"] != "UNCHECKED" {
			t.Fatalf("direct disabled: %v", typed)
		}
	}
}

func TestOwnedPreviewClipRemainsAvailableWhenYoutubeIsDisabled(t *testing.T) {
	youtube := "https://youtu.be/dQw4w9WgXcQ"
	clip := "https://cdn.example.test/preview.mp4"
	var payload map[string]any
	handler := TrailerYouTubeEnabled(false, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		payload = movieJSON(r, domain.Movie{TrailerURL: &youtube, TrailerPreviewURL: &clip})
	}))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if payload["trailer_preview_url"] != &clip {
		t.Fatalf("preview unavailable: %v", payload["trailer_preview_url"])
	}
}

func TestYouTubeFlagMissingIsDisabled(t *testing.T) {
	if youtubeEnabled(httptest.NewRequest("GET", "/", nil)) {
		t.Fatal("unconfigured YouTube enabled")
	}
}
