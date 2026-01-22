package middleware

import (
	"context"
	"net/http"
	"seigo/internal/auth"
)

type csrfContextKey string

const csrfTokenKey csrfContextKey = "csrf_token"

type CSRFMiddleware struct {
	CSRFManager *auth.CSRFManager
}

// WithCSRFToken injects CSRF token into context for all requests
func (m *CSRFMiddleware) WithCSRFToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Generate token for GET requests (for forms)
		if r.Method == http.MethodGet {
			token, err := m.CSRFManager.GenerateToken()
			if err == nil {
				ctx := context.WithValue(r.Context(), csrfTokenKey, token)
				r = r.WithContext(ctx)
			}
		}
		next.ServeHTTP(w, r)
	})
}

// RequireCSRF validates CSRF token for POST requests
func (m *CSRFMiddleware) RequireCSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			token := auth.GetTokenFromRequest(r)
			if err := m.CSRFManager.ValidateToken(token); err != nil {
				http.Error(w, "CSRF token validation failed", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// GetCSRFTokenFromContext retrieves CSRF token from context
func GetCSRFTokenFromContext(ctx context.Context) string {
	if token, ok := ctx.Value(csrfTokenKey).(string); ok {
		return token
	}
	return ""
}
