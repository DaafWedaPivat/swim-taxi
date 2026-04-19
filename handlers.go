package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// cookieSecure steuert das Secure-Flag beim Session-Cookie.
// COOKIE_SECURE=true in Produktionsumgebungen (HTTPS) setzen.
var cookieSecure = os.Getenv("COOKIE_SECURE") == "true"

func jsonResponse(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("JSON-Kodierungsfehler: %v", err)
	}
}

func jsonError(w http.ResponseWriter, status int, msg string) {
	jsonResponse(w, status, map[string]string{"error": msg})
}

func normalizeEmail(email string) (string, error) {
	email = strings.TrimSpace(email)
	if email == "" {
		return "", nil
	}
	if !strings.Contains(email, "@") {
		return "", fmt.Errorf("Ungültige E-Mail-Adresse")
	}
	return email, nil
}

// POST /api/register
func handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonError(w, http.StatusMethodNotAllowed, "Methode nicht erlaubt")
		return
	}
	var req struct {
		Username    string `json:"username"`
		DisplayName string `json:"displayname"`
		Color       string `json:"color"`
		Email       string `json:"email"`
		Password    string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, http.StatusBadRequest, "Ungültiger Anfrage-Body")
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	req.DisplayName = strings.TrimSpace(req.DisplayName)
	email, err := normalizeEmail(req.Email)
	if err != nil {
		jsonError(w, http.StatusBadRequest, err.Error())
		return
	}
	req.Email = email
	if req.Username == "" || req.Password == "" || req.DisplayName == "" {
		jsonError(w, http.StatusBadRequest, "Benutzername, Anzeigename und Passwort sind erforderlich")
		return
	}
	if len(req.Username) > 50 {
		jsonError(w, http.StatusBadRequest, "Benutzername zu lang (max. 50 Zeichen)")
		return
	}
	if len(req.Password) < 6 {
		jsonError(w, http.StatusBadRequest, "Passwort muss mindestens 6 Zeichen haben")
		return
	}

	user, err := createUser(req.Username, req.DisplayName, req.Email, req.Password, req.Color)
	if err != nil {
		if errors.Is(err, ErrColorInvalid) {
			jsonError(w, http.StatusBadRequest, "Ungültige Farbe")
			return
		}
		if errors.Is(err, ErrColorUnavailable) {
			jsonError(w, http.StatusConflict, "Gewählte Farbe ist bereits vergeben")
			return
		}
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique") {
			jsonError(w, http.StatusConflict, "Benutzername bereits vergeben")
			return
		}
		log.Printf("Registrierungsfehler: %v", err)
		jsonError(w, http.StatusInternalServerError, "Benutzer konnte nicht erstellt werden")
		return
	}

	session, err := createSession(user.ID)
	if err != nil {
		log.Printf("Session-Erstellungsfehler: %v", err)
		jsonError(w, http.StatusInternalServerError, "Benutzer erstellt, aber Session konnte nicht erstellt werden")
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    session.Token,
		Path:     "/",
		HttpOnly: true,
		Secure:   cookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionDuration.Seconds()),
	})
	jsonResponse(w, http.StatusCreated, map[string]interface{}{
		"id":          user.ID,
		"username":    user.Username,
		"displayname": user.DisplayName,
		"color":       user.Color,
		"email":       user.Email,
	})
}

// POST /api/login
func handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonError(w, http.StatusMethodNotAllowed, "Methode nicht erlaubt")
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, http.StatusBadRequest, "Ungültiger Anfrage-Body")
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if req.Username == "" || req.Password == "" {
		jsonError(w, http.StatusBadRequest, "Benutzername und Passwort erforderlich")
		return
	}

	id, _, displayname, hash, err := getUserByUsernameWithHash(req.Username)
	if err != nil {
		jsonError(w, http.StatusUnauthorized, "Ungültiger Benutzername oder Passwort")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)); err != nil {
		jsonError(w, http.StatusUnauthorized, "Ungültiger Benutzername oder Passwort")
		return
	}

	session, err := createSession(id)
	if err != nil {
		log.Printf("Session-Erstellungsfehler: %v", err)
		jsonError(w, http.StatusInternalServerError, "Session konnte nicht erstellt werden")
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    session.Token,
		Path:     "/",
		HttpOnly: true,
		Secure:   cookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionDuration.Seconds()),
	})
	user, err := getUserByID(id)
	if err != nil {
		log.Printf("Benutzer-Ladefehler nach Login: %v", err)
		jsonError(w, http.StatusInternalServerError, "Benutzerdaten konnten nicht geladen werden")
		return
	}
	jsonResponse(w, http.StatusOK, map[string]interface{}{
		"id":          id,
		"username":    req.Username,
		"displayname": displayname,
		"color":       user.Color,
	})
}

