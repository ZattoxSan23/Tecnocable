package redis

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type memoryClient struct {
	now    func() time.Time
	values map[string]memoryValue
	sets   map[string]map[string]struct{}
	err    error
	calls  []string
}

type memoryValue struct {
	value     string
	expiresAt time.Time
}

func newMemoryClient(now func() time.Time) *memoryClient {
	return &memoryClient{now: now, values: map[string]memoryValue{}, sets: map[string]map[string]struct{}{}}
}

func (client *memoryClient) Set(_ context.Context, key, value string, ttl time.Duration) error {
	if client.err != nil {
		return client.err
	}
	client.calls = append(client.calls, "set:"+key+":"+value)
	client.values[key] = memoryValue{value: value, expiresAt: client.now().Add(ttl)}
	return nil
}
func (client *memoryClient) Get(_ context.Context, key string) (string, error) {
	if client.err != nil {
		return "", client.err
	}
	value, ok := client.values[key]
	if !ok || !client.now().Before(value.expiresAt) {
		return "", ErrMissing
	}
	return value.value, nil
}
func (client *memoryClient) SAdd(_ context.Context, key string, members ...string) error {
	if client.err != nil {
		return client.err
	}
	client.calls = append(client.calls, "sadd:"+key+":"+strings.Join(members, ","))
	if client.sets[key] == nil {
		client.sets[key] = map[string]struct{}{}
	}
	for _, member := range members {
		client.sets[key][member] = struct{}{}
	}
	return nil
}
func (client *memoryClient) SMembers(_ context.Context, key string) ([]string, error) {
	if client.err != nil {
		return nil, client.err
	}
	members := make([]string, 0, len(client.sets[key]))
	for member := range client.sets[key] {
		members = append(members, member)
	}
	return members, nil
}
func (client *memoryClient) Del(_ context.Context, keys ...string) error {
	if client.err != nil {
		return client.err
	}
	client.calls = append(client.calls, "del:"+strings.Join(keys, ","))
	for _, key := range keys {
		delete(client.values, key)
		delete(client.sets, key)
	}
	return nil
}
func (client *memoryClient) TTL(_ context.Context, key string) (time.Duration, error) {
	if client.err != nil {
		return 0, client.err
	}
	if value, ok := client.values[key]; ok {
		return time.Until(value.expiresAt), nil
	}
	if _, ok := client.sets[key]; ok {
		return -1, nil
	}
	return -2, nil
}
func (client *memoryClient) Expire(_ context.Context, key string, ttl time.Duration) error {
	if client.err != nil {
		return client.err
	}
	client.calls = append(client.calls, "expire:"+key)
	return nil
}

func TestGrantStoreHashesOpaqueTokensAndScopesByCustomer(t *testing.T) {
	now := time.Date(2026, 9, 16, 12, 0, 0, 0, time.UTC)
	client := newMemoryClient(func() time.Time { return now })
	store := NewGrantStore(client, func() time.Time { return now })
	const token = "untrusted-opaque-token"
	if err := store.Put(context.Background(), "customer-a", token, now.Add(15*time.Minute)); err != nil {
		t.Fatal(err)
	}
	setAt := -1
	for index, call := range client.calls {
		if strings.HasPrefix(call, "set:") {
			setAt = index
			break
		}
	}
	if setAt < 1 || !strings.HasPrefix(client.calls[0], "sadd:") {
		t.Fatalf("operation order = %v", client.calls)
	}
	for key, value := range client.values {
		if strings.HasPrefix(key, "parental-grant:") && !value.expiresAt.Equal(now.Add(15*time.Minute)) {
			t.Fatalf("grant TTL expires at %s, want %s", value.expiresAt, now.Add(15*time.Minute))
		}
	}
	for _, call := range client.calls {
		if strings.Contains(call, token) {
			t.Fatalf("raw token leaked into Redis operation: %q", call)
		}
	}
	valid, err := store.Valid(context.Background(), "customer-a", token)
	if err != nil || !valid {
		t.Fatalf("Valid() = %v, %v", valid, err)
	}
	valid, err = store.Valid(context.Background(), "customer-b", token)
	if err != nil || valid {
		t.Fatalf("cross-customer Valid() = %v, %v", valid, err)
	}
}

