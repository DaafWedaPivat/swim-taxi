package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	// Datenbank initialisieren
	initDB()

	// Session-Bereinigung starten
	go purgeExpiredSessions()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()

	// Statische Dateien
	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/", fs)

	// Auth-Endpunkte (keine Authentifizierung erforderlich)
	mux.HandleFunc("/api/register", handleRegister)
	mux.HandleFunc("/api/colors", handleColorPalette)
	mux.HandleFunc("/api/login", handleLogin)
	mux.HandleFunc("/api/logout", handleLogout)

	// Geschützte Endpunkte (Authentifizierung erforderlich)
	mux.Handle("/api/me", requireAuth(http.HandlerFunc(handleMe)))
	mux.Handle("/api/calendar", requireAuth(http.HandlerFunc(handleCalendar)))
	mux.Handle("/api/signup", requireAuth(http.HandlerFunc(handleSignupRoute)))
	mux.Handle("/api/signup/children", requireAuth(http.HandlerFunc(handleUpdateSignupChildren)))
	mux.Handle("/api/insights", requireAuth(http.HandlerFunc(handleInsights)))
	mux.Handle("/api/insights/history", requireAuth(http.HandlerFunc(handleInsightsHistory)))
	mux.Handle("/api/alerts", requireAuth(http.HandlerFunc(handleAlerts)))
	mux.Handle("/api/chat", requireAuth(http.HandlerFunc(handleChat)))
	mux.Handle("/api/children", requireAuth(http.HandlerFunc(handleChildren)))
	mux.Handle("/api/children/all", requireAuth(http.HandlerFunc(handleAllChildren)))

	log.Printf("Swim Taxi Server startet auf :%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Serverfehler: %v", err)
	}
}
