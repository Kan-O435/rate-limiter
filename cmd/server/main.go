package main

import (
	"log"
	"net/http"

	"github.com/yourname/distributed-rate-limiter/internal/limiter"
)

func main() {
	var rateLimiter limiter.Limiter
	rateLimiter = limiter.NewTokenBucket(5, 1)

	http.HandleFunc("/api/request", func(w http.ResponseWriter, r *http.Request) {
		clientID := r.Header.Get("X-Client-ID")
		if clientID == "" {
			clientID = "default"
		}

		if !rateLimiter.Allow(clientID) {
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte("rate limit exceeded"))
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("request allowed"))
	})

	log.Println("server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
