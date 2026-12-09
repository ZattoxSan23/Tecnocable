package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"tecnocable-go/backend/internal/auth/application"
	"tecnocable-go/backend/internal/auth/domain"
)

type loginUseCaseStub struct {
	session application.Session
	err     error
	command application.LoginCommand
}

func (stub *loginUseCaseStub) Login(_ context.Context, command application.LoginCommand) (application.Session, error) {
	stub.command = command
	return stub.session, stub.err
}

func TestLoginReturnsPlatformNeutralSession(t *testing.T) {
	useCase := &loginUseCaseStub{session: application.Session{
		AccessToken: "access", RefreshToken: "refresh",
		ExpiresAt: time.Now().Add(15 * time.Minute),
		Customer: domain.CustomerSnapshot{
			CustomerRef: "customer-123", DisplayName: "Cliente", Status: domain.CustomerActive,
			Plan: domain.PlanSnapshot{Code: "familiar", Name: "Familiar", MaxConcurrentStreams: 2},
		},
		Profiles: []domain.Profile{{ID: "profile-123", Name: "Principal", Type: domain.ProfileAdult, Principal: true, HasProfilePIN: true}},
	}}
	handler := NewHandler(useCase, func() time.Time { return time.Now() })
	request := httptest.NewRequest(http.MethodPost, "/v1/auth/login", strings.NewReader(`{"dni":"12345678","password":"123456"}`))
	response := httptest.NewRecorder()

	handler.Login(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", response.Code, response.Body.String())
	}
	if useCase.command.DNI != "12345678" || useCase.command.Password != "123456" {
		t.Fatalf("command = %#v", useCase.command)
	}
	body := response.Body.String()
	if !strings.Contains(body, `"access_token":"access"`) || strings.Contains(body, "password") {
		t.Fatalf("unexpected response body: %s", body)
	}
	if !strings.Contains(body, `"has_profile_pin":true`) || strings.Contains(body, "pin_hash") {
		t.Fatalf("profile PIN flag missing or hash leaked: %s", body)
	}
}

func TestLoginRejectsMalformedDNIWithoutCallingUseCase(t *testing.T) {
	useCase := &loginUseCaseStub{}
	handler := NewHandler(useCase, time.Now)
	request := httptest.NewRequest(http.MethodPost, "/v1/auth/login", strings.NewReader(`{"dni":"12ab","password":"secret"}`))
	response := httptest.NewRecorder()

	handler.Login(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
	if useCase.command.DNI != "" {
		t.Fatal("use case must not run for invalid input")
	}
}

func TestLoginPassesUsernameAndRejectsMixedIdentities(t *testing.T) {
	useCase := &loginUseCaseStub{}
	handler := NewHandler(useCase, time.Now)
	request := httptest.NewRequest(http.MethodPost, "/v1/auth/login", strings.NewReader(`{"username":"12345678-01","password":"secret"}`))
	response := httptest.NewRecorder()
	handler.Login(response, request)
	if useCase.command.Username != "12345678-01" || useCase.command.DNI != "" {
		t.Fatalf("username not passed: %#v", useCase.command)
	}
	request = httptest.NewRequest(http.MethodPost, "/v1/auth/login", strings.NewReader(`{"username":"12345678-01","dni":"12345678","password":"secret"}`))
	response = httptest.NewRecorder()
	handler.Login(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("mixed identities: %d", response.Code)
	}
}

func TestLoginMapsInvalidCredentialsWithoutLeakingDetails(t *testing.T) {
	useCase := &loginUseCaseStub{err: application.ErrInvalidCredentials}
	handler := NewHandler(useCase, time.Now)
	request := httptest.NewRequest(http.MethodPost, "/v1/auth/login", strings.NewReader(`{"dni":"12345678","password":"wrong"}`))
	response := httptest.NewRecorder()

	handler.Login(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
	}
	if strings.Contains(response.Body.String(), "wrong") {
		t.Fatalf("response leaked credentials: %s", response.Body.String())
	}
}
