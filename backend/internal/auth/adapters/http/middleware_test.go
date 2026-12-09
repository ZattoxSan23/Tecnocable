package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type accessVerifierStub struct {
	customerRef string
	err         error
}

func (stub accessVerifierStub) Verify(string) (string, error) { return stub.customerRef, stub.err }

func TestRequireAccessTokenAddsCustomerReferenceToContext(t *testing.T) {
	handler := RequireAccessToken(accessVerifierStub{customerRef: "customer-123"})(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if CustomerRef(request.Context()) != "customer-123" {
			t.Fatalf("CustomerRef() = %q", CustomerRef(request.Context()))
		}
		response.WriteHeader(http.StatusNoContent)
	}))
	request := httptest.NewRequest(http.MethodGet, "/v1/channels", nil)
	request.Header.Set("Authorization", "Bearer signed-token")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", response.Code)
	}
}

func TestRequireAccessTokenRejectsMissingToken(t *testing.T) {
	handler := RequireAccessToken(accessVerifierStub{})(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("protected handler should not run")
	}))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v1/channels", nil))

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", response.Code)
	}
}
