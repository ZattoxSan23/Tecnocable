package redis

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestManagementStoreScopesHashesAndExpiresProof(t *testing.T) {
	now := time.Date(2026, 9, 23, 12, 0, 0, 0, time.UTC)
	client := newMemoryClient(func() time.Time { return now })
	store := NewManagementStore(client, func() time.Time { return now })
	ctx := context.Background()
	if err := store.Put(ctx, "customer", "jti", "management-secret", now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	for key, value := range client.values {
		if strings.Contains(key, "management-secret") || strings.Contains(value.value, "management-secret") {
			t.Fatal("raw proof stored")
		}
	}
	for _, tc := range []struct {
		customer, jti, proof string
		valid                bool
	}{
		{"customer", "jti", "management-secret", true},
		{"other", "jti", "management-secret", false},
		{"customer", "other", "management-secret", false},
		{"customer", "jti", "adult-grant", false},
	} {
		valid, err := store.Valid(ctx, tc.customer, tc.jti, tc.proof)
		if err != nil || valid != tc.valid {
			t.Fatalf("%+v: %v %v", tc, valid, err)
		}
	}
	if err := store.Revoke(ctx, "customer", "other"); err != nil {
		t.Fatal(err)
	}
	if valid, _ := store.Valid(ctx, "customer", "jti", "management-secret"); !valid {
		t.Fatal("other session revoke affected proof")
	}
	if err := store.Revoke(ctx, "customer", "jti"); err != nil {
		t.Fatal(err)
	}
	if valid, _ := store.Valid(ctx, "customer", "jti", "management-secret"); valid {
		t.Fatal("revoked proof accepted")
	}
	if err := store.Put(ctx, "customer", "jti", "management-secret", now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Minute)
	if valid, _ := store.Valid(ctx, "customer", "jti", "management-secret"); valid {
		t.Fatal("expired proof accepted")
	}
}
