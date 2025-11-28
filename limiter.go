package limiter

import (
	"context"
	"time"
)

// Store defines the interface for data storage backends (Redis, Memory).
// It handles the raw counting logic and returns allowed status + remaining count.
type Store interface {
	// Allow checks if the request is allowed.
	// Returns:
	// - bool: allowed or not
	// - int64: remaining requests in this window (estimated)
	// - error: any internal error
	Allow(ctx context.Context, key string, limit int64, window time.Duration, weight float64) (bool, int64, error)
}

type Limiter struct {
	store  Store
	rate   int64
	window time.Duration
}

// New creates a new rate limiter instance.
func New(store Store, rate int64, window time.Duration) *Limiter {
	return &Limiter{
		store:  store,
		rate:   rate,
		window: window,
	}
}

// Allow checks if a request is allowed for the given key and returns metadata.
func (l *Limiter) Allow(ctx context.Context, key string) (Result, error) {
	// 1. Calculate boundaries
	now := time.Now()
	currWindowStart := now.Truncate(l.window)

	// 2. Calculate Weight
	elapsed := now.Sub(currWindowStart)
	weight := float64(l.window-elapsed) / float64(l.window)

	if weight < 0 {
		weight = 0
	}

	// 3. Query Store
	allowed, remaining, err := l.store.Allow(ctx, key, l.rate, l.window, weight)

	result := Result{
		Allowed:   allowed,
		Limit:     l.rate,
		Remaining: remaining,
	}

	// 4. Calculate RetryAfter if blocked
	if !allowed {
		// In a sliding window, the simplest retry strategy is waiting until
		// the current window finishes, at which point the weight of the "heavy"
		// previous window will start decaying or the current bucket resets.
		result.RetryAfter = l.window - elapsed
	} else {
		result.RetryAfter = -1
	}

	return result, err
}
