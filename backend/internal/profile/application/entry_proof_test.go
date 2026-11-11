package application

import (
	"context"
	"errors"
	"testing"
	"time"

	authdomain "tecnocable-go/backend/internal/auth/domain"
)

type entryStoreStub struct {
	proof   string
	expiry  time.Time
	revoked bool
	err     error
}

func (s *entryStoreStub) Put(_ context.Context, _, _, _, proof string, expiry time.Time) error {
	s.proof, s.expiry = proof, expiry
	return s.err
}
func (s *entryStoreStub) Valid(_ context.Context, _, _, _, proof string) (bool, error) {
	return !s.revoked && proof != "" && proof == s.proof, s.err
}
func (s *entryStoreStub) Revoke(context.Context, string, string, string) error {
	s.revoked = true
	return s.err
}
func (s *entryStoreStub) RevokeProfile(context.Context, string, string) error {
	s.revoked = true
	return s.err
}

func TestEntryProofRequiredOnlyForLockedOwnedProfile(t *testing.T) {
	repo := &entryPINProfiles{}
	repo.ownedProfile = authdomain.Profile{ID: "profile-1", CustomerRef: "customer-1", HasProfilePIN: true}
	store := &entryStoreStub{}
	svc := NewService(repo, hasherStub{}).WithEntryStore(store)
	ctx := context.Background()
	if err := svc.AuthorizeEntry(ctx, "customer-1", "profile-1", "jti", ""); !errors.Is(err, ErrProfileUnlockRequired) {
		t.Fatalf("missing proof: %v", err)
	}
	if err := svc.AuthorizeEntry(ctx, "customer-1", "profile-1", "jti", "adult-grant"); !errors.Is(err, ErrProfileUnlockRequired) {
		t.Fatalf("adult grant: %v", err)
	}
	repo.ownedProfile.HasProfilePIN = false
	if err := svc.AuthorizeEntry(ctx, "customer-1", "profile-1", "jti", ""); err != nil {
		t.Fatalf("unlocked profile: %v", err)
	}
	if err := svc.AuthorizeEntry(ctx, "other", "profile-1", "jti", ""); !errors.Is(err, ErrProfileNotFound) {
		t.Fatalf("foreign profile: %v", err)
	}
}

func TestUnlockEntryExpiresWithAccessTokenAndRevokesPerSession(t *testing.T) {
	repo := &entryPINProfiles{hash: "hash-of-1234"}
	repo.ownedProfile = authdomain.Profile{ID: "profile-1", CustomerRef: "customer-1", HasProfilePIN: true}
	store := &entryStoreStub{}
	svc := NewService(repo, hasherStub{}).WithEntryStore(store)
	ctx := context.Background()
	accessExpiry := time.Now().Add(30 * time.Second)
	grant, err := svc.UnlockEntry(ctx, "customer-1", "profile-1", "jti", "1234", accessExpiry)
	if err != nil || grant.Token == "" || grant.ExpiresAt.After(accessExpiry) || !grant.ExpiresAt.Equal(store.expiry) {
		t.Fatalf("grant=%+v err=%v expiry=%v", grant, err, store.expiry)
	}
	if err := svc.AuthorizeEntry(ctx, "customer-1", "profile-1", "jti", grant.Token); err != nil {
		t.Fatal(err)
	}
	if err := svc.RevokeEntry(ctx, "customer-1", "profile-1", "jti"); err != nil {
		t.Fatal(err)
	}
	if err := svc.AuthorizeEntry(ctx, "customer-1", "profile-1", "jti", grant.Token); !errors.Is(err, ErrProfileUnlockRequired) {
		t.Fatalf("revoked proof: %v", err)
	}
	if _, err := svc.UnlockEntry(ctx, "customer-1", "profile-1", "other", "9999", accessExpiry); !errors.Is(err, ErrInvalidPIN) {
		t.Fatalf("wrong PIN: %v", err)
	}
}

func TestEntryUnlockOutlivesAccessTokenWhenBoundToRefreshSession(t *testing.T) {
	repo := &entryPINProfiles{hash: "hash-of-1234"}
	repo.ownedProfile = authdomain.Profile{ID: "profile-1", CustomerRef: "customer-1", HasProfilePIN: true}
	store := &entryStoreStub{}
	svc := NewService(repo, hasherStub{}).WithEntryStore(store).WithEntryTTL(24 * time.Hour)
	accessExpiry := time.Now().Add(30 * time.Second)

	grant, err := svc.UnlockEntry(context.Background(), "customer-1", "profile-1", "session-1", "1234", accessExpiry)
	if err != nil {
		t.Fatal(err)
	}
	if !grant.ExpiresAt.After(accessExpiry) || !grant.ExpiresAt.Equal(store.expiry) {
		t.Fatalf("entry proof should survive access-token renewal: grant=%v access=%v", grant.ExpiresAt, accessExpiry)
	}
}

func TestChangingEntryPINRevokesIssuedProof(t *testing.T) {
	repo := &entryPINProfiles{hash: "hash-of-1234"}
	repo.ownedProfile = authdomain.Profile{ID: "profile-1", CustomerRef: "customer-1", HasProfilePIN: true}
	store := &entryStoreStub{proof: "old-proof"}
	svc := NewService(repo, hasherStub{}).WithEntryStore(store)
	if err := svc.SetProfilePIN(context.Background(), "customer-1", "profile-1", "1234", "5678"); err != nil {
		t.Fatal(err)
	}
	if !store.revoked || repo.hash != "hash-of-5678" {
		t.Fatalf("proof revoked=%v hash=%q", store.revoked, repo.hash)
	}
}
