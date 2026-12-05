package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz)

	log.Println("listening on :8080")
	err := http.ListenAndServe(":8080", mux)
	log.Fatal(err)
}