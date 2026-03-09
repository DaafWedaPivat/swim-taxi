package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// cookieSecure controls the Secure flag on session cookies.
// Set COOKIE_SECURE=true in production (HTTPS) environments.
var cookieSecure = os.Getenv("COOKIE_SECURE") == "true"

func jsonResponse(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("json encode error: %v", err)
	}
}

func jsonError(w http.ResponseWriter, status int, msg string) {
	jsonResponse(w, status, map[string]string{"error": msg})
}

// POST /api/register
func handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		Username    string `json:"username"`
		DisplayName string `json:"displayname"`
		Password    string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	req.DisplayName = strings.TrimSpace(req.DisplayName)
	if req.Username == "" || req.Password == "" || req.DisplayName == "" {
		jsonError(w, http.StatusBadRequest, "username, displayname, and password are required")
		return
	}
	if len(req.Username) > 50 {
		jsonError(w, http.StatusBadRequest, "username too long (max 50)")
		return
	}
	if len(req.Password) < 6 {
		jsonError(w, http.StatusBadRequest, "password must be at least 6 characters")
		return
	}

	user, err := createUser(req.Username, req.DisplayName, req.Password)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique") {
			jsonError(w, http.StatusConflict, "username already taken")
			return
		}
		log.Printf("register error: %v", err)
		jsonError(w, http.StatusInternalServerError, "failed to create user")
		return
	}

	session, err := createSession(user.ID)
	if err != nil {
		log.Printf("session create error: %v", err)
		jsonError(w, http.StatusInternalServerError, "user created but failed to create session")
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
	})
}

// POST /api/login
func handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if req.Username == "" || req.Password == "" {
		jsonError(w, http.StatusBadRequest, "username and password required")
		return
	}

	id, _, displayname, hash, err := getUserByUsernameWithHash(req.Username)
	if err != nil {
		jsonError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)); err != nil {
		jsonError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}

	session, err := createSession(id)
	if err != nil {
		log.Printf("session create error: %v", err)
		jsonError(w, http.StatusInternalServerError, "failed to create session")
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
	jsonResponse(w, http.StatusOK, map[string]interface{}{
		"id":          id,
		"username":    req.Username,
		"displayname": displayname,
	})
}

// POST /api/logout
func handleLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonError(w, http.StatusMethodNotAllowed, "method not allowed")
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
	jsonResponse(w, http.StatusOK, map[string]string{"message": "logged out"})
}

// GET /api/me
func handleMe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	userID, ok := getUserIDFromContext(r)
	if !ok {
		jsonError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	user, err := getUserByID(userID)
	if err != nil {
		jsonError(w, http.StatusNotFound, "user not found")
		return
	}
	jsonResponse(w, http.StatusOK, map[string]interface{}{
		"id":          user.ID,
		"username":    user.Username,
		"displayname": user.DisplayName,
	})
}

// GET /api/calendar?month=YYYY-MM
func handleCalendar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonError(w, http.StatusMethodNotAllowed, "method not allowed")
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
			jsonError(w, http.StatusBadRequest, "month must be YYYY-MM")
			return
		}
		var err error
		year, err = strconv.Atoi(parts[0])
		if err != nil {
			jsonError(w, http.StatusBadRequest, "invalid year")
			return
		}
		month, err = strconv.Atoi(parts[1])
		if err != nil || month < 1 || month > 12 {
			jsonError(w, http.StatusBadRequest, "invalid month")
			return
		}
	}

	days, err := getCalendarForMonth(year, month, userID)
	if err != nil {
		log.Printf("calendar error: %v", err)
		jsonError(w, http.StatusInternalServerError, "failed to get calendar")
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
		jsonError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	userID, ok := getUserIDFromContext(r)
	if !ok {
		jsonError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req struct {
		DrivingDateID int `json:"driving_date_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.DrivingDateID == 0 {
		jsonError(w, http.StatusBadRequest, "driving_date_id required")
		return
	}
	if err := signupForDate(userID, req.DrivingDateID); err != nil {
		if strings.Contains(err.Error(), "full") {
			jsonError(w, http.StatusConflict, err.Error())
			return
		}
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique") {
			jsonError(w, http.StatusConflict, "already signed up for this date")
			return
		}
		log.Printf("signup error: %v", err)
		jsonError(w, http.StatusInternalServerError, "failed to sign up")
		return
	}
	jsonResponse(w, http.StatusCreated, map[string]string{"message": "signed up successfully"})
}

// DELETE /api/signup
func handleRemoveSignup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		jsonError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	userID, ok := getUserIDFromContext(r)
	if !ok {
		jsonError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req struct {
		DrivingDateID int `json:"driving_date_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.DrivingDateID == 0 {
		jsonError(w, http.StatusBadRequest, "driving_date_id required")
		return
	}
	if err := removeSignup(userID, req.DrivingDateID); err != nil {
		if strings.Contains(err.Error(), "not found") {
			jsonError(w, http.StatusNotFound, "signup not found")
			return
		}
		log.Printf("remove signup error: %v", err)
		jsonError(w, http.StatusInternalServerError, "failed to remove signup")
		return
	}
	jsonResponse(w, http.StatusOK, map[string]string{"message": "signup removed"})
}

// GET /api/insights
func handleInsights(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	insights, err := getInsights()
	if err != nil {
		log.Printf("insights error: %v", err)
		jsonError(w, http.StatusInternalServerError, "failed to get insights")
		return
	}
	if insights == nil {
		insights = []InsightRow{}
	}
	jsonResponse(w, http.StatusOK, insights)
}

// GET /api/alerts
func handleAlerts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	alerts, err := getAlerts()
	if err != nil {
		log.Printf("alerts error: %v", err)
		jsonError(w, http.StatusInternalServerError, "failed to get alerts")
		return
	}
	if alerts == nil {
		alerts = []CalendarDay{}
	}
	jsonResponse(w, http.StatusOK, alerts)
}

// handleSignupOrRemove routes POST and DELETE for /api/signup
func handleSignupRoute(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		handleSignup(w, r)
	case http.MethodDelete:
		handleRemoveSignup(w, r)
	default:
		jsonError(w, http.StatusMethodNotAllowed, fmt.Sprintf("method %s not allowed", r.Method))
	}
}
