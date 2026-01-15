package main

import (
	"log"
	"net/http"

	"github.com/yourname/distributed-rate-limiter/internal/limiter"
)

func main() {
	bucket := limiter.NewTokenBucket(5, 1) // capacity=5, refill=1/sec

	http.HandleFunc("/api/request", func(w http.ResponseWriter, r *http.Request) {
		if !bucket.Allow() {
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
