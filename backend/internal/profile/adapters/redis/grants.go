package redis

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"
	profileapplication "tecnocable-go/backend/internal/profile/application"
)

var (
	ErrMissing = errors.New("redis key missing")
	ErrExpired = errors.New("parental grant already expired")
)

// Client is deliberately narrow so GrantStore can be tested without a Redis
// process and can be adapted to any Redis client implementation at the edge.
type Client interface {
	Set(context.Context, string, string, time.Duration) error
	Get(context.Context, string) (string, error)
	SAdd(context.Context, string, ...string) error
	SMembers(context.Context, string) ([]string, error)
	Del(context.Context, ...string) error
	TTL(context.Context, string) (time.Duration, error)
	Expire(context.Context, string, time.Duration) error
}

type GrantStore struct {
	client Client
	now    func() time.Time
}

type goRedisClient struct{ client goredis.Cmdable }

// NewClient adapts go-redis at the composition boundary while GrantStore
// itself remains dependent only on the narrow Client port above.
func NewClient(client goredis.Cmdable) Client { return goRedisClient{client: client} }

func (client goRedisClient) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return client.client.Set(ctx, key, value, ttl).Err()
}
func (client goRedisClient) Get(ctx context.Context, key string) (string, error) {
	value, err := client.client.Get(ctx, key).Result()
	if errors.Is(err, goredis.Nil) {
		return "", ErrMissing
	}
	return value, err
}
func (client goRedisClient) SAdd(ctx context.Context, key string, members ...string) error {
	values := make([]any, len(members))
	for index, member := range members {
		values[index] = member
	}
	return client.client.SAdd(ctx, key, values...).Err()
}
func (client goRedisClient) SMembers(ctx context.Context, key string) ([]string, error) {
	return client.client.SMembers(ctx, key).Result()
}
func (client goRedisClient) Del(ctx context.Context, keys ...string) error {
	return client.client.Del(ctx, keys...).Err()
}
func (client goRedisClient) TTL(ctx context.Context, key string) (time.Duration, error) {
	return client.client.TTL(ctx, key).Result()
}
func (client goRedisClient) Expire(ctx context.Context, key string, ttl time.Duration) error {
	return client.client.Expire(ctx, key, ttl).Err()
}

func NewGrantStore(client Client, now func() time.Time) GrantStore {
	if now == nil {
		now = time.Now
	}
	return GrantStore{client: client, now: now}
}

func (store GrantStore) Put(ctx context.Context, customerRef, token string, expiresAt time.Time) error {
	ttl := expiresAt.Sub(store.now())
	if ttl <= 0 {
		return ErrExpired
	}
	hash := tokenHash(token)
	index := grantIndexKey(customerRef)
	if err := store.client.SAdd(ctx, index, hash); err != nil {
		return fmt.Errorf("index parental grant: %w", err)
	}
	if currentTTL, err := store.client.TTL(ctx, index); err != nil {
		return fmt.Errorf("read parental grant index TTL: %w", err)
	} else if currentTTL < ttl {
		if err := store.client.Expire(ctx, index, ttl); err != nil {
			return fmt.Errorf("expire parental grant index: %w", err)
		}
	}
	if err := store.client.Set(ctx, grantKey(customerRef, hash), "1", ttl); err != nil {
		return fmt.Errorf("store parental grant: %w", err)
	}
	return nil
}

func (store GrantStore) Valid(ctx context.Context, customerRef, token string) (bool, error) {
	_, err := store.client.Get(ctx, grantKey(customerRef, tokenHash(token)))
	if errors.Is(err, ErrMissing) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read parental grant: %w", err)
	}
	return true, nil
}

func (store GrantStore) RevokeCustomer(ctx context.Context, customerRef string) error {
	index := grantIndexKey(customerRef)
	hashes, err := store.client.SMembers(ctx, index)
	if err != nil {
		return fmt.Errorf("list parental grants: %w", err)
	}
	keys := make([]string, 0, len(hashes)+1)
	for _, hash := range hashes {
		keys = append(keys, grantKey(customerRef, hash))
	}
	keys = append(keys, index)
	if err := store.client.Del(ctx, keys...); err != nil {
		return fmt.Errorf("revoke parental grants: %w", err)
	}
	return nil
}

func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
func grantKey(customerRef, hash string) string { return "parental-grant:" + customerRef + ":" + hash }
func grantIndexKey(customerRef string) string  { return "parental-grant-index:" + customerRef }

var _ profileapplication.GrantStore = GrantStore{}
