package http

import (
	"context"
	"net/http/httptest"
	"strings"
	"tecnocable-go/backend/internal/auth/application"
	"testing"
	"time"
)

type refreshStub struct {
	raw string
	err error
}

func (s *refreshStub) Refresh(_ context.Context, raw string) (application.IssuedTokens, error) {
	s.raw = raw
	return application.IssuedTokens{AccessToken: "new-access", RefreshToken: "new-refresh", ExpiresAt: time.Now().Add(time.Hour)}, s.err
}
func TestRefreshHandlerRotatesOpaqueToken(t *testing.T) {
	stub := &refreshStub{}
	h := NewRefreshHandler(stub, time.Now)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/v1/auth/refresh", strings.NewReader(`{"refresh_token":"opaque-refresh"}`)))
	if w.Code != 200 || stub.raw != "opaque-refresh" || !strings.Contains(w.Body.String(), `"access_token":"new-access"`) {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
}
func TestRefreshHandlerRejectsInvalidToken(t *testing.T) {
	h := NewRefreshHandler(&refreshStub{err: application.ErrInvalidRefreshToken}, time.Now)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/v1/auth/refresh", strings.NewReader(`{"refresh_token":"old"}`)))
	if w.Code != 401 {
		t.Fatal(w.Code)
	}
}
