package main

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"sync"
	"time"
)

// Session stores an authenticated session in memory
type Session struct {
	Token     string
	UserID    int
	ExpiresAt time.Time
}

var (
	sessions        = make(map[string]*Session)
	sessionsMu      sync.RWMutex
	sessionDuration = 7 * 24 * time.Hour
)

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func createSession(userID int) (*Session, error) {
	token, err := generateToken()
	if err != nil {
		return nil, err
	}
	s := &Session{
		Token:     token,
		UserID:    userID,
		ExpiresAt: time.Now().Add(sessionDuration),
	}
	sessionsMu.Lock()
	sessions[token] = s
	sessionsMu.Unlock()
	return s, nil
}

func getSession(r *http.Request) (*Session, error) {
	cookie, err := r.Cookie("session")
	if err != nil {
		return nil, err
	}
	sessionsMu.RLock()
	s, ok := sessions[cookie.Value]
	sessionsMu.RUnlock()
	if !ok || time.Now().After(s.ExpiresAt) {
		return nil, nil
	}
	return s, nil
}

func deleteSession(token string) {
	sessionsMu.Lock()
	delete(sessions, token)
	sessionsMu.Unlock()
}

// purgeExpiredSessions periodically removes expired sessions
func purgeExpiredSessions() {
	ticker := time.NewTicker(1 * time.Hour)
	for range ticker.C {
		sessionsMu.Lock()
		for token, s := range sessions {
			if time.Now().After(s.ExpiresAt) {
				delete(sessions, token)
			}
		}
		sessionsMu.Unlock()
	}
}
