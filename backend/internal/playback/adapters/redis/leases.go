package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	redisclient "github.com/redis/go-redis/v9"
	"tecnocable-go/backend/internal/playback/application"
)

var acquireScript = redisclient.NewScript(`
redis.call('ZREMRANGEBYSCORE', KEYS[1], '-inf', ARGV[1])
if redis.call('ZCARD', KEYS[1]) >= tonumber(ARGV[2]) then return 0 end
redis.call('ZADD', KEYS[1], ARGV[3], ARGV[4])
redis.call('PEXPIRE', KEYS[1], ARGV[5])
return 1`)

var heartbeatScript = redisclient.NewScript(`
local expiry = redis.call('ZSCORE', KEYS[1], ARGV[1])
if not expiry then return 0 end
if tonumber(expiry) <= tonumber(ARGV[4]) then
  redis.call('ZREM', KEYS[1], ARGV[1])
  return 0
end
redis.call('ZADD', KEYS[1], ARGV[2], ARGV[1])
redis.call('PEXPIRE', KEYS[1], ARGV[3])
return 1`)

type LeaseManager struct {
	client *redisclient.Client
	now    func() time.Time
}

func NewLeaseManager(client *redisclient.Client, now func() time.Time) LeaseManager {
	return LeaseManager{client: client, now: now}
}

func (manager LeaseManager) Acquire(ctx context.Context, customerRef, playbackID string, limit int, ttl time.Duration) error {
	now := manager.now()
	result, err := acquireScript.Run(ctx, manager.client, []string{leaseKey(customerRef)}, now.UnixMilli(), limit, now.Add(ttl).UnixMilli(), playbackID, ttl.Milliseconds()).Int64()
	if err != nil {
		return fmt.Errorf("acquire playback lease: %w", err)
	}
	if result != 1 {
		return application.ErrConcurrentStreamLimit
	}
	return nil
}

func (manager LeaseManager) Heartbeat(ctx context.Context, customerRef, playbackID string, ttl time.Duration) error {
	now := manager.now()
	result, err := heartbeatScript.Run(ctx, manager.client, []string{leaseKey(customerRef)}, playbackID, now.Add(ttl).UnixMilli(), ttl.Milliseconds(), now.UnixMilli()).Int64()
	if err != nil {
		return fmt.Errorf("heartbeat playback lease: %w", err)
	}
	if result != 1 {
		return application.ErrPlaybackNotFound
	}
	return nil
}

func (manager LeaseManager) Release(ctx context.Context, customerRef, playbackID string) error {
	removed, err := manager.client.ZRem(ctx, leaseKey(customerRef), playbackID).Result()
	if err != nil {
		return fmt.Errorf("release playback lease: %w", err)
	}
	if removed == 0 {
		return application.ErrPlaybackNotFound
	}
	return nil
}

func leaseKey(customerRef string) string { return "playback:leases:" + customerRef }

func playbackProfileKey(customerRef, playbackID string) string {
	return "playback:profile:" + customerRef + ":" + playbackID
}

func playbackPolicyKey(customerRef, playbackID string) string {
	return "playback:policy:" + customerRef + ":" + playbackID
}

func (manager LeaseManager) BindPolicy(ctx context.Context, customerRef, playbackID, profileID string, adult bool, ttl time.Duration) error {
	value := "ordinary:" + profileID
	if adult {
		value = "adult:" + profileID
	}
	return manager.client.Set(ctx, playbackPolicyKey(customerRef, playbackID), value, ttl).Err()
}

func (manager LeaseManager) PolicyFor(ctx context.Context, customerRef, playbackID string) (string, bool, error) {
	value, err := manager.client.Get(ctx, playbackPolicyKey(customerRef, playbackID)).Result()
	if errors.Is(err, redisclient.Nil) {
		return "", false, application.ErrPlaybackNotFound
	}
	if err != nil {
		return "", false, err
	}
	if len(value) > len("adult:") && value[:len("adult:")] == "adult:" {
		return value[len("adult:"):], true, nil
	}
	if len(value) > len("ordinary:") && value[:len("ordinary:")] == "ordinary:" {
		return value[len("ordinary:"):], false, nil
	}
	return "", false, application.ErrPlaybackNotFound
}

func (manager LeaseManager) RefreshPolicy(ctx context.Context, customerRef, playbackID string, ttl time.Duration) error {
	ok, err := manager.client.Expire(ctx, playbackPolicyKey(customerRef, playbackID), ttl).Result()
	if err != nil {
		return err
	}
	if !ok {
		return application.ErrPlaybackNotFound
	}
	return nil
}

func (manager LeaseManager) UnbindPolicy(ctx context.Context, customerRef, playbackID string) error {
	return manager.client.Del(ctx, playbackPolicyKey(customerRef, playbackID)).Err()
}

func (manager LeaseManager) BindProfile(ctx context.Context, customerRef, playbackID, profileID string, ttl time.Duration) error {
	return manager.client.Set(ctx, playbackProfileKey(customerRef, playbackID), profileID, ttl).Err()
}

func (manager LeaseManager) ProfileFor(ctx context.Context, customerRef, playbackID string) (string, error) {
	profileID, err := manager.client.Get(ctx, playbackProfileKey(customerRef, playbackID)).Result()
	if errors.Is(err, redisclient.Nil) {
		return "", application.ErrPlaybackNotFound
	}
	return profileID, err
}

func (manager LeaseManager) RefreshProfile(ctx context.Context, customerRef, playbackID string, ttl time.Duration) error {
	return manager.client.Expire(ctx, playbackProfileKey(customerRef, playbackID), ttl).Err()
}

func (manager LeaseManager) UnbindProfile(ctx context.Context, customerRef, playbackID string) error {
	return manager.client.Del(ctx, playbackProfileKey(customerRef, playbackID)).Err()
}

func (manager LeaseManager) Active(ctx context.Context, customerRef, playbackID string) (bool, error) {
	expiry, err := manager.client.ZScore(ctx, leaseKey(customerRef), playbackID).Result()
	if errors.Is(err, redisclient.Nil) {
		return false, nil
	}
	return err == nil && expiry > float64(manager.now().UnixMilli()), err
}

func (m LeaseManager) BindMediaAuthorization(ctx context.Context, customer, pb string, a application.MediaAuthorization, ttl time.Duration) error {
	data, err := json.Marshal(a)
	if err != nil {
		return err
	}
	return m.client.Set(ctx, "playback:media-auth:"+customer+":"+pb, data, ttl).Err()
}
func (m LeaseManager) MediaAuthorization(ctx context.Context, customer, pb string) (application.MediaAuthorization, error) {
	var a application.MediaAuthorization
	data, err := m.client.Get(ctx, "playback:media-auth:"+customer+":"+pb).Bytes()
	if errors.Is(err, redisclient.Nil) {
		return a, application.ErrPlaybackNotFound
	}
	if err != nil {
		return a, err
	}
	err = json.Unmarshal(data, &a)
	return a, err
}
