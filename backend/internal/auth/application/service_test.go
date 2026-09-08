package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"tecnocable-go/backend/internal/auth/domain"
)

type customerProviderStub struct {
	customer domain.CustomerSnapshot
	err      error
}

func (stub customerProviderStub) Authenticate(context.Context, string, string) (domain.CustomerSnapshot, error) {
	return stub.customer, stub.err
}

type profileRepositoryStub struct {
	profile domain.Profile
	err     error
}

func (stub profileRepositoryStub) EnsurePrincipal(context.Context, domain.CustomerSnapshot) (domain.Profile, error) {
	return stub.profile, stub.err
}

type tokenServiceStub struct {
	accessToken  string
	refreshToken string
	expiresAt    time.Time
}

func (stub tokenServiceStub) Issue(context.Context, string) (IssuedTokens, error) {
	return IssuedTokens{
		AccessToken:  stub.accessToken,
		RefreshToken: stub.refreshToken,
		ExpiresAt:    stub.expiresAt,
	}, nil
}

func TestLoginCreatesSessionWithoutPersistingCommercialCustomer(t *testing.T) {
	expiresAt := time.Now().Add(15 * time.Minute)
	customer := domain.CustomerSnapshot{
		CustomerRef: "customer-123",
		DisplayName: "Hogar Tecnocable",
		Status:      domain.CustomerActive,
		Plan: domain.PlanSnapshot{
			Code:                 "familiar",
			Name:                 "Plan Familiar",
			MaxConcurrentStreams: 2,
		},
	}
	principal := domain.Profile{ID: "profile-123", CustomerRef: customer.CustomerRef, Name: "Principal", Type: domain.ProfileAdult, Principal: true}
	service := NewService(
		customerProviderStub{customer: customer},
		profileRepositoryStub{profile: principal},
		tokenServiceStub{accessToken: "access", refreshToken: "refresh", expiresAt: expiresAt},
	)

	session, err := service.Login(context.Background(), LoginCommand{DNI: "12345678", Password: "secret"})
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if session.Customer != customer {
		t.Fatalf("Customer = %#v, want %#v", session.Customer, customer)
	}
	if len(session.Profiles) != 1 || session.Profiles[0] != principal {
		t.Fatalf("Profiles = %#v, want principal profile", session.Profiles)
	}
	if session.AccessToken != "access" || session.RefreshToken != "refresh" {
		t.Fatalf("unexpected issued tokens: %#v", session)
	}
}

func TestLoginRejectsInactiveCustomerBeforeIssuingTokens(t *testing.T) {
	service := NewService(
		customerProviderStub{customer: domain.CustomerSnapshot{CustomerRef: "customer-123", Status: domain.CustomerSuspended}},
		profileRepositoryStub{},
		tokenServiceStub{},
	)

	_, err := service.Login(context.Background(), LoginCommand{DNI: "12345678", Password: "secret"})
	if !errors.Is(err, ErrCustomerInactive) {
		t.Fatalf("Login() error = %v, want ErrCustomerInactive", err)
	}
}

func TestLoginMapsProviderAuthenticationFailure(t *testing.T) {
	service := NewService(
		customerProviderStub{err: domain.ErrInvalidCredentials},
		profileRepositoryStub{},
		tokenServiceStub{},
	)

	_, err := service.Login(context.Background(), LoginCommand{DNI: "00000000", Password: "wrong"})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Login() error = %v, want ErrInvalidCredentials", err)
	}
}
