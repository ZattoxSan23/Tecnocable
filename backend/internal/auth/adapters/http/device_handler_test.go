package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"tecnocable-go/backend/internal/auth/application"
	"tecnocable-go/backend/internal/auth/domain"
)

type deviceAuthorizationUseCaseStub struct {
	authorization application.DeviceAuthorization
	session       application.Session
	err           error
	approvedCode  string
	approvedDNI   string
	beginPlatform string
}

func (stub *deviceAuthorizationUseCaseStub) Begin(_ context.Context, _, platform string) (application.DeviceAuthorization, error) {
	stub.beginPlatform = platform
	return stub.authorization, stub.err
}

func TestCreateDeviceAuthorizationAcceptsTVPlatforms(t *testing.T) {
	for _, test := range []struct {
		platform string
		status   int
	}{
		{"ANDROID_TV", http.StatusCreated},
		{"WEBOS_TV", http.StatusCreated},
		{"TIZEN_TV", http.StatusCreated},
		{"UNKNOWN", http.StatusBadRequest},
	} {
		t.Run(test.platform, func(t *testing.T) {
			stub := &deviceAuthorizationUseCaseStub{}
			body, _ := json.Marshal(map[string]string{"device_name": "Sala LG", "platform": test.platform})
			response := httptest.NewRecorder()
			NewDeviceHandler(stub, time.Now).Begin(response, httptest.NewRequest(http.MethodPost, "/v1/auth/device/authorizations", strings.NewReader(string(body))))
			if response.Code != test.status {
				t.Fatalf("status = %d; want %d", response.Code, test.status)
			}
			if test.status == http.StatusCreated && stub.beginPlatform != test.platform {
				t.Fatalf("platform = %q", stub.beginPlatform)
			}
		})
	}
}
func (stub *deviceAuthorizationUseCaseStub) Approve(_ context.Context, code, dni, _ string) error {
	stub.approvedCode, stub.approvedDNI = code, dni
	return stub.err
}
func (stub *deviceAuthorizationUseCaseStub) Exchange(context.Context, string) (application.Session, error) {
	return stub.session, stub.err
}

func TestCreateDeviceAuthorizationReturnsPublicPairingContract(t *testing.T) {
	useCase := &deviceAuthorizationUseCaseStub{authorization: application.DeviceAuthorization{
		DeviceCode: "device-secret", UserCode: "ABCD-EFGH",
		VerificationURI:         "https://go.tecnocable.pe/activate",
		VerificationURIComplete: "https://go.tecnocable.pe/activate?code=ABCD-EFGH",
		ExpiresInSeconds:        600, IntervalSeconds: 3,
	}}
	handler := NewDeviceHandler(useCase, time.Now)
	request := httptest.NewRequest(http.MethodPost, "/v1/auth/device/authorizations", strings.NewReader(`{"device_name":"Sala","platform":"ANDROID_TV"}`))
	response := httptest.NewRecorder()

	handler.Begin(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	var body map[string]any
	_ = json.Unmarshal(response.Body.Bytes(), &body)
	if body["device_code"] != "device-secret" || body["user_code"] != "ABCD-EFGH" || body["expires_in_seconds"] != float64(600) {
		t.Fatalf("body = %#v", body)
	}
}

func TestApproveDeviceAuthorizationReturnsNoTokensToBrowser(t *testing.T) {
	useCase := &deviceAuthorizationUseCaseStub{}
	handler := NewDeviceHandler(useCase, time.Now)
	request := httptest.NewRequest(http.MethodPost, "/v1/auth/device/authorizations/ABCD-EFGH/approve", strings.NewReader(`{"dni":"12345678","password":"secret"}`))
	request.SetPathValue("user_code", "ABCD-EFGH")
	response := httptest.NewRecorder()

	handler.Approve(response, request)

	if response.Code != http.StatusNoContent || response.Body.Len() != 0 {
		t.Fatalf("status = %d, body = %q", response.Code, response.Body.String())
	}
	if useCase.approvedCode != "ABCD-EFGH" || useCase.approvedDNI != "12345678" {
		t.Fatalf("approval = code %q DNI %q", useCase.approvedCode, useCase.approvedDNI)
	}
}

func TestExchangeDeviceAuthorizationMapsPendingState(t *testing.T) {
	handler := NewDeviceHandler(&deviceAuthorizationUseCaseStub{err: application.ErrAuthorizationPending}, time.Now)
	request := httptest.NewRequest(http.MethodPost, "/v1/auth/device/token", strings.NewReader(`{"device_code":"abcdefghijklmnopqrstuvwxyz0123456789ABCDEFG"}`))
	response := httptest.NewRecorder()

	handler.Exchange(response, request)

	if response.Code != http.StatusPreconditionRequired || !strings.Contains(response.Body.String(), "AUTHORIZATION_PENDING") {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
}

func TestExchangeDeviceAuthorizationReturnsSameSessionEnvelopeAsLogin(t *testing.T) {
	now := time.Date(2026, 8, 30, 12, 0, 0, 0, time.UTC)
	customer := domain.CustomerSnapshot{
		CustomerRef: "customer-1", DisplayName: "Hogar", Status: domain.CustomerActive,
		Plan: domain.PlanSnapshot{Code: "family", Name: "Familiar", MaxConcurrentStreams: 2},
	}
	useCase := &deviceAuthorizationUseCaseStub{session: application.Session{
		AccessToken: "access", RefreshToken: "refresh", ExpiresAt: now.Add(15 * time.Minute), Customer: customer,
		Profiles: []domain.Profile{{ID: "profile-1", Name: "Principal", Type: domain.ProfileAdult, Principal: true}},
	}}
	handler := NewDeviceHandler(useCase, func() time.Time { return now })
	request := httptest.NewRequest(http.MethodPost, "/v1/auth/device/token", strings.NewReader(`{"device_code":"abcdefghijklmnopqrstuvwxyz0123456789ABCDEFG"}`))
	response := httptest.NewRecorder()

	handler.Exchange(response, request)

	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"access_token":"access"`) || !strings.Contains(response.Body.String(), `"profiles"`) {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
}

func TestApproveDeviceAuthorizationMapsInvalidCredentials(t *testing.T) {
	handler := NewDeviceHandler(&deviceAuthorizationUseCaseStub{err: application.ErrInvalidCredentials}, time.Now)
	request := httptest.NewRequest(http.MethodPost, "/v1/auth/device/authorizations/ABCD-EFGH/approve", strings.NewReader(`{"dni":"12345678","password":"wrong"}`))
	request.SetPathValue("user_code", "ABCD-EFGH")
	response := httptest.NewRecorder()

	handler.Approve(response, request)

	if response.Code != http.StatusUnauthorized || !strings.Contains(response.Body.String(), "INVALID_CREDENTIALS") {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
}
