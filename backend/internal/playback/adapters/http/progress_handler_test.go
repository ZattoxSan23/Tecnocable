package http

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	authhttp "tecnocable-go/backend/internal/auth/adapters/http"
	"tecnocable-go/backend/internal/playback/application"
	"tecnocable-go/backend/internal/playback/domain"
)

type progressUseCaseStub struct {
	err         error
	customerRef string
	grant       string
}

func (stub *progressUseCaseStub) GetProgress(context.Context, string, string, domain.ContentType, string) (domain.Progress, error) {
	return domain.Progress{}, stub.err
}
func (stub *progressUseCaseStub) SaveProgress(_ context.Context, customerRef, _ string, _ domain.ContentType, _ string, _, _ int64, grant ...string) error {
	stub.customerRef = customerRef
	if len(grant) > 0 {
		stub.grant = grant[0]
	}
	return stub.err
}
func (stub *progressUseCaseStub) ListProgress(context.Context, string, string) ([]domain.Progress, error) {
	return nil, stub.err
}

func TestSaveProgressUsesAuthenticatedCustomer(t *testing.T) {
	useCase := &progressUseCaseStub{}
	handler := NewProgressHandler(useCase)
	request := httptest.NewRequest(http.MethodPost, "/v1/progress", bytes.NewBufferString(`{"profile_id":"50000000-0000-0000-0000-000000000001","content_type":"MOVIE","content_id":"20000000-0000-0000-0000-000000000001","position_seconds":30,"duration_seconds":100}`))
	request.Header.Set("Authorization", "Bearer token")
	request.Header.Set("X-Parental-Grant", "profile-grant")
	response := httptest.NewRecorder()

	authhttp.RequireAccessToken(verifierStub{})(http.HandlerFunc(handler.Save)).ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	if useCase.customerRef != "customer-1" {
		t.Fatalf("customer ref=%q", useCase.customerRef)
	}
	if useCase.grant != "profile-grant" {
		t.Fatalf("grant=%q", useCase.grant)
	}
}

func TestSaveProgressMapsRevokedAdultAccessToPolicyErrors(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{
		{application.ErrParentalAuthorizationRequired, http.StatusForbidden, "PARENTAL_AUTHORIZATION_REQUIRED"},
		{application.ErrParentalSetupRequired, http.StatusForbidden, "PARENTAL_SETUP_REQUIRED"},
		{application.ErrContentUnavailable, http.StatusNotFound, "CONTENT_UNAVAILABLE"},
	} {
		request := httptest.NewRequest(http.MethodPost, "/v1/progress", bytes.NewBufferString(`{"profile_id":"50000000-0000-0000-0000-000000000001","content_type":"MOVIE","content_id":"20000000-0000-0000-0000-000000000001","position_seconds":30,"duration_seconds":100}`))
		request.Header.Set("Authorization", "Bearer token")
		response := httptest.NewRecorder()
		authhttp.RequireAccessToken(verifierStub{})(http.HandlerFunc(NewProgressHandler(&progressUseCaseStub{err: tc.err}).Save)).ServeHTTP(response, request)
		if response.Code != tc.status || !bytes.Contains(response.Body.Bytes(), []byte(tc.code)) {
			t.Errorf("%v: status=%d body=%s", tc.err, response.Code, response.Body.String())
		}
	}
}

func TestGetProgressMapsForeignProfileToForbidden(t *testing.T) {
	useCase := &progressUseCaseStub{err: application.ErrProfileNotOwned}
	handler := NewProgressHandler(useCase)
	request := httptest.NewRequest(http.MethodGet, "/v1/progress/50000000-0000-0000-0000-000000000001/MOVIE/20000000-0000-0000-0000-000000000001", nil)
	request.SetPathValue("profile_id", "50000000-0000-0000-0000-000000000001")
	request.SetPathValue("content_type", "MOVIE")
	request.SetPathValue("content_id", "20000000-0000-0000-0000-000000000001")
	request.Header.Set("Authorization", "Bearer token")
	response := httptest.NewRecorder()

	authhttp.RequireAccessToken(verifierStub{})(http.HandlerFunc(handler.Get)).ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestProgressRejectsLiveChannelType(t *testing.T) {
	handler := NewProgressHandler(&progressUseCaseStub{})
	request := httptest.NewRequest(http.MethodPost, "/v1/progress", bytes.NewBufferString(`{"profile_id":"50000000-0000-0000-0000-000000000001","content_type":"CHANNEL","content_id":"20000000-0000-0000-0000-000000000001","position_seconds":30,"duration_seconds":100}`))
	request.Header.Set("Authorization", "Bearer token")
	response := httptest.NewRecorder()

	authhttp.RequireAccessToken(verifierStub{})(http.HandlerFunc(handler.Save)).ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}
