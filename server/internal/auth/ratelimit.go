package auth

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// RateLimiter is a fixed-window counter backed by Redis, so limits hold
// across all API replicas (OWASP A07).
type RateLimiter struct {
	rdb    *redis.Client
	max    int64
	window time.Duration
}

func NewRateLimiter(rdb *redis.Client, max int64, window time.Duration) *RateLimiter {
	return &RateLimiter{rdb: rdb, max: max, window: window}
}

func (r *RateLimiter) Allow(ctx context.Context, key string) bool {
	full := "ratelimit:" + key
	count, err := r.rdb.Incr(ctx, full).Result()
	if err != nil {
		// Fail-open for availability; Redis outages page on-call via monitoring.
		return true
	}
	if count == 1 {
		r.rdb.Expire(ctx, full, r.window)
	}
	return count <= r.max
}
