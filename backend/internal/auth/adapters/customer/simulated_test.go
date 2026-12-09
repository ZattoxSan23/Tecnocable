package customer

import (
	"context"
	"errors"
	"testing"

	"tecnocable-go/backend/internal/auth/domain"
)

func TestSimulatedProviderAuthenticatesConfiguredAccount(t *testing.T) {
	provider := NewSimulatedProvider()

	customer, err := provider.Authenticate(context.Background(), "12345678", "123456")
	if err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if customer.CustomerRef != "sim-customer-12345678" || !customer.IsActive() {
		t.Fatalf("unexpected customer: %#v", customer)
	}
	if customer.Plan.MaxConcurrentStreams != 4 {
		t.Fatalf("stream limit = %d, want 4", customer.Plan.MaxConcurrentStreams)
	}
}

func TestSimulatedProviderRejectsUnknownCredentials(t *testing.T) {
	provider := NewSimulatedProvider()

	_, err := provider.Authenticate(context.Background(), "12345678", "wrong")
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("Authenticate() error = %v, want ErrInvalidCredentials", err)
	}
}
