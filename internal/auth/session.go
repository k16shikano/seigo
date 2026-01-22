package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const (
	sessionCookieName = "seigo_session"
	sessionMaxAge     = 7 * 24 * 60 * 60  // 7 days
	idleTimeout       = 30 * time.Minute  // 30 minutes idle timeout
)

// SessionManager handles session creation and validation
type SessionManager struct {
	hmacKey []byte
}

// SessionData represents session data
type SessionData struct {
	GitHubID       string    `json:"github_id"`
	GitHubUsername string    `json:"github_username"`
	ExpiresAt      time.Time `json:"expires_at"`
	LastActivityAt time.Time `json:"last_activity_at"`
	IssuedAt       time.Time `json:"issued_at"`
}

// NewSessionManager creates a new session manager
func NewSessionManager(hmacKey string) *SessionManager {
	return &SessionManager{
		hmacKey: []byte(hmacKey),
	}
}

// CreateSession creates a signed session cookie
func (sm *SessionManager) CreateSession(w http.ResponseWriter, githubID, githubUsername string) error {
	now := time.Now()
	data := SessionData{
		GitHubID:       githubID,
		GitHubUsername: githubUsername,
		ExpiresAt:      now.Add(sessionMaxAge * time.Second),
		LastActivityAt: now,
		IssuedAt:       now,
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal session data: %w", err)
	}

	// Encode data
	encoded := base64.URLEncoding.EncodeToString(jsonData)

	// Create HMAC signature
	h := hmac.New(sha256.New, sm.hmacKey)
	h.Write([]byte(encoded))
	signature := base64.URLEncoding.EncodeToString(h.Sum(nil))

	// Combine: data.signature
	cookieValue := encoded + "." + signature

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    cookieValue,
		Path:     "/",
		MaxAge:   sessionMaxAge,
		HttpOnly: true,
		Secure:   true, // Required for HTTPS (production)
		SameSite: http.SameSiteLaxMode,
	})

	return nil
}

// GetSession retrieves and validates session data
func (sm *SessionManager) GetSession(r *http.Request) (*SessionData, error) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return nil, fmt.Errorf("session cookie not found")
	}

	parts := strings.Split(cookie.Value, ".")
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid session cookie format")
	}

	encoded, signature := parts[0], parts[1]

	// Verify signature
	h := hmac.New(sha256.New, sm.hmacKey)
	h.Write([]byte(encoded))
	expectedSignature := base64.URLEncoding.EncodeToString(h.Sum(nil))

	if !hmac.Equal([]byte(signature), []byte(expectedSignature)) {
		return nil, fmt.Errorf("invalid session signature")
	}

	// Decode data
	jsonData, err := base64.URLEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("failed to decode session data: %w", err)
	}

	var data SessionData
	if err := json.Unmarshal(jsonData, &data); err != nil {
		return nil, fmt.Errorf("failed to unmarshal session data: %w", err)
	}

	// Check expiration
	now := time.Now()
	if now.After(data.ExpiresAt) {
		return nil, fmt.Errorf("session expired")
	}

	// Check idle timeout
	if now.Sub(data.LastActivityAt) > idleTimeout {
		return nil, fmt.Errorf("session idle timeout")
	}

	return &data, nil
}

// RefreshSession updates the LastActivityAt timestamp and re-signs the cookie
func (sm *SessionManager) RefreshSession(w http.ResponseWriter, session *SessionData) error {
	session.LastActivityAt = time.Now()

	jsonData, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("failed to marshal session data: %w", err)
	}

	// Encode data
	encoded := base64.URLEncoding.EncodeToString(jsonData)

	// Create HMAC signature
	h := hmac.New(sha256.New, sm.hmacKey)
	h.Write([]byte(encoded))
	signature := base64.URLEncoding.EncodeToString(h.Sum(nil))

	// Combine: data.signature
	cookieValue := encoded + "." + signature

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    cookieValue,
		Path:     "/",
		MaxAge:   sessionMaxAge,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})

	return nil
}

// ClearSession removes the session cookie
func (sm *SessionManager) ClearSession(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})
}

// GenerateStateToken generates a random state token for OAuth
func GenerateStateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}
