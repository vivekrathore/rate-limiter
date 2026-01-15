package main

import (
	"net/http"
	ratelimiter "github.com/vivekrathore/rateLimiter/ratelimiter"
)

func main() {
	config := ratelimiter.DefaultConfig()
	limiter := ratelimiter.New(config)
	defer limiter.Stop()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hello"))
	})

	userMiddleware := ratelimiter.Middleware(limiter, ratelimiter.KeyByUser())
	http.Handle("/api", userMiddleware(handler))

	http.ListenAndServe(":8080", nil)
}