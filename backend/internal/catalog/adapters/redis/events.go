package redis

import (
	"context"
	"time"

	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
)

// Bus propagates transient catalog invalidations between API instances.
// PostgreSQL remains the source of truth; SSE clients refresh on connect.
type Bus struct {
	client  *goredis.Client
	channel string
	id      string
}

func NewBus(client *goredis.Client, channel string) Bus {
	return Bus{client: client, channel: channel, id: uuid.NewString()}
}

func (bus Bus) Publish(ctx context.Context) error {
	return bus.client.Publish(ctx, bus.channel, bus.id).Err()
}

// Run reconnects after Redis interruptions. ready closes after the first
// successful subscription and is useful for deterministic integration tests.
func (bus Bus) Run(ctx context.Context, onRemote func(), ready chan<- struct{}) {
	connected := false
	for ctx.Err() == nil {
		subscription := bus.client.Subscribe(ctx, bus.channel)
		if _, err := subscription.Receive(ctx); err != nil {
			_ = subscription.Close()
			if !pause(ctx) {
				return
			}
			continue
		}
		if !connected {
			close(ready)
			connected = true
		}
		messages := subscription.Channel()
		for running := true; running; {
			select {
			case <-ctx.Done():
				_ = subscription.Close()
				return
			case message, ok := <-messages:
				if !ok {
					running = false
					continue
				}
				if message.Payload != bus.id {
					onRemote()
				}
			}
		}
		_ = subscription.Close()
		if !pause(ctx) {
			return
		}
	}
}

func pause(ctx context.Context) bool {
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
