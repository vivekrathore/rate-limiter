package ratelimiter

import "time"

// Config represents the configuration for a rate limiter.
type Config struct {
	// Rate is the number of tokens added per second.
	// Higher values allow more requests per second.
	Rate float64
	
	// Capacity is the maximum number of tokens that can be stored.
	// This determines the burst capacity.
	Capacity float64
	
	// InitialTokens is the number of tokens available at creation.
	// Set to Capacity for burst allowance, or 0 for strict limiting.
	InitialTokens float64

	// TTL is the time-to-live for inactive rate limiters.
	// Rate limiters that haven't been accessed for this duration
	// will be automatically cleaned up to prevent memory leaks.
	TTL time.Duration
}

// DefaultConfig returns a default configuration suitable for most use cases.
// Default values:
//   - Rate: 100 tokens/second
//   - Capacity: 20000 tokens
//   - InitialTokens: 200 tokens (allows initial burst)
//   - TTL: 5 minutes
func DefaultConfig() Config {
	return Config{
		Rate:          100,
		Capacity:      20000,
		InitialTokens: 200, // Start with full capacity for burst
		TTL:           5 * time.Minute,
	}
}