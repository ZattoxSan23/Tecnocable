package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRouterWithMetricsCountsHealthRoute(t *testing.T) {
	metrics := NewMetrics()
	router := NewRouterWithMetrics(NewCompositeReadiness(), metrics)
	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/health/live", nil))
	if !strings.Contains(metrics.String(), `tcgo_http_requests_total{route="GET /health/live",status="200"} 1`) {
		t.Fatal("health route not measured")
	}
}

func TestRouterExposesVersionedHealthEndpoints(t *testing.T) {
	router := NewRouter(NewCompositeReadiness())
	request := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if response.Header().Get(RequestIDHeader) == "" {
		t.Fatal("response must include a request ID")
	}
}

func TestRouterReturnsJSONForUnknownRoute(t *testing.T) {
	router := NewRouter(NewCompositeReadiness())
	request := httptest.NewRequest(http.MethodGet, "/unknown", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
	if body := response.Body.String(); body != "{\"error\":{\"code\":\"NOT_FOUND\",\"message\":\"Resource not found\"}}\n" {
		t.Fatalf("body = %q", body)
	}
}
