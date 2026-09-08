package http

import (
	"context"
	nethttp "net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type fixedLimiter struct{ allowed bool }

func (limiter fixedLimiter) Allow(context.Context, string, int, time.Duration) (bool, error) {
	return limiter.allowed, nil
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
