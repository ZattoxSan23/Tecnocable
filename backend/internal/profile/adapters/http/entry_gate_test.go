package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	authhttp "tecnocable-go/backend/internal/auth/adapters/http"
	authtoken "tecnocable-go/backend/internal/auth/adapters/token"
	authdomain "tecnocable-go/backend/internal/auth/domain"
	"tecnocable-go/backend/internal/profile/application"
)

type entryVerifier struct{ jti string }

func (v entryVerifier) Verify(string) (string, error) { return "customer", nil }
func (v entryVerifier) VerifySession(string) (authtoken.AccessIdentity, error) {
	return authtoken.AccessIdentity{ID: "customer", JTI: v.jti, ExpiresAt: time.Now().Add(time.Minute)}, nil
}

type entryAuthorizerStub struct {
	customer, profile, jti, proof string
	err                           error
}

type unlockStub struct {
	jti     string
	revoked bool
}

func (*unlockStub) List(context.Context, string) ([]authdomain.Profile, error) { return nil, nil }
func (s *unlockStub) UnlockEntry(_ context.Context, _, _, jti, pin string, expiry time.Time) (application.Grant, error) {
	s.jti = jti
	if pin != "1234" {
		return application.Grant{}, application.ErrInvalidPIN
	}
	return application.Grant{Token: "opaque-entry", ExpiresAt: expiry}, nil
}
func (s *unlockStub) RevokeEntry(_ context.Context, _, _, jti string) error {
	s.revoked = jti == s.jti
	return nil
}

func TestUnlockContractAndSessionRevocation(t *testing.T) {
	const profile = "550e8400-e29b-41d4-a716-446655440000"
	stub := &unlockStub{}
	mux := http.NewServeMux()
	handler := NewHandler(stub)
	mux.HandleFunc("POST /v1/profiles/{profile_id}/unlock", handler.VerifyProfilePIN)
	mux.HandleFunc("DELETE /v1/profiles/{profile_id}/unlock", handler.RevokeProfileUnlock)
	server := authhttp.RequireAccessToken(entryVerifier{jti: "jti-1"})(mux)
	req := httptest.NewRequest(http.MethodPost, "/v1/profiles/"+profile+"/unlock", strings.NewReader(`{"pin":"1234"}`))
	req.Header.Set("Authorization", "Bearer token")
	r := httptest.NewRecorder()
	server.ServeHTTP(r, req)
	var result struct {
		Token     string `json:"token"`
		ExpiresAt string `json:"expires_at"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if r.Code != http.StatusOK || result.Token != "opaque-entry" || result.ExpiresAt == "" || stub.jti != "jti-1" {
		t.Fatalf("status=%d result=%+v jti=%q", r.Code, result, stub.jti)
	}
	req = httptest.NewRequest(http.MethodDelete, "/v1/profiles/"+profile+"/unlock", nil)
	req.Header.Set("Authorization", "Bearer token")
	r = httptest.NewRecorder()
	server.ServeHTTP(r, req)
	if r.Code != http.StatusNoContent || !stub.revoked {
		t.Fatalf("revoke status=%d revoked=%v", r.Code, stub.revoked)
	}
}

func (s *entryAuthorizerStub) AuthorizeEntry(_ context.Context, customer, profile, jti, proof string) error {
	s.customer, s.profile, s.jti, s.proof = customer, profile, jti, proof
	return s.err
}

func TestEntryGateUsesBodyProfileAndValidatedSession(t *testing.T) {
	const profile = "550e8400-e29b-41d4-a716-446655440000"
	stub := &entryAuthorizerStub{err: application.ErrProfileUnlockRequired}
	called := false
	handler := authhttp.RequireAccessToken(entryVerifier{jti: "session-a"})(RequireEntry(stub, BodyProfileID, http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true })))
	req := httptest.NewRequest(http.MethodPost, "/v1/progress", strings.NewReader(`{"profile_id":"`+profile+`","content_type":"MOVIE"}`))
	req.Header.Set("Authorization", "Bearer token")
	req.Header.Set("X-Profile-Unlock", "adult-grant")
	r := httptest.NewRecorder()
	handler.ServeHTTP(r, req)
	if r.Code != http.StatusForbidden || called || stub.customer != "customer" || stub.profile != profile || stub.jti != "session-a" || stub.proof != "adult-grant" {
		t.Fatalf("status=%d called=%v stub=%+v", r.Code, called, stub)
	}
	stub.err = nil
	req = httptest.NewRequest(http.MethodPost, "/v1/progress", strings.NewReader(`{"profile_id":"`+profile+`"}`))
	req.Header.Set("Authorization", "Bearer token")
	handler.ServeHTTP(httptest.NewRecorder(), req)
	if !called {
		t.Fatal("authorized request blocked")
	}
	stub.err = errors.New("redis down")
	called = false
	req = httptest.NewRequest(http.MethodPost, "/v1/progress", strings.NewReader(`{"profile_id":"`+profile+`"}`))
	req.Header.Set("Authorization", "Bearer token")
	r = httptest.NewRecorder()
	handler.ServeHTTP(r, req)
	if r.Code != http.StatusServiceUnavailable || called {
		t.Fatalf("redis failure status=%d called=%v", r.Code, called)
	}
}
