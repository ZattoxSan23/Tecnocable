package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	authhttp "tecnocable-go/backend/internal/auth/adapters/http"
	authdomain "tecnocable-go/backend/internal/auth/domain"
)

type entryPINStub struct {
	customer, profile, pin string
	err                    error
}

func (s *entryPINStub) List(context.Context, string) ([]authdomain.Profile, error) {
	return []authdomain.Profile{{ID: "profile-1", Type: authdomain.ProfileAdult, HasProfilePIN: true}}, nil
}
func (s *entryPINStub) SetProfilePIN(context.Context, string, string, string, string) error {
	return nil
}
func (s *entryPINStub) VerifyProfilePIN(context.Context, string, string, string) error { return nil }
func (s *entryPINStub) DeleteProfilePIN(_ context.Context, customer, profile, pin string) error {
	s.customer, s.profile, s.pin = customer, profile, pin
	return s.err
}

func TestListExposesEntryPINIndicatorWithoutHash(t *testing.T) {
	r := httptest.NewRecorder()
	NewHandler(&entryPINStub{}).List(r, httptest.NewRequest(http.MethodGet, "/v1/profiles", nil))
	if !strings.Contains(r.Body.String(), `"has_profile_pin":true`) || strings.Contains(r.Body.String(), "pin_hash") {
		t.Fatalf("body=%s", r.Body.String())
	}
}

func TestDeleteEntryPINRequiresManagementProof(t *testing.T) {
	s := &managementHTTPStub{}
	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /v1/profiles/{profile_id}/pin", NewHandler(s).DeleteProfilePIN)
	req := httptest.NewRequest(http.MethodDelete, "/v1/profiles/550e8400-e29b-41d4-a716-446655440000/pin", strings.NewReader(`{"current_pin":""}`))
	req.Header.Set("Authorization", "Bearer access")
	r := httptest.NewRecorder()
	authhttp.RequireAccessToken(managementVerifier{})(mux).ServeHTTP(r, req)
	if r.Code != http.StatusForbidden || !strings.Contains(r.Body.String(), "PROFILE_MANAGEMENT_REQUIRED") || s.recovered {
		t.Fatalf("status=%d body=%s recovery=%v", r.Code, r.Body.String(), s.recovered)
	}
}
