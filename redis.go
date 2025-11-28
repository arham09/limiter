package limiter

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisStore struct {
	client *redis.Client
}

func NewRedisStore(client *redis.Client) *RedisStore {
	return &RedisStore{
		client: client,
	}
}

// Returns {allowed (1/0), remaining}
var luaScript = redis.NewScript(`
	local prev_count = tonumber(redis.call('GET', KEYS[1])) or 0
	local curr_count = tonumber(redis.call('GET', KEYS[2])) or 0
	
	local weight = tonumber(ARGV[1])
	local limit = tonumber(ARGV[2])
	local ttl = tonumber(ARGV[3])

	local weighted_prev = prev_count * weight
	local estimated = weighted_prev + curr_count

	if estimated < limit then
		local new_curr = redis.call('INCR', KEYS[2])
		redis.call('EXPIRE', KEYS[2], ttl)

		-- Calculate remaining
		local current_usage = weighted_prev + new_curr
		local remaining = limit - current_usage
		if remaining < 0 then remaining = 0 end

		-- Return {1 (true), remaining}
		return {1, remaining}
	else
		-- Return {0 (false), 0}
		return {0, 0}
	end
`)

func (r *RedisStore) Allow(ctx context.Context, key string, limit int64, window time.Duration, weight float64) (bool, int64, error) {
	now := time.Now()

	currWindowStart := now.Truncate(window).Unix()
	prevWindowStart := now.Add(-window).Truncate(window).Unix()

	currKey := fmt.Sprintf("ratelimit:%s:%d", key, currWindowStart)
	prevKey := fmt.Sprintf("ratelimit:%s:%d", key, prevWindowStart)

	ttl := int(window.Seconds() * 2)

	// Result will be a slice: [int64(allowed), int64(remaining)] or float equivalents
	res, err := luaScript.Run(ctx, r.client,
		[]string{prevKey, currKey},
		weight, limit, ttl,
	).Slice()

	if err != nil {
		return false, 0, err
	}

	// Parse Lua results safely
	allowedVal, _ := res[0].(int64)
	remainingVal, _ := res[1].(int64)

	// Handle case where Redis returns generic interface which might be float/int
	if res[1] != nil {
		// Sometimes Lua numbers come back as mixed types depending on driver version
		switch v := res[1].(type) {
		case int64:
			remainingVal = v
		case float64:
			remainingVal = int64(math.Floor(v))
		}
	}

	return allowedVal == 1, remainingVal, nil
}
