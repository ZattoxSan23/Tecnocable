package redis

import (
	"context"
	"errors"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	redisclient "github.com/redis/go-redis/v9"
	"tecnocable-go/backend/internal/playback/application"
)

func TestExpiredLeaseCannotBeRevivedByHeartbeat(t *testing.T) {
	address := os.Getenv("TEST_REDIS_ADDR")
	if address == "" {
		t.Skip("TEST_REDIS_ADDR required")
	}
	client := redisclient.NewClient(&redisclient.Options{Addr: address})
	defer client.Close()
	ctx := context.Background()
	customer := "test:lease:" + uuid.NewString()
	defer client.Del(ctx, leaseKey(customer))
	now := time.Now()
	manager := NewLeaseManager(client, func() time.Time { return now })
	if err := manager.Acquire(ctx, customer, "expired", 2, time.Second); err != nil {
		t.Fatal(err)
	}
	if err := manager.Acquire(ctx, customer, "live", 2, 5*time.Minute); err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Second)
	if err := manager.Heartbeat(ctx, customer, "expired", 5*time.Minute); !errors.Is(err, application.ErrPlaybackNotFound) {
		t.Fatalf("expired heartbeat error = %v, want playback not found", err)
	}
	if err := manager.Heartbeat(ctx, customer, "live", 5*time.Minute); err != nil {
		t.Fatalf("live heartbeat error = %v", err)
	}
}

func TestConcurrentAcquireHonorsScreenLimit(t *testing.T) {
	address := os.Getenv("TEST_REDIS_ADDR")
	if address == "" {
		t.Skip("TEST_REDIS_ADDR required")
	}
	client := redisclient.NewClient(&redisclient.Options{Addr: address})
	defer client.Close()
	ctx := context.Background()
	customer := "test:lease:" + uuid.NewString()
	defer client.Del(ctx, leaseKey(customer))
	manager := NewLeaseManager(client, time.Now)
	const attempts = 64
	var accepted atomic.Int32
	errorsFound := make(chan error, attempts)
	start := make(chan struct{})
	var workers sync.WaitGroup
	for index := 0; index < attempts; index++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			err := manager.Acquire(ctx, customer, uuid.NewString(), 2, time.Minute)
			if err == nil {
				accepted.Add(1)
			} else if !errors.Is(err, application.ErrConcurrentStreamLimit) {
				errorsFound <- err
			}
		}()
	}
	close(start)
	workers.Wait()
	close(errorsFound)
	for err := range errorsFound {
		t.Fatalf("unexpected acquire error: %v", err)
	}
	if got := accepted.Load(); got != 2 {
		t.Fatalf("accepted %d of %d concurrent streams, want 2", got, attempts)
	}
}
