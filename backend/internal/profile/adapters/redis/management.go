package redis

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"
)

type ManagementStore struct {
	client Client
	now    func() time.Time
}

func NewManagementStore(client Client, now func() time.Time) ManagementStore {
	if now == nil {
		now = time.Now
	}
	return ManagementStore{client: client, now: now}
}

func managementKey(customerRef, jti string) string {
	sum := sha256.Sum256([]byte(customerRef + "\x00" + jti))
	return "profile-management:" + hex.EncodeToString(sum[:])
}

func (store ManagementStore) Put(ctx context.Context, customerRef, jti, proof string, expiresAt time.Time) error {
	ttl := expiresAt.Sub(store.now())
	if ttl <= 0 {
		return ErrExpired
	}
	return store.client.Set(ctx, managementKey(customerRef, jti), tokenHash(proof), ttl)
}

func (store ManagementStore) Valid(ctx context.Context, customerRef, jti, proof string) (bool, error) {
	if customerRef == "" || jti == "" || proof == "" {
		return false, nil
	}
	value, err := store.client.Get(ctx, managementKey(customerRef, jti))
	if errors.Is(err, ErrMissing) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return value == tokenHash(proof), nil
}

func (store ManagementStore) Revoke(ctx context.Context, customerRef, jti string) error {
	if customerRef == "" || jti == "" {
		return errors.New("missing session")
	}
	return store.client.Del(ctx, managementKey(customerRef, jti))
}
