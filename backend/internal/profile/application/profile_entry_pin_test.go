package application

import (
	"context"
	"errors"
	"sync"
	"testing"

	authdomain "tecnocable-go/backend/internal/auth/domain"
)

type entryPINProfiles struct {
	profilesMemory
	mu   sync.Mutex
	hash string
}

func (r *entryPINProfiles) WithProfilePINLock(_ context.Context, _ string, fn func(ProfilePINState) error) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return fn(r)
}
func (r *entryPINProfiles) GetProfilePINHash(context.Context, string) (string, error) {
	return r.hash, nil
}
func (r *entryPINProfiles) UpsertProfilePINHash(_ context.Context, _ string, hash string) error {
	r.hash = hash
	return nil
}
func (r *entryPINProfiles) DeleteProfilePINHash(context.Context, string) error {
	r.hash = ""
	return nil
}

func TestProfileEntryPINLifecycle(t *testing.T) {
	ctx := context.Background()
	repo := &entryPINProfiles{}
	repo.ownedProfile = authdomain.Profile{ID: "profile-1", CustomerRef: "customer-1"}
	service := NewService(repo, hasherStub{})
	if err := service.SetProfilePIN(ctx, "customer-1", "profile-1", "", "1234"); err != nil {
		t.Fatal(err)
	}
	if repo.hash == "1234" || repo.hash == "" {
		t.Fatalf("PIN stored in cleartext or missing: %q", repo.hash)
	}
	if err := service.SetProfilePIN(ctx, "customer-1", "profile-1", "", "5678"); !errors.Is(err, ErrCurrentPINRequired) {
		t.Fatalf("missing current PIN: %v", err)
	}
	if err := service.SetProfilePIN(ctx, "customer-1", "profile-1", "9999", "5678"); !errors.Is(err, ErrInvalidPIN) {
		t.Fatalf("wrong current PIN: %v", err)
	}
	if err := service.SetProfilePIN(ctx, "customer-1", "profile-1", "1234", "5678"); err != nil {
		t.Fatal(err)
	}
	if err := service.DeleteProfilePIN(ctx, "customer-1", "profile-1", "1234"); !errors.Is(err, ErrInvalidPIN) {
		t.Fatalf("stale PIN removed lock: %v", err)
	}
	if err := service.DeleteProfilePIN(ctx, "customer-1", "profile-1", ""); !errors.Is(err, ErrCurrentPINRequired) {
		t.Fatalf("missing PIN removed lock: %v", err)
	}
	if err := service.DeleteProfilePIN(ctx, "customer-2", "profile-1", "5678"); !errors.Is(err, ErrProfileNotFound) {
		t.Fatalf("other customer removed lock: %v", err)
	}
	if err := service.DeleteProfilePIN(ctx, "customer-1", "profile-1", "5678"); err != nil {
		t.Fatal(err)
	}
	if repo.hash != "" {
		t.Fatal("PIN hash remains after deletion")
	}
}
