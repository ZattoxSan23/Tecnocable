package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTVClientCORSAllowsOnlyConfiguredOriginAndClientRoutes(t *testing.T) {
	handler := TVClientCORS(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }), []string{"null", "https://samsung.test"})
	for _, test := range []struct {
		origin, path, method string
		allow                bool
	}{
		{"null", "/v1/movies", "OPTIONS", true},
		{"null", "/v1/vod/file", "GET", true},
		{"https://samsung.test", "/v1/movies", "OPTIONS", true},
		{"https://evil.test", "/v1/movies", "OPTIONS", false},
		{"null", "/v1/admin/movies", "OPTIONS", false},
	} {
		t.Run(test.origin+test.path+test.method, func(t *testing.T) {
			r := httptest.NewRequest(test.method, test.path, nil)
			r.Header.Set("Origin", test.origin)
			if test.method == "OPTIONS" {
				r.Header.Set("Access-Control-Request-Method", "GET")
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			allowed := w.Header().Get("Access-Control-Allow-Origin") == test.origin
			if allowed != test.allow {
				t.Fatalf("allowed=%v; want %v", allowed, test.allow)
			}
			if test.allow && test.method == "OPTIONS" && w.Code != http.StatusNoContent {
				t.Fatalf("status=%d", w.Code)
			}
			if test.allow && test.method == "OPTIONS" {
				for _, header := range []string{"X-Profile-Management", "X-Parental-Grant", "X-Profile-ID", "X-Profile-Unlock"} {
					if !strings.Contains(w.Header().Get("Access-Control-Allow-Headers"), header) { t.Fatalf("missing %s", header) }
				}
			}
		})
	}
}
