package ratelimiter

import (
	// "sync"
	"net/http"
	"testing"
	"time"

	"golang.org/x/time/rate"
)

// BenchmarkAllow measures the performance of Allow() under single-user load.
func BenchmarkAllow(b *testing.B) {
	config := Config{
		Rate:          1000,
		Capacity:      10000,
		InitialTokens: 10000,
		TTL:           5 * time.Minute,
	}
	
	limiter := New(config)
	defer limiter.Stop()
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			limiter.Allow("user1")
		}
	})
}

// BenchmarkAllow_MultipleUsers measures performance with multiple users.
func BenchmarkAllow_MultipleUsers(b *testing.B) {
	config := Config{
		Rate:          1000,
		Capacity:      10000,
		InitialTokens: 10000,
		TTL:           5 * time.Minute,
	}
	
	limiter := New(config)
	defer limiter.Stop()
	
	userCount := 100
	users := make([]string, userCount)
	for i := 0; i < userCount; i++ {
		users[i] = "user" + string(rune(i))
	}
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			limiter.Allow(users[i%userCount])
			i++
		}
	})
}

// BenchmarkAllow_Concurrent measures performance under high concurrency.
func BenchmarkAllow_Concurrent(b *testing.B) {
	config := Config{
		Rate:          10000,
		Capacity:      100000,
		InitialTokens: 100000,
		TTL:           5 * time.Minute,
	}
	
	limiter := New(config)
	defer limiter.Stop()
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			limiter.Allow("user1")
		}
	})
}

// BenchmarkAllow_NewUser measures the cost of creating a new rate limiter for a user.
func BenchmarkAllow_NewUser(b *testing.B) {
	config := Config{
		Rate:          1000,
		Capacity:      10000,
		InitialTokens: 10000,
		TTL:           5 * time.Minute,
	}
	
	limiter := New(config)
	defer limiter.Stop()
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		userID := "user" + string(rune(i))
		limiter.Allow(userID)
	}
}

// BenchmarkMiddleware measures HTTP middleware overhead.
func BenchmarkMiddleware(b *testing.B) {
	config := DefaultConfig()
	limiter := New(config)
	defer limiter.Stop()
	
	middleware := Middleware(limiter, KeyByIP())
	
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	})
	
	wrappedHandler := middleware(handler)
	
	// Create a mock request
	req, _ := http.NewRequest("GET", "/", nil)
	req.RemoteAddr = "192.168.1.1:12345"
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		recorder := &mockResponseWriter{}
		wrappedHandler.ServeHTTP(recorder, req)
	}
}

// mockResponseWriter is a simple implementation of http.ResponseWriter for benchmarks.
type mockResponseWriter struct {
	header http.Header
	status int
	body   []byte
}

func (m *mockResponseWriter) Header() http.Header {
	if m.header == nil {
		m.header = make(http.Header)
	}
	return m.header
}

func (m *mockResponseWriter) Write(b []byte) (int, error) {
	m.body = append(m.body, b...)
	return len(b), nil
}

func (m *mockResponseWriter) WriteHeader(statusCode int) {
	m.status = statusCode
}




func BenchmarkAllow_vs_StandardLibrary(b *testing.B) {
	ratePerSec := 1000.0
	capacity := 10000.0
	
	// Your rate limiter
	config := Config{
		Rate:          ratePerSec,
		Capacity:      capacity,
		InitialTokens: capacity,
		TTL:           5 * time.Minute,
	}
	
	yourLimiter := New(config)
	defer yourLimiter.Stop()
	
	// Standard library rate limiter
	// Note: golang.org/x/time/rate uses int for burst, so we convert
	stdLimiter := rate.NewLimiter(rate.Limit(ratePerSec), int(capacity))
	
	// Pre-allow some tokens to match initial tokens
	for i := 0; i < int(capacity); i++ {
		stdLimiter.Allow()
	}
	
	b.Run("YourRateLimiter", func(b *testing.B) {
		b.ResetTimer()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				yourLimiter.Allow("user1")
			}
		})
	})
	
	b.Run("StandardLibrary", func(b *testing.B) {
		b.ResetTimer()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				stdLimiter.Allow()
			}
		})
	})
}

// BenchmarkAllow_vs_StandardLibrary_MultipleUsers compares with multiple users
func BenchmarkAllow_vs_StandardLibrary_MultipleUsers(b *testing.B) {
	ratePerSec := 1000.0
	capacity := 10000.0
	userCount := 100
	
	// Your rate limiter
	config := Config{
		Rate:          ratePerSec,
		Capacity:      capacity,
		InitialTokens: capacity,
		TTL:           5 * time.Minute,
	}
	
	yourLimiter := New(config)
	defer yourLimiter.Stop()
	
	// Standard library - create one limiter per user (simulating multi-user)
	stdLimiters := make([]*rate.Limiter, userCount)
	users := make([]string, userCount)
	for i := 0; i < userCount; i++ {
		stdLimiters[i] = rate.NewLimiter(rate.Limit(ratePerSec), int(capacity))
		users[i] = "user" + string(rune(i))
		// Pre-allow tokens
		for j := 0; j < int(capacity); j++ {
			stdLimiters[i].Allow()
		}
	}
	
	b.Run("YourRateLimiter", func(b *testing.B) {
		b.ResetTimer()
		b.RunParallel(func(pb *testing.PB) {
			i := 0
			for pb.Next() {
				yourLimiter.Allow(users[i%userCount])
				i++
			}
		})
	})
	
	b.Run("StandardLibrary", func(b *testing.B) {
		b.ResetTimer()
		b.RunParallel(func(pb *testing.PB) {
			i := 0
			for pb.Next() {
				stdLimiters[i%userCount].Allow()
				i++
			}
		})
	})
}

// BenchmarkAllow_vs_StandardLibrary_NewUser compares new user creation overhead
func BenchmarkAllow_vs_StandardLibrary_NewUser(b *testing.B) {
	ratePerSec := 1000.0
	capacity := 10000.0
	
	// Your rate limiter
	config := Config{
		Rate:          ratePerSec,
		Capacity:      capacity,
		InitialTokens: capacity,
		TTL:           5 * time.Minute,
	}
	
	yourLimiter := New(config)
	defer yourLimiter.Stop()
	
	b.Run("YourRateLimiter", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			userID := "user" + string(rune(i))
			yourLimiter.Allow(userID)
		}
	})
	
	b.Run("StandardLibrary", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			// Create new limiter each time (simulating new user)
			limiter := rate.NewLimiter(rate.Limit(ratePerSec), int(capacity))
			limiter.Allow()
		}
	})
}