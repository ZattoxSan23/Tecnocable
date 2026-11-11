package redis

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestEntryProofIsHashedScopedExpiresAndRevokes(t *testing.T) {
	now := time.Date(2026, 9, 23, 12, 0, 0, 0, time.UTC)
	client := newMemoryClient(func() time.Time { return now })
	store := NewEntryStore(client, func() time.Time { return now })
	ctx := context.Background()
	if err := store.Put(ctx, "customer", "profile", "jti", "secret-proof", now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	for key, value := range client.values {
		if strings.Contains(key, "secret-proof") || strings.Contains(value.value, "secret-proof") {
			t.Fatal("raw proof stored")
		}
	}
	for _, tc := range []struct {
		customer, profile, jti, proof string
		want                          bool
	}{
		{"customer", "profile", "jti", "secret-proof", true},
		{"other", "profile", "jti", "secret-proof", false},
		{"customer", "other", "jti", "secret-proof", false},
		{"customer", "profile", "other", "secret-proof", false},
		{"customer", "profile", "jti", "adult-grant", false},
	} {
		got, err := store.Valid(ctx, tc.customer, tc.profile, tc.jti, tc.proof)
		if err != nil || got != tc.want {
			t.Fatalf("Valid(%+v)=%v,%v", tc, got, err)
		}
	}
	client.err = errors.New("redis unavailable")
	if valid, err := store.Valid(ctx, "customer", "profile", "jti", "secret-proof"); valid || err == nil {
		t.Fatalf("redis failure: %v,%v", valid, err)
	}
	client.err = nil
	if err := store.Revoke(ctx, "customer", "profile", "jti"); err != nil {
		t.Fatal(err)
	}
	if valid, _ := store.Valid(ctx, "customer", "profile", "jti", "secret-proof"); valid {
		t.Fatal("proof survived revocation")
	}
	if err := store.Put(ctx, "customer", "profile", "jti", "secret-proof", now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := store.Put(ctx, "customer", "profile", "second-session", "second-proof", now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := store.RevokeProfile(ctx, "customer", "profile"); err != nil {
		t.Fatal(err)
	}
	if valid, _ := store.Valid(ctx, "customer", "profile", "jti", "secret-proof"); valid {
		t.Fatal("profile revocation left first session active")
	}
	if valid, _ := store.Valid(ctx, "customer", "profile", "second-session", "second-proof"); valid {
		t.Fatal("profile revocation left second session active")
	}
	if err := store.Put(ctx, "customer", "profile", "jti", "secret-proof", now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Minute)
	if valid, _ := store.Valid(ctx, "customer", "profile", "jti", "secret-proof"); valid {
		t.Fatal("proof survived expiry")
	}
}
