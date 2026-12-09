package redis

import (
	"context"
	"time"

	redislib "github.com/redis/go-redis/v9"
)

var rateLimitScript = redislib.NewScript(`
local count = redis.call('INCR', KEYS[1])
if count == 1 then redis.call('PEXPIRE', KEYS[1], ARGV[2]) end
if count > tonumber(ARGV[1]) then return 0 end
return 1
`)

type RateLimiter struct{ client redislib.Scripter }

func NewRateLimiter(client redislib.Scripter) RateLimiter { return RateLimiter{client: client} }

func (limiter RateLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	result, err := rateLimitScript.Run(ctx, limiter.client, []string{key}, limit, window.Milliseconds()).Int()
	return result == 1, err
}
