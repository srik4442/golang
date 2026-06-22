package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type JSONResponse map[string]interface{}

func writeJSON(w http.ResponseWriter, status int, data JSONResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, `{"error":"failed to encode json"}`, http.StatusInternalServerError)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, JSONResponse{
			"error": "method not allowed",
		})
		return
	}

	writeJSON(w, http.StatusOK, JSONResponse{
		"status":  "ok",
		"message": "server is healthy",
	})
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, JSONResponse{
			"error": "method not allowed",
		})
		return
	}

	name := r.URL.Query().Get("name")
	if name == "" {
		name = "Gopher"
	}

	writeJSON(w, http.StatusOK, JSONResponse{
		"message": "Hello, " + name + "!",
	})
}

func timeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, JSONResponse{
			"error": "method not allowed",
		})
		return
	}

	now := time.Now()

	writeJSON(w, http.StatusOK, JSONResponse{
		"current_time": now.Format(time.RFC3339),
		"unix":         now.Unix(),
	})
}

func main() {
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/hello", helloHandler)
	http.HandleFunc("/time", timeHandler)

	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}