// POST /api/logout
func handleLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonError(w, http.StatusMethodNotAllowed, "Methode nicht erlaubt")
		return
	}
	cookie, err := r.Cookie("session")
	if err == nil {
		deleteSession(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   cookieSecure,
		MaxAge:   -1,
	})
	jsonResponse(w, http.StatusOK, map[string]string{"message": "Abgemeldet"})
}

// GET /api/me
func handleMe(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		userID, ok := getUserIDFromContext(r)
		if !ok {
			jsonError(w, http.StatusUnauthorized, "Nicht autorisiert")
			return
		}
		user, err := getUserByID(userID)
		if err != nil {
			jsonError(w, http.StatusNotFound, "Benutzer nicht gefunden")
			return
		}
		jsonResponse(w, http.StatusOK, map[string]interface{}{
			"id":          user.ID,
			"username":    user.Username,
			"displayname": user.DisplayName,
			"color":       user.Color,
			"email":       user.Email,
		})
	case http.MethodPut:
		userID, ok := getUserIDFromContext(r)
		if !ok {
			jsonError(w, http.StatusUnauthorized, "Nicht autorisiert")
			return
		}
		var req struct {
			Email string `json:"email"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			jsonError(w, http.StatusBadRequest, "Ungültiger Anfrage-Body")
			return
		}
		email, err := normalizeEmail(req.Email)
		if err != nil {
			jsonError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := updateUserEmail(userID, email); err != nil {
			log.Printf("E-Mail-Update-Fehler: %v", err)
			jsonError(w, http.StatusInternalServerError, "E-Mail konnte nicht gespeichert werden")
			return
		}
		jsonResponse(w, http.StatusOK, map[string]string{"message": "E-Mail aktualisiert"})
	default:
		jsonError(w, http.StatusMethodNotAllowed, "Methode nicht erlaubt")
	}
}

// GET /api/colors
func handleColorPalette(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonError(w, http.StatusMethodNotAllowed, "Methode nicht erlaubt")
		return
	}
	colors, err := getRegistrationColorPalette()
	if err != nil {
		log.Printf("Farbpalette-Ladefehler: %v", err)
		jsonError(w, http.StatusInternalServerError, "Farbpalette konnte nicht geladen werden")
		return
	}
	jsonResponse(w, http.StatusOK, map[string]interface{}{
		"colors": colors,
	})
}

// GET /api/calendar?month=YYYY-MM
func handleCalendar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonError(w, http.StatusMethodNotAllowed, "Methode nicht erlaubt")
		return
	}
	userID, _ := getUserIDFromContext(r)

	monthStr := r.URL.Query().Get("month")
	var year, month int
	if monthStr == "" {
		now := time.Now()
		year = now.Year()
		month = int(now.Month())
	} else {
		parts := strings.Split(monthStr, "-")
		if len(parts) != 2 {
			jsonError(w, http.StatusBadRequest, "Monat muss im Format YYYY-MM sein")
			return
		}
		var err error
		year, err = strconv.Atoi(parts[0])
		if err != nil {
			jsonError(w, http.StatusBadRequest, "Ungültiges Jahr")
			return
		}
		month, err = strconv.Atoi(parts[1])
		if err != nil || month < 1 || month > 12 {
			jsonError(w, http.StatusBadRequest, "Ungültiger Monat")
			return
		}
	}

	days, err := getCalendarForMonth(year, month, userID)
	if err != nil {
		log.Printf("Kalenderfehler: %v", err)
		jsonError(w, http.StatusInternalServerError, "Kalender konnte nicht geladen werden")
		return
	}
	if days == nil {
		days = []CalendarDay{}
	}
	jsonResponse(w, http.StatusOK, days)
}

// POST /api/signup
func handleSignup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonError(w, http.StatusMethodNotAllowed, "Methode nicht erlaubt")
		return
	}
	userID, ok := getUserIDFromContext(r)
	if !ok {
		jsonError(w, http.StatusUnauthorized, "Nicht autorisiert")
		return
	}
	var req struct {
		DrivingDateID int    `json:"driving_date_id"`
		CarType       string `json:"car_type"`
		ChildIDs      []int  `json:"children"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, http.StatusBadRequest, "Ungültiger Anfrage-Body")
		return
	}
	if req.DrivingDateID == 0 {
		jsonError(w, http.StatusBadRequest, "driving_date_id erforderlich")
		return
	}
	if req.CarType == "" {
		req.CarType = "pkw"
	}

	// Wenn keine Kinder angegeben, eigene Kinder automatisch hinzufügen
	if len(req.ChildIDs) == 0 {
		ownChildren, err := getChildrenForUser(userID)
		if err == nil {
			for _, c := range ownChildren {
				req.ChildIDs = append(req.ChildIDs, c.ID)
			}
		}
	}

	if err := signupForDate(userID, req.DrivingDateID, req.CarType, req.ChildIDs); err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique") {
			jsonError(w, http.StatusConflict, "Bereits für dieses Datum angemeldet")
			return
		}
		log.Printf("Anmeldefehler: %v", err)
		jsonError(w, http.StatusInternalServerError, "Anmeldung fehlgeschlagen")
		return
	}
	jsonResponse(w, http.StatusCreated, map[string]string{"message": "Erfolgreich angemeldet"})
}

