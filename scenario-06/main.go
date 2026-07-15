package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

type session struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Speaker    string `json:"speaker"`
	Capacity   int    `json:"capacity"`
	Registered int    `json:"registered"`
}

var sessions = []session{
	{ID: "go-agents", Title: "Building with Coding Agents", Speaker: "Avery", Capacity: 2},
	{ID: "go-scale", Title: "Go at Scale", Speaker: "Sam", Capacity: 3},
}

func newServer() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(response http.ResponseWriter, request *http.Request) {
		response.Header().Set("Content-Type", "application/json")
		json.NewEncoder(response).Encode(map[string]string{"status": "ok"})
	})

	// TODO: implement the session and registration API in REQUIREMENTS.md.
	mux.HandleFunc("/", func(response http.ResponseWriter, request *http.Request) {
		http.Error(response, "not implemented", http.StatusNotImplemented)
	})

	return mux
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("conference API listening on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, newServer()))
}
