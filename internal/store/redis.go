package store

import (
	"context"
	"fmt"
	"github.com/go-redis/redis/v9"
	"time"
)



// stores the connection to Redis
type RedisStore struct {
	client *redis.Client
}

func NewRedisStore(addr string) *RedisStore {
	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})
	return &RedisStore{client: client}
}
// we need to check if the redis is reachable

func (r *RedisStore) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

func (r *RedisStore) Allow(ctx context.Context, user string, capacity, refillRate float64) (bool, error) {
	luaScript := `
	local key = KEYS[1]
	local capacity = tonumber(ARGV[1])
	local refillRate = tonumber(ARGV[2])
	local now = tonumber(ARGV[3])

	local bucket = redis.call("HMGET", key, "tokens", "lastRefill")
	local tokens = tonumber(bucket[1]) or capacity
	local lastRefill = tonumber(bucket[2]) or now

	-- Refill the bucket
	local elapsed = now - lastRefill
	tokens = math.min(capacity, tokens + (elapsed * refillRate))

	if tokens >= 1 then
		tokens = tokens - 1
		redis.call("HMSET", key, "tokens", tokens, "lastRefill", now)
		return 1 -- allowed
	else
		redis.call("HMSET", key, "tokens", tokens, "lastRefill", now)
		return 0 -- not allowed
	end
	`

	now := float64(time.Now().Unix())
	key := fmt.Sprintf("rl:%s", user)
	result, err := r.client.Eval(ctx, luaScript, []string{key}, capacity, refillRate, now).Result()
	if err != nil {
		return false, err
	}

	allowed, ok := result.(int64)
	if !ok {
		return false, nil
	}

	return allowed == 1, nil
}te