package limiter

import "time"

// Result holds the rate limiting metadata.
type Result struct {
	Allowed    bool
	Limit      int64
	Remaining  int64
	RetryAfter time.Duration
}
