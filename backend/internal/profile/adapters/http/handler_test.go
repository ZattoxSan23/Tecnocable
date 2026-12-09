package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	authdomain "tecnocable-go/backend/internal/auth/domain"
	"testing"
)

type profilesStub struct{}

func (profilesStub) List(context.Context, string) ([]authdomain.Profile, error) {
	return []authdomain.Profile{{ID: "profile-1", Name: "Principal", Type: authdomain.ProfileAdult, Principal: true}}, nil
}
func TestListReturnsProfileMetadata(t *testing.T) {
	response := httptest.NewRecorder()
	NewHandler(profilesStub{}).List(response, httptest.NewRequest(http.MethodGet, "/v1/profiles", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"type":"ADULT"`) || !strings.Contains(response.Body.String(), `"maturity_level":0`) {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestAdultPINIndicatorIsOnlyReturnedForAdults(t *testing.T) {
	adult := profileResponse(authdomain.Profile{Type: authdomain.ProfileAdult, AdultPINConfigured: true})
	if adult["adult_pin_configured"] != true {
		t.Fatalf("adult indicator = %v", adult)
	}
	child := profileResponse(authdomain.Profile{Type: authdomain.ProfileKids})
	if _, exists := child["adult_pin_configured"]; exists {
		t.Fatalf("child exposed adult indicator: %v", child)
	}
}
