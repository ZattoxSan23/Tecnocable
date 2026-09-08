package application

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"tecnocable-go/backend/internal/auth/domain"
)

type deviceAuthorizationStoreStub struct {
	created  DeviceAuthorizationRecord
	approved domain.CustomerSnapshot
	consumed domain.CustomerSnapshot
	err      error
}

func (stub *deviceAuthorizationStoreStub) Create(_ context.Context, record DeviceAuthorizationRecord) error {
	stub.created = record
	return stub.err
}

func (stub *deviceAuthorizationStoreStub) Approve(_ context.Context, _ string, customer domain.CustomerSnapshot) error {
	stub.approved = customer
	return stub.err
}

func (stub *deviceAuthorizationStoreStub) ConsumeApproved(_ context.Context, _ string) (domain.CustomerSnapshot, error) {
	return stub.consumed, stub.err
}

func TestBeginDeviceAuthorizationCreatesShortLivedOpaquePairing(t *testing.T) {
	now := time.Date(2026, 8, 30, 10, 0, 0, 0, time.UTC)
	store := &deviceAuthorizationStoreStub{}
	service := NewDeviceAuthorizationService(
		store, customerProviderStub{}, profileRepositoryStub{}, tokenServiceStub{},
		"https://go.tecnocable.pe/activate", 10*time.Minute, 3*time.Second,
		func() time.Time { return now }, bytes.NewReader(bytes.Repeat([]byte{7}, 128)),
	)

	authorization, err := service.Begin(context.Background(), "Sala", "ANDROID_TV")
	if err != nil {
		t.Fatalf("Begin() error = %v", err)
	}
	if authorization.DeviceCode == "" || store.created.DeviceCodeHash == "" {
		t.Fatal("device code and stored hash must be generated")
	}
	if strings.Contains(authorization.VerificationURIComplete, authorization.DeviceCode) {
		t.Fatal("verification URL leaked device secret")
	}
	if !strings.Contains(authorization.VerificationURIComplete, "code="+authorization.UserCode) {
		t.Fatalf("verification URL = %q, missing user code", authorization.VerificationURIComplete)
	}
	if store.created.ExpiresAt != now.Add(10*time.Minute) || authorization.ExpiresInSeconds != 600 || authorization.IntervalSeconds != 3 {
		t.Fatalf("unexpected expiry/poll values: record=%#v response=%#v", store.created, authorization)
	}
}

func TestApproveDeviceAuthorizationValidatesCustomerWithoutIssuingTokens(t *testing.T) {
	customer := activeDeviceCustomer()
	store := &deviceAuthorizationStoreStub{}
	service := NewDeviceAuthorizationService(
		store, customerProviderStub{customer: customer}, profileRepositoryStub{}, tokenServiceStub{},
		"https://go.tecnocable.pe/activate", 10*time.Minute, 3*time.Second,
		time.Now, bytes.NewReader(bytes.Repeat([]byte{3}, 128)),
	)

	if err := service.Approve(context.Background(), "ABCD-EFGH", "12345678", "secret"); err != nil {
		t.Fatalf("Approve() error = %v", err)
	}
	if store.approved != customer {
		t.Fatalf("approved customer = %#v, want %#v", store.approved, customer)
	}
}

func TestApproveDeviceAuthorizationRejectsInactiveCustomer(t *testing.T) {
	store := &deviceAuthorizationStoreStub{}
	service := NewDeviceAuthorizationService(
		store, customerProviderStub{customer: domain.CustomerSnapshot{CustomerRef: "customer-1", Status: domain.CustomerSuspended}},
		profileRepositoryStub{}, tokenServiceStub{}, "https://go.tecnocable.pe/activate",
		10*time.Minute, 3*time.Second, time.Now, bytes.NewReader(bytes.Repeat([]byte{3}, 128)),
	)

	err := service.Approve(context.Background(), "ABCD-EFGH", "12345678", "secret")
	if !errors.Is(err, ErrCustomerInactive) || store.approved.CustomerRef != "" {
		t.Fatalf("Approve() error = %v, approved = %#v", err, store.approved)
	}
}

func TestExchangeDeviceAuthorizationIssuesSessionOnlyAfterApproval(t *testing.T) {
	customer := activeDeviceCustomer()
	profile := domain.Profile{ID: "profile-1", CustomerRef: customer.CustomerRef, Name: "Principal", Type: domain.ProfileAdult, Principal: true}
	expiresAt := time.Now().Add(15 * time.Minute)
	store := &deviceAuthorizationStoreStub{consumed: customer}
	service := NewDeviceAuthorizationService(
		store, customerProviderStub{}, profileRepositoryStub{profile: profile},
		tokenServiceStub{accessToken: "access", refreshToken: "refresh", expiresAt: expiresAt},
		"https://go.tecnocable.pe/activate", 10*time.Minute, 3*time.Second,
		time.Now, bytes.NewReader(bytes.Repeat([]byte{3}, 128)),
	)

	session, err := service.Exchange(context.Background(), "opaque-device-code")
	if err != nil {
		t.Fatalf("Exchange() error = %v", err)
	}
	if session.AccessToken != "access" || session.RefreshToken != "refresh" || len(session.Profiles) != 1 {
		t.Fatalf("unexpected session: %#v", session)
	}
}

func activeDeviceCustomer() domain.CustomerSnapshot {
	return domain.CustomerSnapshot{
		CustomerRef: "customer-1", DisplayName: "Hogar Tecnocable", Status: domain.CustomerActive,
		Plan: domain.PlanSnapshot{Code: "family", Name: "Familiar", MaxConcurrentStreams: 2},
	}
}
