package ratelimiter

import "time"

// Limiter provides rate limiting functionality using a token bucket algorithm.
// It uses a sharded architecture to reduce lock contention and supports
// automatic cleanup of inactive rate limiters.
type Limiter struct {
	manager *Manager
}

// Result contains the result of a rate limit check.
type Result struct {
	// Allowed indicates whether the request was allowed.
	Allowed bool
	
	// Remaining is the number of tokens remaining after this request.
	Remaining float64
	
	// RetryAfter is the duration to wait before retrying if the request was denied.
	// This is zero if the request was allowed.
	RetryAfter time.Duration
	
	// ResetAt is the time when tokens will be fully refilled to capacity.
	ResetAt time.Time
}

// New creates a new Limiter with the given configuration.
// The limiter uses 10 shards by default to distribute load and reduce contention.
//
// Example:
//
//	config := DefaultConfig()
//	limiter := New(config)
//	defer limiter.Stop()
func New(config Config) *Limiter {
	manager := newManager(10, config)

	return &Limiter{
		manager: manager,
	}
}

// Allow checks if a request is allowed for the given key.
// It returns a Result containing whether the request was allowed,
// remaining tokens, retry time, and reset time.
//
// The key is used to identify the rate limit bucket. Different keys
// have independent rate limits.
//
// Example:
//
//	result := limiter.Allow("user123")
//	if !result.Allowed {
//	    fmt.Printf("Rate limited. Retry after %v\n", result.RetryAfter)
//	}
func (l *Limiter) Allow(userID string) Result {
	//get shard
	manager := l.manager
	shard := manager.getShard(userID)

	//get rate limeiter
	rl := shard.getRateLimiter(userID)

	//check if allowed
	result := rl.allow()

	return result
}

// Stop stops the cleanup goroutine and releases resources.
// It should be called when the limiter is no longer needed.
// After calling Stop, the limiter should not be used.
func (l *Limiter) Stop() {
	l.manager.Stop()
	return
}