package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	authdomain "tecnocable-go/backend/internal/auth/domain"
)

type profilesStub struct{}
func (profilesStub) List(context.Context, string) ([]authdomain.Profile, error) {
	return []authdomain.Profile{{ID:"profile-1", Name:"Principal", Type:authdomain.ProfileAdult, Principal:true}}, nil
}
func TestListReturnsProfileMetadata(t *testing.T) {
	response := httptest.NewRecorder()
	NewHandler(profilesStub{}).List(response, httptest.NewRequest(http.MethodGet, "/v1/profiles", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"type":"ADULT"`) {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}
