package ratelimiter

import (
	"fmt"
	"net/http"
	"strings"
)

// KeyFunc is a function that extracts a rate limit key from an HTTP request.
// The key is used to identify which rate limit bucket to use for the request.
type KeyFunc func(*http.Request) string

// ExtractIP extracts the client IP address from the request.
// It first checks the X-Forwarded-For header (for proxied requests),
// then falls back to RemoteAddr.
func ExtractIP(r *http.Request) string {
    // Check if header exists
    if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
        // X-Forwarded-For can have multiple IPs: "client, proxy1, proxy2"
        // Take the first one (client IP)
        ips := strings.Split(forwarded, ",")
        return strings.TrimSpace(ips[0])
    }
    
    // Fallback to RemoteAddr
    // RemoteAddr format: "IP:port" or "IP"
    addr := r.RemoteAddr
    // Remove port if present
    if idx := strings.LastIndex(addr, ":"); idx != -1 {
        return addr[:idx]
    }
    return addr
}

// ExtractUser extracts the user ID from the X-User-ID header.
// Returns an empty string if the header is not present.
func ExtractUser(r *http.Request) string {
	userId := r.Header.Get("X-User-ID")
	return userId
}

// KeyByIP returns a KeyFunc that extracts the rate limit key from the client IP address.
// This is useful for IP-based rate limiting.
//
// Example:
//
//	middleware := Middleware(limiter, KeyByIP())
func KeyByIP() KeyFunc {
	return func(r *http.Request) string {
		return ExtractIP(r)
	}
}

// KeyByUser returns a KeyFunc that extracts the rate limit key from the X-User-ID header.
// This is useful for user-based rate limiting.
//
// Example:
//
//	middleware := Middleware(limiter, KeyByUser())
func KeyByUser() KeyFunc {
	return func(r *http.Request) string {
		return ExtractUser(r)
	}
}

// Middleware creates HTTP middleware for rate limiting.
// It wraps an HTTP handler and rate limits requests based on the key extracted by keyFunc.
//
// When a request is rate limited, the middleware returns HTTP 429 (Too Many Requests)
// with an X-Retry-After header indicating when to retry.
//
// Example:
//
//	limiter := New(DefaultConfig())
//	middleware := Middleware(limiter, KeyByIP())
//	handler := middleware(http.HandlerFunc(myHandler))
func Middleware(limiter *Limiter, keyFunc KeyFunc) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			//get the key
			key := keyFunc(r)

			//get the result
			result := limiter.Allow(key)

			if result.Allowed == false {
				retrySec := int(result.RetryAfter.Seconds())
				w.Header().Add("X-Retry-After", fmt.Sprintf("%d", retrySec))
				w.WriteHeader(429)
				w.Write([]byte("Rate limit exceeded"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}