package redis

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
)

func TestBusPublishesToAnotherInstanceOnly(t *testing.T) {
	address := os.Getenv("TEST_REDIS_ADDR")
	if address == "" {
		t.Skip("TEST_REDIS_ADDR required")
	}
	client := goredis.NewClient(&goredis.Options{Addr: address})
	defer client.Close()
	channel := "test:catalog:" + uuid.NewString()
	first := NewBus(client, channel)
	second := NewBus(client, channel)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	firstReady := make(chan struct{})
	secondReady := make(chan struct{})
	firstEvents := make(chan struct{}, 1)
	secondEvents := make(chan struct{}, 1)
	go first.Run(ctx, func() { firstEvents <- struct{}{} }, firstReady)
	go second.Run(ctx, func() { secondEvents <- struct{}{} }, secondReady)
	select {
	case <-firstReady:
	case <-ctx.Done():
		t.Fatal("first did not subscribe")
	}
	select {
	case <-secondReady:
	case <-ctx.Done():
		t.Fatal("second did not subscribe")
	}
	if err := first.Publish(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case <-secondEvents:
	case <-ctx.Done():
		t.Fatal("peer did not receive invalidation")
	}
	select {
	case <-firstEvents:
		t.Fatal("publisher received duplicate invalidation")
	case <-time.After(150 * time.Millisecond):
	}
}
