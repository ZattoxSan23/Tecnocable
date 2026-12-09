package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	authhttp "tecnocable-go/backend/internal/auth/adapters/http"
	authtoken "tecnocable-go/backend/internal/auth/adapters/token"
	"tecnocable-go/backend/internal/profile/application"
)

type managementHTTPStub struct {
	mutationsStub
	managementProof, jti        string
	recovered, updated, revoked bool
}

func (s *managementHTTPStub) AuthorizeManagement(_ context.Context, _, jti, proof string) error {
	s.managementProof, s.jti = proof, jti
	if proof != "management-proof" || jti != "session-a" {
		return application.ErrManagementAuthorizationRequired
	}
	return nil
}
func (s *managementHTTPStub) AuthorizeCreate(ctx context.Context, customer, jti, proof string, _ application.Command) (bool, error) {
	return false, s.AuthorizeManagement(ctx, customer, jti, proof)
}
func (s *managementHTTPStub) CreateManagementGrant(_ context.Context, _, jti string, expiry time.Time, dni, password string) (application.Grant, error) {
	if jti != "session-a" || dni != "12345678" || password != "secret" {
		return application.Grant{}, application.ErrManagementAuthorizationRequired
	}
	return application.Grant{Token: "management-proof", ExpiresAt: expiry}, nil
}
func (s *managementHTTPStub) RevokeManagementGrant(_ context.Context, customer, jti string) error {
	s.revoked = customer == "customer-1" && jti == "session-a"
	return nil
}
func (s *managementHTTPStub) SetProfilePIN(context.Context, string, string, string, string) error {
	s.updated = true
	return nil
}
func (s *managementHTTPStub) RecoverProfilePIN(context.Context, string, string, string) error {
	s.recovered = true
	return nil
}
func (s *managementHTTPStub) DeleteProfilePIN(context.Context, string, string, string) error {
	s.updated = true
	return nil
}
func (s *managementHTTPStub) RecoverDeleteProfilePIN(context.Context, string, string) error {
	s.recovered = true
	return nil
}
func (s *managementHTTPStub) VerifyProfilePIN(context.Context, string, string, string) error {
	return nil
}

type managementVerifier struct{}

func (managementVerifier) Verify(string) (string, error) { return "customer-1", nil }
func (managementVerifier) VerifySession(string) (authtoken.AccessIdentity, error) {
	return authtoken.AccessIdentity{ID: "customer-1", JTI: "session-a", ExpiresAt: time.Now().Add(time.Minute)}, nil
}

func TestManagementHTTPContractAndLockedTargetRecovery(t *testing.T) {
	const id = "550e8400-e29b-41d4-a716-446655440000"
	stub := &managementHTTPStub{}
	h := NewHandler(stub)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/profiles/management-grants", h.ManagementGrant)
	mux.HandleFunc("DELETE /v1/profiles/management-grants", h.RevokeManagementGrant)
	mux.HandleFunc("PATCH /v1/profiles/{profile_id}", h.Update)
	mux.HandleFunc("PUT /v1/profiles/{profile_id}/pin", h.SetProfilePIN)
	mux.HandleFunc("DELETE /v1/profiles/{profile_id}/pin", h.DeleteProfilePIN)
	server := authhttp.RequireAccessToken(managementVerifier{})(mux)
	call := func(method, path, body, proof string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer access")
		req.Header.Set("X-Profile-Management", proof)
		r := httptest.NewRecorder()
		server.ServeHTTP(r, req)
		return r
	}
	if r := call("POST", "/v1/profiles/management-grants", `{"dni":"12345678","password":"secret"}`, ""); r.Code != 200 || !strings.Contains(r.Body.String(), `"token":"management-proof"`) {
		t.Fatalf("grant: %d %s", r.Code, r.Body.String())
	}
	for _, tc := range []struct{ method, suffix, body string }{{"PATCH", "", `{"name":"Nuevo"}`}, {"PUT", "/pin", `{"new_pin":"5678"}`}, {"DELETE", "/pin", `{"current_pin":""}`}} {
		if r := call(tc.method, "/v1/profiles/"+id+tc.suffix, tc.body, "adult-grant"); r.Code != 403 || !strings.Contains(r.Body.String(), "PROFILE_MANAGEMENT_REQUIRED") {
			t.Fatalf("adult grant accepted: %d %s", r.Code, r.Body.String())
		}
		if r := call(tc.method, "/v1/profiles/"+id+tc.suffix, tc.body, "management-proof"); r.Code >= 300 {
			t.Fatalf("management denied: %d %s", r.Code, r.Body.String())
		}
	}
	if !stub.recovered || stub.jti != "session-a" {
		t.Fatalf("recovery=%v jti=%q", stub.recovered, stub.jti)
	}
	if r := call("DELETE", "/v1/profiles/management-grants", "", ""); r.Code != 204 || !stub.revoked {
		t.Fatalf("revoke: %d %s", r.Code, r.Body.String())
	}
}
