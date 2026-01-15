package main

import (
	"log"
	"net/http"

	"github.com/Kan-O435/distributed-rate-limiter/internal/limiter"
	"github.com//distributed-rate-limiter/internal/middleware"
)

func main() {
	rateLimiter := limiter.NewTokenBucket(5, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/request", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("request allowed"))
	})

	handler := middleware.RateLimit(rateLimiter)(mux)

	log.Println("server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
