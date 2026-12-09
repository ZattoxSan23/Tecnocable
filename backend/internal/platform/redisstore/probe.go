package redisstore

import (
	"context"

	"github.com/redis/go-redis/v9"
)

type Probe struct {
	client *redis.Client
}

func NewProbe(client *redis.Client) Probe {
	return Probe{client: client}
}

func (probe Probe) Ping(ctx context.Context) error {
	return probe.client.Ping(ctx).Err()
}
