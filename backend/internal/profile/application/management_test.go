package application

import (
	"context"
	"errors"
	"testing"
	"time"

	authdomain "tecnocable-go/backend/internal/auth/domain"
)

type managementProvider struct{ customer authdomain.CustomerSnapshot }

func (p managementProvider) Authenticate(context.Context, string, string) (authdomain.CustomerSnapshot, error) {
	return p.customer, nil
}

type managementStoreMemory struct {
	customer, jti, proof string
	expiry               time.Time
}

func (s *managementStoreMemory) Put(_ context.Context, customer, jti, proof string, expiry time.Time) error {
	s.customer, s.jti, s.proof, s.expiry = customer, jti, proof, expiry
	return nil
}
func (s *managementStoreMemory) Valid(_ context.Context, customer, jti, proof string) (bool, error) {
	return customer == s.customer && jti == s.jti && proof != "" && proof == s.proof, nil
}
func (s *managementStoreMemory) Revoke(_ context.Context, customer, jti string) error {
	if customer == s.customer && jti == s.jti {
		s.proof = ""
	}
	return nil
}

func TestManagementProofNeedsReauthAndSession(t *testing.T) {
	ctx := context.Background()
	profiles := &profilesMemory{listedProfiles: []authdomain.Profile{{ID: "principal", CustomerRef: "customer-1", Type: authdomain.ProfileAdult, Principal: true}}}
	store := &managementStoreMemory{}
	svc := NewService(profiles, &grantsMemory{customer: "customer-1", profileID: "principal", token: "adult-grant"}).WithManagement(managementProvider{authdomain.CustomerSnapshot{CustomerRef: "customer-1", Status: authdomain.CustomerActive}}, store)
	if err := svc.AuthorizeManagement(ctx, "customer-1", "session-1", "adult-grant"); !errors.Is(err, ErrManagementAuthorizationRequired) {
		t.Fatalf("adult grant accepted: %v", err)
	}
	grant, err := svc.CreateManagementGrant(ctx, "customer-1", "session-1", time.Now().Add(time.Minute), "12345678", "secret")
	if err != nil || grant.Token == "" || grant.ExpiresAt.After(time.Now().Add(time.Minute)) {
		t.Fatalf("grant=%+v err=%v", grant, err)
	}
	if err := svc.AuthorizeManagement(ctx, "customer-1", "session-1", grant.Token); err != nil {
		t.Fatal(err)
	}
	if err := svc.RevokeManagementGrant(ctx, "customer-1", "session-2"); err != nil {
		t.Fatal(err)
	}
	if err := svc.AuthorizeManagement(ctx, "customer-1", "session-1", grant.Token); err != nil {
		t.Fatalf("other session revoked proof: %v", err)
	}
	for _, tc := range []struct{ customer, jti, token string }{{"other", "session-1", grant.Token}, {"customer-1", "session-2", grant.Token}, {"customer-1", "session-1", "adult-grant"}} {
		if err := svc.AuthorizeManagement(ctx, tc.customer, tc.jti, tc.token); !errors.Is(err, ErrManagementAuthorizationRequired) {
			t.Fatalf("%+v: %v", tc, err)
		}
	}
	foreign := svc.WithManagement(managementProvider{authdomain.CustomerSnapshot{CustomerRef: "other", Status: authdomain.CustomerActive}}, store)
	if _, err := foreign.CreateManagementGrant(ctx, "customer-1", "session-1", time.Now().Add(time.Minute), "12345678", "secret"); !errors.Is(err, ErrManagementAuthorizationRequired) {
		t.Fatalf("foreign credentials: %v", err)
	}
	if err := svc.RevokeManagementGrant(ctx, "customer-1", "session-1"); err != nil {
		t.Fatal(err)
	}
	if err := svc.AuthorizeManagement(ctx, "customer-1", "session-1", grant.Token); !errors.Is(err, ErrManagementAuthorizationRequired) {
		t.Fatalf("revoked proof: %v", err)
	}
}

func TestManagementProofRequiredEvenWhenAdultContentDisabled(t *testing.T) {
	profiles := &profilesMemory{listedProfiles: []authdomain.Profile{{ID: "principal", CustomerRef: "customer-1", Type: authdomain.ProfileAdult, Principal: true}}}
	svc := NewService(profiles).WithManagement(managementProvider{}, &managementStoreMemory{})
	if err := svc.AuthorizeManagement(context.Background(), "customer-1", "session", ""); !errors.Is(err, ErrManagementAuthorizationRequired) {
		t.Fatal(err)
	}
	if _, err := svc.AuthorizeCreate(context.Background(), "customer-1", "session", "", Command{Name: "Kid", Type: authdomain.ProfileKids}); !errors.Is(err, ErrManagementAuthorizationRequired) {
		t.Fatalf("kids profile creation with only bearer: %v", err)
	}
	profiles.listedProfiles = []authdomain.Profile{{ID: "kid", CustomerRef: "customer-1", Type: authdomain.ProfileKids, Principal: true}}
	if _, err := svc.CreateManagementGrant(context.Background(), "customer-1", "session", time.Now().Add(time.Minute), "12345678", "secret"); !errors.Is(err, ErrManagementAuthorizationRequired) {
		t.Fatalf("non-adult principal granted management: %v", err)
	}
}

func TestReauthenticatedRecoveryCanReplaceAndDeleteEntryPIN(t *testing.T) {
	ctx := context.Background()
	repo := &entryPINProfiles{hash: "hash-of-1234"}
	repo.ownedProfile = authdomain.Profile{ID: "profile-1", CustomerRef: "customer-1", HasProfilePIN: true}
	svc := NewService(repo, hasherStub{}).WithEntryStore(&entryStoreStub{proof: "old"})
	if err := svc.RecoverProfilePIN(ctx, "customer-1", "profile-1", "5678"); err != nil || repo.hash != "hash-of-5678" {
		t.Fatalf("recovery=%v hash=%q", err, repo.hash)
	}
	if err := svc.RecoverDeleteProfilePIN(ctx, "customer-1", "profile-1"); err != nil || repo.hash != "" {
		t.Fatalf("deletion=%v hash=%q", err, repo.hash)
	}
}
