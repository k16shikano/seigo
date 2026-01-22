package middleware

import (
	"context"
	"net/http"
	"os"
	"seigo/internal/auth"
	"seigo/internal/db"
	"strings"
)

type contextKey string

const (
	userContextKey contextKey = "user"
)

// AuthMiddleware provides authentication checking
type AuthMiddleware struct {
	SessionManager *auth.SessionManager
	DB             *db.DB
}

// GetUserFromContext retrieves user session data from context
func GetUserFromContext(ctx context.Context) *auth.SessionData {
	user, ok := ctx.Value(userContextKey).(*auth.SessionData)
	if !ok {
		return nil
	}
	return user
}

// SetUserInContext sets user session data in context
func SetUserInContext(ctx context.Context, user *auth.SessionData) context.Context {
	return context.WithValue(ctx, userContextKey, user)
}

// WithUser attaches user info to context if authenticated
func (m *AuthMiddleware) WithUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, err := m.SessionManager.GetSession(r)
		if err == nil && session != nil {
			r = r.WithContext(SetUserInContext(r.Context(), session))

			// Refresh session to update LastActivityAt
			m.SessionManager.RefreshSession(w, session)
		}
		next.ServeHTTP(w, r)
	})
}

// RequireAuth requires authentication
func (m *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, err := m.SessionManager.GetSession(r)
		if err != nil || session == nil {
			http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
			return
		}

		r = r.WithContext(SetUserInContext(r.Context(), session))
		next.ServeHTTP(w, r)
	})
}

// isSystemAdmin checks if a user is a system administrator based on EDITOR_ALLOWLIST env var
func isSystemAdmin(githubID string) bool {
	allowlist := os.Getenv("EDITOR_ALLOWLIST")
	if allowlist == "" {
		return false
	}

	// Split by comma and check if githubID is in the list
	ids := strings.Split(allowlist, ",")
	for _, id := range ids {
		if strings.TrimSpace(id) == githubID {
			return true
		}
	}
	return false
}

// RequireBookAdmin requires book admin permission
func (m *AuthMiddleware) RequireBookAdmin(bookIDExtractor func(r *http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			session := GetUserFromContext(r.Context())
			if session == nil {
				http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
				return
			}

			bookID := bookIDExtractor(r)
			if bookID == "" {
				http.Error(w, "Book ID not found", http.StatusBadRequest)
				return
			}

			isAdmin, err := m.DB.IsBookAdmin(bookID, session.GitHubID)
			if err != nil {
				http.Error(w, "Failed to check admin permission", http.StatusInternalServerError)
				return
			}

			// System admins can manage all books
			if !isAdmin && !isSystemAdmin(session.GitHubID) {
				http.Error(w, "Forbidden: You are not an admin for this book", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// ExtractBookIDFromPath extracts book ID from URL path like /b/{book_id}/...
func ExtractBookIDFromPath(r *http.Request) string {
	path := r.URL.Path
	if !strings.HasPrefix(path, "/b/") {
		return ""
	}

	parts := strings.Split(strings.TrimPrefix(path, "/b/"), "/")
	if len(parts) > 0 {
		return parts[0]
	}
	return ""
}
