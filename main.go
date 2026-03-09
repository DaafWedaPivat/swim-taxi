package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	// Initialize database
	initDB()

	// Start session cleanup goroutine
	go purgeExpiredSessions()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()

	// Static files
	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/", fs)

	// Auth endpoints (no auth required)
	mux.HandleFunc("/api/register", handleRegister)
	mux.HandleFunc("/api/login", handleLogin)
	mux.HandleFunc("/api/logout", handleLogout)

	// Protected endpoints (auth required)
	mux.Handle("/api/me", requireAuth(http.HandlerFunc(handleMe)))
	mux.Handle("/api/calendar", requireAuth(http.HandlerFunc(handleCalendar)))
	mux.Handle("/api/signup", requireAuth(http.HandlerFunc(handleSignupRoute)))
	mux.Handle("/api/insights", requireAuth(http.HandlerFunc(handleInsights)))
	mux.Handle("/api/alerts", requireAuth(http.HandlerFunc(handleAlerts)))

	log.Printf("Swim Taxi server starting on :%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
