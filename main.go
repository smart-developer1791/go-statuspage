package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	page := NewStatusPage()
	hub := NewHub()
	handlers := NewHandlers(page, hub)

	// Serve static files
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "static/index.html")
	})

	// SSE endpoint
	http.HandleFunc("/events", handlers.HandleEvents)

	// API endpoints
	http.HandleFunc("/api/status", handlers.HandleGetStatus)
	http.HandleFunc("/api/service/update", handlers.HandleUpdateService)
	http.HandleFunc("/api/incident/create", handlers.HandleCreateIncident)
	http.HandleFunc("/api/incident/update", handlers.HandleUpdateIncident)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 Status Page running at http://localhost:%s", port)
	log.Printf("📡 SSE endpoint: http://localhost:%s/events", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
