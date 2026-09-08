package redis

import (
	"context"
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
if not redis.call('ZSCORE', KEYS[1], ARGV[1]) then return 0 end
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
	result, err := heartbeatScript.Run(ctx, manager.client, []string{leaseKey(customerRef)}, playbackID, manager.now().Add(ttl).UnixMilli(), ttl.Milliseconds()).Int64()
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
