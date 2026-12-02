package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync/atomic"
)

var counter atomic.Int64

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func idHandler(w http.ResponseWriter, r *http.Request) {
	id := counter.Add(1)
	pod := os.Getenv("POD_NAME")
	if pod == "" {
		pod = "unknown"
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"id": id, "pod": pod})
}

func main() {
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/id", idHandler)

	log.Println("notiflex-api listening on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