// DELETE /api/signup
func handleRemoveSignup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		jsonError(w, http.StatusMethodNotAllowed, "Methode nicht erlaubt")
		return
	}
	userID, ok := getUserIDFromContext(r)
	if !ok {
		jsonError(w, http.StatusUnauthorized, "Nicht autorisiert")
		return
	}
	var req struct {
		DrivingDateID int `json:"driving_date_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, http.StatusBadRequest, "Ungültiger Anfrage-Body")
		return
	}
	if req.DrivingDateID == 0 {
		jsonError(w, http.StatusBadRequest, "driving_date_id erforderlich")
		return
	}
	if err := removeSignup(userID, req.DrivingDateID); err != nil {
		if strings.Contains(err.Error(), "nicht gefunden") {
			jsonError(w, http.StatusNotFound, "Anmeldung nicht gefunden")
			return
		}
		log.Printf("Abmeldefehler: %v", err)
		jsonError(w, http.StatusInternalServerError, "Abmeldung fehlgeschlagen")
		return
	}
	jsonResponse(w, http.StatusOK, map[string]string{"message": "Abmeldung erfolgreich"})
}

// handleSignupRoute leitet POST und DELETE für /api/signup weiter
func handleSignupRoute(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		handleSignup(w, r)
	case http.MethodDelete:
		handleRemoveSignup(w, r)
	default:
		jsonError(w, http.StatusMethodNotAllowed, fmt.Sprintf("Methode %s nicht erlaubt", r.Method))
	}
}

// GET /api/insights?schuljahr=2025/2026
func handleInsights(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonError(w, http.StatusMethodNotAllowed, "Methode nicht erlaubt")
		return
	}

	var insights []InsightRow
	var err error
	var syName string

	schuljahr := r.URL.Query().Get("schuljahr")
	if schuljahr != "" {
		sy, ok := getSchoolYearByName(schuljahr)
		if !ok {
			jsonError(w, http.StatusBadRequest, "Ungültiges Schuljahr-Format (erwartet z.B. 2025/2026)")
			return
		}
		syName = sy.Name
		insights, err = getInsightsForPeriod(sy.StartDate, sy.EndDate)
	} else {
		sy := getCurrentSchoolYear()
		syName = sy.Name
		insights, err = getInsights()
	}

	if err != nil {
		log.Printf("Einsichtenfehler: %v", err)
		jsonError(w, http.StatusInternalServerError, "Einsichten konnten nicht geladen werden")
		return
	}
	if insights == nil {
		insights = []InsightRow{}
	}
	jsonResponse(w, http.StatusOK, map[string]interface{}{
		"school_year": syName,
		"insights":    insights,
	})
}

// GET /api/insights/history
func handleInsightsHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonError(w, http.StatusMethodNotAllowed, "Methode nicht erlaubt")
		return
	}
	history, err := getHistoricalInsights()
	if err != nil {
		log.Printf("Historische Einsichtenfehler: %v", err)
		jsonError(w, http.StatusInternalServerError, "Historische Einsichten konnten nicht geladen werden")
		return
	}
	if history == nil {
		history = []SchoolYearInsights{}
	}
	jsonResponse(w, http.StatusOK, history)
}

// handleChat verarbeitet GET und POST für /api/chat
func handleChat(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		limitStr := r.URL.Query().Get("limit")
		limit := 50
		if limitStr != "" {
			if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
				limit = l
			}
		}
		messages, err := getChatMessages(limit)
		if err != nil {
			log.Printf("Chat-Ladefehler: %v", err)
			jsonError(w, http.StatusInternalServerError, "Nachrichten konnten nicht geladen werden")
			return
		}
		if messages == nil {
			messages = []ChatMessage{}
		}
		jsonResponse(w, http.StatusOK, messages)

	case http.MethodPost:
		userID, ok := getUserIDFromContext(r)
		if !ok {
			jsonError(w, http.StatusUnauthorized, "Nicht autorisiert")
			return
		}
		var req struct {
			Message   string `json:"message"`
			SendEmail bool   `json:"send_email"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			jsonError(w, http.StatusBadRequest, "Ungültiger Anfrage-Body")
			return
		}
		req.Message = strings.TrimSpace(req.Message)
		if req.Message == "" {
			jsonError(w, http.StatusBadRequest, "Nachricht darf nicht leer sein")
			return
		}
		if len(req.Message) > 1000 {
			jsonError(w, http.StatusBadRequest, "Nachricht zu lang (max. 1000 Zeichen)")
			return
		}
		msg, err := addChatMessage(userID, req.Message)
		if err != nil {
			log.Printf("Chat-Sendefehler: %v", err)
			jsonError(w, http.StatusInternalServerError, "Nachricht konnte nicht gespeichert werden")
			return
		}
		if req.SendEmail {
			if recipients, err := getAllUserEmailsExcept(userID); err != nil {
				log.Printf("E-Mail-Empfängerfehler: %v", err)
			} else if len(recipients) > 0 {
				subject := fmt.Sprintf("Neue Swim Taxi Nachricht von %s", msg.DisplayName)
				body := fmt.Sprintf("%s schrieb:\n\n%s", msg.DisplayName, msg.Message)
				if err := sendMail(recipients, subject, body); err != nil {
					log.Printf("E-Mail-Sendeproblem: %v", err)
				}
			}
		}
		jsonResponse(w, http.StatusCreated, msg)

	default:
		jsonError(w, http.StatusMethodNotAllowed, fmt.Sprintf("Methode %s nicht erlaubt", r.Method))
	}
}

