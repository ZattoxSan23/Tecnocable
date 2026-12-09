package httpapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type readinessStub struct {
	err error
}

func (stub readinessStub) Ready() error { return stub.err }

func TestHealthLiveDoesNotDependOnExternalServices(t *testing.T) {
	handler := NewHealthHandler(readinessStub{err: errors.New("postgres unavailable")})
	request := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	response := httptest.NewRecorder()

	handler.Live(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", got)
	}
}

func TestHealthReadyReturnsServiceUnavailableWhenDependencyIsDown(t *testing.T) {
	handler := NewHealthHandler(readinessStub{err: errors.New("redis unavailable")})
	request := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	response := httptest.NewRecorder()

	handler.Ready(response, request)

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}
	if body := response.Body.String(); body != "{\"status\":\"unavailable\"}\n" {
		t.Fatalf("body = %q", body)
	}
}

func TestRequestIDPreservesCallerID(t *testing.T) {
	next := http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if got := RequestIDFromContext(request.Context()); got != "request-123" {
			t.Fatalf("context request ID = %q", got)
		}
		response.WriteHeader(http.StatusNoContent)
	})
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set(RequestIDHeader, "request-123")
	response := httptest.NewRecorder()

	RequestID(next).ServeHTTP(response, request)

	if got := response.Header().Get(RequestIDHeader); got != "request-123" {
		t.Fatalf("response request ID = %q", got)
	}
}
