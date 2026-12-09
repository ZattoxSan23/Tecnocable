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

// EntryStore keeps one active proof per customer/profile/refresh-token session.
// Redis stores only a digest; replacing or deleting the key revokes that session.
type EntryStore struct {
	client Client
	now    func() time.Time
	ttl    time.Duration
}

func NewEntryStore(client Client, now func() time.Time, ttl ...time.Duration) EntryStore {
	if now == nil {
		now = time.Now
	}
	entryTTL := 30 * 24 * time.Hour
	if len(ttl) > 0 && ttl[0] > 0 {
		entryTTL = ttl[0]
	}
	return EntryStore{client: client, now: now, ttl: entryTTL}
}

func entryKey(customerRef, profileID, sessionID string) string {
	sum := sha256.Sum256([]byte(customerRef + "\x00" + profileID + "\x00" + sessionID))
	return "profile-entry:" + hex.EncodeToString(sum[:])
}

func entryIndexKey(customerRef, profileID string) string {
	sum := sha256.Sum256([]byte(customerRef + "\x00" + profileID))
	return "profile-entry-index:" + hex.EncodeToString(sum[:])
}

func (store EntryStore) Put(ctx context.Context, customerRef, profileID, sessionID, proof string, expiresAt time.Time) error {
	ttl := time.Until(expiresAt)
	if store.now != nil {
		ttl = expiresAt.Sub(store.now())
	}
	if ttl <= 0 {
		return ErrExpired
	}
	index := entryIndexKey(customerRef, profileID)
	if err := store.client.SAdd(ctx, index, entryKey(customerRef, profileID, sessionID)); err != nil {
		return err
	}
	currentTTL, err := store.client.TTL(ctx, index)
	if err != nil {
		return err
	}
	if currentTTL < ttl {
		if err := store.client.Expire(ctx, index, ttl); err != nil {
			return err
		}
	}
	return store.client.Set(ctx, entryKey(customerRef, profileID, sessionID), tokenHash(proof), ttl)
}

func (store EntryStore) Valid(ctx context.Context, customerRef, profileID, sessionID, proof string) (bool, error) {
	if proof == "" || sessionID == "" {
		return false, nil
	}
	key := entryKey(customerRef, profileID, sessionID)
	value, err := store.client.Get(ctx, key)
	if errors.Is(err, ErrMissing) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if value != tokenHash(proof) {
		return false, nil
	}
	if store.ttl > 0 {
		if err := store.client.Expire(ctx, key, store.ttl); err != nil {
			return false, err
		}
		index := entryIndexKey(customerRef, profileID)
		currentTTL, err := store.client.TTL(ctx, index)
		if err != nil {
			return false, err
		}
		if currentTTL < store.ttl {
			if err := store.client.Expire(ctx, index, store.ttl); err != nil {
				return false, err
			}
		}
	}
	return true, nil
}

func (store EntryStore) Revoke(ctx context.Context, customerRef, profileID, sessionID string) error {
	if sessionID == "" {
		return errors.New("missing session ID")
	}
	return store.client.Del(ctx, entryKey(customerRef, profileID, sessionID))
}

func (store EntryStore) RevokeProfile(ctx context.Context, customerRef, profileID string) error {
	index := entryIndexKey(customerRef, profileID)
	keys, err := store.client.SMembers(ctx, index)
	if err != nil {
		return err
	}
	return store.client.Del(ctx, append(keys, index)...)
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

func (store GrantStore) PutForProfile(ctx context.Context, customerRef, profileID, token string, expiresAt time.Time) error {
	ttl := expiresAt.Sub(store.now())
	if ttl <= 0 {
		return ErrExpired
	}
	key := profileGrantKey(customerRef, profileID, tokenHash(token))
	index := profileGrantIndexKey(customerRef)
	perProfile := profileGrantProfileIndexKey(customerRef, profileID)
	if err := store.client.SAdd(ctx, perProfile, key); err != nil {
		return fmt.Errorf("index adult profile grant: %w", err)
	}
	if currentTTL, err := store.client.TTL(ctx, perProfile); err != nil {
		return err
	} else if currentTTL < ttl {
		if err := store.client.Expire(ctx, perProfile, ttl); err != nil {
			return err
		}
	}
	if err := store.client.SAdd(ctx, index, key); err != nil {
		return fmt.Errorf("index profile parental grant: %w", err)
	}
	if currentTTL, err := store.client.TTL(ctx, index); err != nil {
		return fmt.Errorf("read profile parental grant index TTL: %w", err)
	} else if currentTTL < ttl {
		if err := store.client.Expire(ctx, index, ttl); err != nil {
			return fmt.Errorf("expire profile parental grant index: %w", err)
		}
	}
	if err := store.client.Set(ctx, key, "1", ttl); err != nil {
		return fmt.Errorf("store profile parental grant: %w", err)
	}
	return nil
}

func (store GrantStore) ValidForProfile(ctx context.Context, customerRef, profileID, token string) (bool, error) {
	_, err := store.client.Get(ctx, profileGrantKey(customerRef, profileID, tokenHash(token)))
	if errors.Is(err, ErrMissing) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read profile parental grant: %w", err)
	}
	return true, nil
}

func (store GrantStore) RevokeProfileToken(ctx context.Context, customerRef, profileID, token string) error {
	if token == "" {
		return nil
	}
	return store.client.Del(ctx, profileGrantKey(customerRef, profileID, tokenHash(token)))
}

func (store GrantStore) RevokeProfile(ctx context.Context, customerRef, profileID string) error {
	index := profileGrantProfileIndexKey(customerRef, profileID)
	keys, err := store.client.SMembers(ctx, index)
	if err != nil {
		return err
	}
	return store.client.Del(ctx, append(keys, index)...)
}

func (store GrantStore) RevokeCustomer(ctx context.Context, customerRef string) error {
	keys, err := store.accountGrantKeys(ctx, customerRef)
	if err != nil {
		return err
	}
	profileIndex := profileGrantIndexKey(customerRef)
	profileKeys, err := store.client.SMembers(ctx, profileIndex)
	if err != nil {
		return fmt.Errorf("list profile parental grants: %w", err)
	}
	keys = append(keys, profileKeys...)
	keys = append(keys, profileIndex)
	if err := store.client.Del(ctx, keys...); err != nil {
		return fmt.Errorf("revoke parental grants: %w", err)
	}
	return nil
}

func (store GrantStore) accountGrantKeys(ctx context.Context, customerRef string) ([]string, error) {
	index := grantIndexKey(customerRef)
	hashes, err := store.client.SMembers(ctx, index)
	if err != nil {
		return nil, fmt.Errorf("list parental grants: %w", err)
	}
	keys := make([]string, 0, len(hashes)+1)
	for _, hash := range hashes {
		keys = append(keys, grantKey(customerRef, hash))
	}
	return append(keys, index), nil
}

func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
func grantKey(customerRef, hash string) string { return "parental-grant:" + customerRef + ":" + hash }
func grantIndexKey(customerRef string) string  { return "parental-grant-index:" + customerRef }
func profileGrantIndexKey(customerRef string) string {
	return "adult-grant-index:" + customerRef
}
func profileGrantProfileIndexKey(customerRef, profileID string) string {
	return "adult-grant-profile-index:" + customerRef + ":" + profileID
}
func profileGrantKey(customerRef, profileID, hash string) string {
	return "adult-grant:" + customerRef + ":" + profileID + ":" + hash
}

var _ profileapplication.GrantStore = GrantStore{}
