package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"tecnocable-go/backend/internal/auth/domain"
)

type meCustomerStub struct{ found string }

func (stub *meCustomerStub) FindByRef(_ context.Context, ref string) (domain.CustomerSnapshot, error) {
	stub.found = ref
	return domain.CustomerSnapshot{CustomerRef: ref, DisplayName: "Titular", Status: domain.CustomerActive, Plan: domain.PlanSnapshot{Code: "family", Name: "Familiar", MaxConcurrentStreams: 4}}, nil
}

type meVerifierStub struct{}

func (meVerifierStub) Verify(token string) (string, error) { return "customer-1", nil }

func TestMeReturnsCommercialAccountForAuthorizedCustomer(t *testing.T) {
	provider := &meCustomerStub{}
	handler := RequireAccessToken(meVerifierStub{})(http.HandlerFunc(NewMeHandler(provider).ServeHTTP))
	request := httptest.NewRequest(http.MethodGet, "/v1/me", nil)
	request.Header.Set("Authorization", "Bearer test-token")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if provider.found != "customer-1" {
		t.Fatalf("looked up %q", provider.found)
	}
	var body struct {
		CustomerRef   string `json:"customer_ref"`
		DisplayName   string `json:"display_name"`
		ServiceStatus string `json:"service_status"`
		Plan          struct {
			Name                 string `json:"name"`
			MaxConcurrentStreams int    `json:"max_concurrent_streams"`
		} `json:"plan"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.CustomerRef != "customer-1" || body.DisplayName != "Titular" || body.ServiceStatus != "ACTIVE" || body.Plan.Name != "Familiar" || body.Plan.MaxConcurrentStreams != 4 {
		t.Fatalf("unexpected account: %#v", body)
	}
}

func TestMeRejectsAnonymousRequest(t *testing.T) {
	provider := &meCustomerStub{}
	handler := RequireAccessToken(meVerifierStub{})(http.HandlerFunc(NewMeHandler(provider).ServeHTTP))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v1/me", nil))
	if response.Code != http.StatusUnauthorized || provider.found != "" {
		t.Fatalf("status=%d lookup=%q", response.Code, provider.found)
	}
}
