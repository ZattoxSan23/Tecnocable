package http

import (
	"context"
	"io"
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fixedLimiter struct{ allowed bool }

func (limiter fixedLimiter) Allow(context.Context, string, int, time.Duration) (bool, error) {
	return limiter.allowed, nil
}

type recordingLimiter struct{ key string }

func (limiter *recordingLimiter) Allow(_ context.Context, key string, _ int, _ time.Duration) (bool, error) {
	limiter.key = key
	return true, nil
}

func TestRateLimitRejectsExcessAttempts(t *testing.T) {
	called := false
	handler := RateLimit(fixedLimiter{allowed: false}, "login", 10, time.Minute, nethttp.HandlerFunc(func(nethttp.ResponseWriter, *nethttp.Request) { called = true }))
	request := httptest.NewRequest(nethttp.MethodPost, "/v1/auth/login", nil)
	request.RemoteAddr = "192.0.2.10:4567"
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != nethttp.StatusTooManyRequests || called {
		t.Fatalf("code=%d called=%v", response.Code, called)
	}
}

func TestRateLimitUsesCustomerIdentityForAuthenticatedRequests(t *testing.T) {
	keyFor := func(customerRef, realIP string) string {
		limiter := &recordingLimiter{}
		handler := RateLimit(limiter, "parental-pin", 5, time.Minute, nethttp.HandlerFunc(func(nethttp.ResponseWriter, *nethttp.Request) {}))
		request := httptest.NewRequest(nethttp.MethodPut, "/v1/parental/pin", nil)
		request.RemoteAddr = "192.0.2.10:4567"
		request.Header.Set("X-Real-IP", realIP)
		request = request.WithContext(context.WithValue(request.Context(), customerRefContextKey{}, customerRef))
		handler.ServeHTTP(httptest.NewRecorder(), request)
		return limiter.key
	}

	if first, second := keyFor("customer-1", "198.51.100.1"), keyFor("customer-1", "203.0.113.2"); first != second {
		t.Fatalf("same customer with different X-Real-IP produced distinct keys: %q != %q", first, second)
	}
	if first, second := keyFor("customer-1", "198.51.100.1"), keyFor("customer-2", "198.51.100.1"); first == second {
		t.Fatalf("different customers produced identical keys: %q", first)
	}
}

func TestRateLimitProfileScopesByAccountAndProfile(t *testing.T) {
	keyFor := func(customer, profile string) string {
		limiter := &recordingLimiter{}
		handler := RateLimitProfile(limiter, "profile-pin", 5, time.Minute, nethttp.HandlerFunc(func(nethttp.ResponseWriter, *nethttp.Request) {}))
		mux := nethttp.NewServeMux()
		mux.Handle("PUT /profiles/{profile_id}/pin", handler)
		request := httptest.NewRequest(nethttp.MethodPut, "/profiles/"+profile+"/pin", nil)
		request = request.WithContext(context.WithValue(request.Context(), customerRefContextKey{}, customer))
		mux.ServeHTTP(httptest.NewRecorder(), request)
		return limiter.key
	}
	if keyFor("account-a", "profile-1") == keyFor("account-a", "profile-2") {
		t.Fatal("profiles share a limiter key")
	}
	if keyFor("account-a", "profile-1") == keyFor("account-b", "profile-1") {
		t.Fatal("accounts share a limiter key")
	}
}

func TestRateLimitIgnoresXRealIPForUnauthenticatedRequests(t *testing.T) {
	keyFor := func(realIP string) string {
		limiter := &recordingLimiter{}
		handler := RateLimit(limiter, "login", 10, time.Minute, nethttp.HandlerFunc(func(nethttp.ResponseWriter, *nethttp.Request) {}))
		request := httptest.NewRequest(nethttp.MethodPost, "/v1/auth/login", nil)
		request.RemoteAddr = "192.0.2.10:4567"
		request.Header.Set("X-Real-IP", realIP)
		handler.ServeHTTP(httptest.NewRecorder(), request)
		return limiter.key
	}

	if first, second := keyFor("198.51.100.1"), keyFor("203.0.113.2"); first != second {
		t.Fatalf("same remote address with different X-Real-IP produced distinct keys: %q != %q", first, second)
	}
}

func TestRateLimitUsesStableFallbackForMalformedRemoteAddr(t *testing.T) {
	keyFor := func(remoteAddr string) string {
		limiter := &recordingLimiter{}
		handler := RateLimit(limiter, "login", 10, time.Minute, nethttp.HandlerFunc(func(nethttp.ResponseWriter, *nethttp.Request) {}))
		request := httptest.NewRequest(nethttp.MethodPost, "/v1/auth/login", nil)
		request.RemoteAddr = remoteAddr
		handler.ServeHTTP(httptest.NewRecorder(), request)
		return limiter.key
	}

	if first, second := keyFor("not-a-host-port"), keyFor("also-malformed"); first == "" || first != second {
		t.Fatalf("malformed remote address keys must be non-empty and stable: %q != %q", first, second)
	}
}

func TestRateLimitLoginUsesAccountAndPreservesBody(t *testing.T) {
	keyFor := func(body string) string {
		limiter := &recordingLimiter{}
		handler := RateLimitLogin(limiter, "login", 10, time.Minute, nethttp.HandlerFunc(func(_ nethttp.ResponseWriter, request *nethttp.Request) {
			got, _ := io.ReadAll(request.Body)
			if string(got) != body {
				t.Fatalf("login body changed: %q", got)
			}
		}))
		request := httptest.NewRequest(nethttp.MethodPost, "/v1/auth/login", strings.NewReader(body))
		request.RemoteAddr = "172.18.0.3:1234"
		handler.ServeHTTP(httptest.NewRecorder(), request)
		return limiter.key
	}
	if keyFor(`{"dni":"12345678","password":"one"}`) != keyFor(`{"dni":"12345678","password":"two"}`) {
		t.Fatal("same account did not share login limiter")
	}
	if keyFor(`{"dni":"12345678"}`) == keyFor(`{"dni":"87654321"}`) {
		t.Fatal("different accounts shared login limiter")
	}
}
