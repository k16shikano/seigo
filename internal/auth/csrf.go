package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net/http"
	"sync"
	"time"
)

// CSRFManager handles CSRF token generation and validation
type CSRFManager struct {
	tokens map[string]time.Time
	mu     sync.RWMutex
}

// NewCSRFManager creates a new CSRF manager
func NewCSRFManager() *CSRFManager {
	manager := &CSRFManager{
		tokens: make(map[string]time.Time),
	}
	// Start cleanup goroutine
	go manager.cleanup()
	return manager
}

// GenerateToken generates a new CSRF token
func (m *CSRFManager) GenerateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := base64.URLEncoding.EncodeToString(b)

	m.mu.Lock()
	m.tokens[token] = time.Now().Add(1 * time.Hour)
	m.mu.Unlock()

	return token, nil
}

// ValidateToken validates a CSRF token and removes it
func (m *CSRFManager) ValidateToken(token string) error {
	if token == "" {
		return errors.New("empty CSRF token")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	expiry, exists := m.tokens[token]
	if !exists {
		return errors.New("invalid CSRF token")
	}

	if time.Now().After(expiry) {
		delete(m.tokens, token)
		return errors.New("expired CSRF token")
	}

	// Remove token after validation (one-time use)
	delete(m.tokens, token)
	return nil
}

// cleanup periodically removes expired tokens
func (m *CSRFManager) cleanup() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		m.mu.Lock()
		now := time.Now()
		for token, expiry := range m.tokens {
			if now.After(expiry) {
				delete(m.tokens, token)
			}
		}
		m.mu.Unlock()
	}
}

// GetTokenFromRequest extracts CSRF token from request
func GetTokenFromRequest(r *http.Request) string {
	// Try form value first
	if token := r.FormValue("csrf_token"); token != "" {
		return token
	}
	// Try header
	return r.Header.Get("X-CSRF-Token")
}

// CompareTokens performs constant-time comparison of CSRF tokens
func CompareTokens(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
