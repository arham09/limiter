package main

import (
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/arham09/limiter" // Ensure this matches your actual local package path
)

func main() {
	// 1. Initialize Store
	// For this example, we use MemoryStore.
	// To use Redis, uncomment the lines below.
	store := limiter.NewMemoryStore()

	// rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	// store := limiter.NewRedisStore(rdb)

	// 2. Create Limiter
	// Limit: 5 requests per 10 seconds
	limiter := limiter.New(store, 5, 10*time.Second)
	// 3. Setup Router
	mux := http.NewServeMux()

	// --- Public Route (No Limit) ---
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome! This is a public route.\n"))
	})

	// --- Protected Route (Rate Limited) ---
	// We wrap the handler logic in our middleware function
	apiHandler := func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Success! You are seeing the protected content.\n"))
	}

	// Apply the middleware specifically to this route
	mux.HandleFunc("/api/sensitive", RateLimitMiddleware(limiter, apiHandler))

	fmt.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		panic(err)
	}
}

// RateLimitMiddleware acts as a decorator for http.HandlerFunc
func RateLimitMiddleware(l *limiter.Limiter, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		// 1. Identify the client (IP Address)
		// In production, check X-Forwarded-For if behind a proxy
		ip := r.RemoteAddr
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			ip = strings.TrimSpace(parts[0])
		} else {
			host, _, err := net.SplitHostPort(r.RemoteAddr)
			if err == nil {
				ip = host
			}
		}

		key := "ip:" + ip

		// 2. Check Rate Limit
		result, err := l.Allow(ctx, key)
		if err != nil {
			// On internal error (e.g., Redis down), decide to Fail Open or Fail Closed.
			// Here we Fail Open (allow traffic) and log the error.
			fmt.Printf("Rate limit error: %v\n", err)
			next(w, r)
			return
		}

		// 3. Set Informational Headers
		w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", result.Limit))
		w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", result.Remaining))

		// 4. Handle Blocking
		if !result.Allowed {
			// Calculate seconds to wait for Retry-After header
			waitSecs := int(result.RetryAfter.Seconds())
			if waitSecs < 1 {
				waitSecs = 1
			}

			w.Header().Set("Retry-After", fmt.Sprintf("%d", waitSecs))
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return
		}

		// 5. Proceed
		next(w, r)
	}
}