func TestChangingAdultPINRevokesOnlyThatProfilesGrants(t *testing.T) {
	now := time.Date(2026, 9, 23, 12, 0, 0, 0, time.UTC)
	store := NewGrantStore(newMemoryClient(func() time.Time { return now }), func() time.Time { return now })
	ctx := context.Background()
	for _, profile := range []string{"adult-a", "adult-b"} {
		if err := store.PutForProfile(ctx, "customer", profile, profile+"-token", now.Add(15*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.RevokeProfile(ctx, "customer", "adult-a"); err != nil {
		t.Fatal(err)
	}
	if valid, _ := store.ValidForProfile(ctx, "customer", "adult-a", "adult-a-token"); valid {
		t.Fatal("old A grant survived")
	}
	if valid, _ := store.ValidForProfile(ctx, "customer", "adult-b", "adult-b-token"); !valid {
		t.Fatal("B grant was revoked")
	}
}

func TestGrantStoreBindsGrantToProfile(t *testing.T) {
	now := time.Date(2026, 9, 16, 12, 0, 0, 0, time.UTC)
	store := NewGrantStore(newMemoryClient(func() time.Time { return now }), func() time.Time { return now })
	if err := store.PutForProfile(context.Background(), "customer-a", "profile-a", "opaque-token", now.Add(15*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if valid, err := store.ValidForProfile(context.Background(), "customer-a", "profile-a", "opaque-token"); err != nil || !valid {
		t.Fatalf("owner valid=%v err=%v", valid, err)
	}
	if valid, err := store.ValidForProfile(context.Background(), "customer-a", "profile-b", "opaque-token"); err != nil || valid {
		t.Fatalf("other profile valid=%v err=%v", valid, err)
	}
}

func TestGrantStoreRejectsExpiredAndFailsClosed(t *testing.T) {
	now := time.Date(2026, 9, 16, 12, 0, 0, 0, time.UTC)
	client := newMemoryClient(func() time.Time { return now })
	store := NewGrantStore(client, func() time.Time { return now })
	if err := store.Put(context.Background(), "c", "token", now); !errors.Is(err, ErrExpired) {
		t.Fatalf("Put expiry error = %v", err)
	}
	if err := store.Put(context.Background(), "c", "token", now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Minute)
	valid, err := store.Valid(context.Background(), "c", "token")
	if err != nil || valid {
		t.Fatalf("expired Valid() = %v, %v", valid, err)
	}
	client.err = errors.New("redis down")
	valid, err = store.Valid(context.Background(), "c", "token")
	if err == nil || valid {
		t.Fatalf("failed backend Valid() = %v, %v", valid, err)
	}
}

func TestGrantStoreRevokeRemovesAccountKeys(t *testing.T) {
	now := time.Date(2026, 9, 16, 12, 0, 0, 0, time.UTC)
	client := newMemoryClient(func() time.Time { return now })
	store := NewGrantStore(client, func() time.Time { return now })
	if err := store.Put(context.Background(), "c", "one", now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := store.Put(context.Background(), "c", "two", now.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := store.RevokeCustomer(context.Background(), "c"); err != nil {
		t.Fatal(err)
	}
	for _, token := range []string{"one", "two"} {
		valid, err := store.Valid(context.Background(), "c", token)
		if err != nil || valid {
			t.Fatalf("revoked Valid(%q) = %v, %v", token, valid, err)
		}
	}
}

func TestGrantStoreRevokeCustomerRemovesProfileBoundGrants(t *testing.T) {
	now := time.Date(2026, 9, 16, 12, 0, 0, 0, time.UTC)
	client := newMemoryClient(func() time.Time { return now })
	store := NewGrantStore(client, func() time.Time { return now })
	if err := store.PutForProfile(context.Background(), "customer-a", "profile-a", "token-a", now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := store.PutForProfile(context.Background(), "customer-a", "profile-b", "token-b", now.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := store.RevokeCustomer(context.Background(), "customer-a"); err != nil {
		t.Fatal(err)
	}
	for profileID, token := range map[string]string{"profile-a": "token-a", "profile-b": "token-b"} {
		valid, err := store.ValidForProfile(context.Background(), "customer-a", profileID, token)
		if err != nil || valid {
			t.Fatalf("revoked ValidForProfile(%q) = %v, %v", profileID, valid, err)
		}
	}
}