// GET /api/alerts
func handleAlerts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonError(w, http.StatusMethodNotAllowed, "Methode nicht erlaubt")
		return
	}
	alerts, err := getAlerts()
	if err != nil {
		log.Printf("Alarmfehler: %v", err)
		jsonError(w, http.StatusInternalServerError, "Alarme konnten nicht geladen werden")
		return
	}
	if alerts == nil {
		alerts = []CalendarDay{}
	}
	jsonResponse(w, http.StatusOK, alerts)
}

// handleChildren verarbeitet GET, POST, DELETE für /api/children
func handleChildren(w http.ResponseWriter, r *http.Request) {
	userID, ok := getUserIDFromContext(r)
	if !ok {
		jsonError(w, http.StatusUnauthorized, "Nicht autorisiert")
		return
	}

	switch r.Method {
	case http.MethodGet:
		children, err := getChildrenForUser(userID)
		if err != nil {
			log.Printf("Kinderfehler: %v", err)
			jsonError(w, http.StatusInternalServerError, "Kinder konnten nicht geladen werden")
			return
		}
		if children == nil {
			children = []Child{}
		}
		jsonResponse(w, http.StatusOK, children)

	case http.MethodPost:
		var req struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			jsonError(w, http.StatusBadRequest, "Ungültiger Anfrage-Body")
			return
		}
		req.Name = strings.TrimSpace(req.Name)
		if req.Name == "" {
			jsonError(w, http.StatusBadRequest, "Name des Kindes ist erforderlich")
			return
		}
		if len(req.Name) > 100 {
			jsonError(w, http.StatusBadRequest, "Name zu lang (max. 100 Zeichen)")
			return
		}
		child, err := addChild(userID, req.Name)
		if err != nil {
			log.Printf("Kind-Hinzufügungsfehler: %v", err)
			jsonError(w, http.StatusInternalServerError, "Kind konnte nicht hinzugefügt werden")
			return
		}
		jsonResponse(w, http.StatusCreated, child)

	case http.MethodDelete:
		var req struct {
			ChildID int `json:"child_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			jsonError(w, http.StatusBadRequest, "Ungültiger Anfrage-Body")
			return
		}
		if req.ChildID == 0 {
			jsonError(w, http.StatusBadRequest, "child_id erforderlich")
			return
		}
		if err := removeChild(userID, req.ChildID); err != nil {
			if strings.Contains(err.Error(), "nicht gefunden") {
				jsonError(w, http.StatusNotFound, "Kind nicht gefunden")
				return
			}
			log.Printf("Kind-Entfernungsfehler: %v", err)
			jsonError(w, http.StatusInternalServerError, "Kind konnte nicht entfernt werden")
			return
		}
		jsonResponse(w, http.StatusOK, map[string]string{"message": "Kind entfernt"})

	default:
		jsonError(w, http.StatusMethodNotAllowed, fmt.Sprintf("Methode %s nicht erlaubt", r.Method))
	}
}

// GET /api/children/all — Alle Kinder aller Eltern abrufen
func handleAllChildren(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonError(w, http.StatusMethodNotAllowed, "Methode nicht erlaubt")
		return
	}
	children, err := getAllChildren()
	if err != nil {
		log.Printf("Alle-Kinder-Fehler: %v", err)
		jsonError(w, http.StatusInternalServerError, "Alle Kinder konnten nicht geladen werden")
		return
	}
	if children == nil {
		children = []ChildWithParent{}
	}
	jsonResponse(w, http.StatusOK, children)
}

// PUT /api/signup/children — Kinder einer Anmeldung aktualisieren
func handleUpdateSignupChildren(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		jsonError(w, http.StatusMethodNotAllowed, "Methode nicht erlaubt")
		return
	}
	userID, ok := getUserIDFromContext(r)
	if !ok {
		jsonError(w, http.StatusUnauthorized, "Nicht autorisiert")
		return
	}
	var req struct {
		DrivingDateID int   `json:"driving_date_id"`
		ChildIDs      []int `json:"children"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, http.StatusBadRequest, "Ungültiger Anfrage-Body")
		return
	}
	if req.DrivingDateID == 0 {
		jsonError(w, http.StatusBadRequest, "driving_date_id erforderlich")
		return
	}

	signupID, err := getSignupID(userID, req.DrivingDateID)
	if err != nil {
		jsonError(w, http.StatusNotFound, "Anmeldung nicht gefunden")
		return
	}

	if req.ChildIDs == nil {
		req.ChildIDs = []int{}
	}

	if err := updateSignupChildren(signupID, req.ChildIDs); err != nil {
		log.Printf("Kind-Aktualisierungsfehler: %v", err)
		jsonError(w, http.StatusInternalServerError, "Kinder konnten nicht aktualisiert werden")
		return
	}
	jsonResponse(w, http.StatusOK, map[string]string{"message": "Kinder aktualisiert"})
}
