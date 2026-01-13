package main

import (
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/api/request", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("request allowed"))
	})

	log.Println("server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
