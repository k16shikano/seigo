package handlers

import (
	"fmt"
	"net/http"
	"seigo/internal/auth"
	"strconv"
)

// Login initiates GitHub OAuth flow
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	state, err := auth.GenerateStateToken()
	if err != nil {
		http.Error(w, "Failed to generate state token", http.StatusInternalServerError)
		return
	}

	// Store state in session/cookie for verification (simplified: using cookie)
	http.SetCookie(w, &http.Cookie{
		Name:     "oauth_state",
		Value:    state,
		Path:     "/",
		MaxAge:   600, // 10 minutes
		HttpOnly: true,
		Secure:   true, // Required for HTTPS (production)
		SameSite: http.SameSiteLaxMode,
	})

	// Store the original page URL to redirect back after login
	returnTo := r.Referer()
	if returnTo != "" {
		http.SetCookie(w, &http.Cookie{
			Name:     "oauth_return_to",
			Value:    returnTo,
			Path:     "/",
			MaxAge:   600, // 10 minutes
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteLaxMode,
		})
	}

	authURL := h.GitHubConfig.GetAuthURL(state)
	http.Redirect(w, r, authURL, http.StatusTemporaryRedirect)
}

// Callback handles GitHub OAuth callback
func (h *Handler) Callback(w http.ResponseWriter, r *http.Request) {
	// Verify state
	stateCookie, err := r.Cookie("oauth_state")
	if err != nil {
		http.Error(w, "State cookie not found", http.StatusBadRequest)
		return
	}

	state := r.URL.Query().Get("state")
	if state != stateCookie.Value {
		http.Error(w, "Invalid state parameter", http.StatusBadRequest)
		return
	}

	// Clear state cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "oauth_state",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})

	// Exchange code for token
	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "Code not found", http.StatusBadRequest)
		return
	}

	token, err := h.GitHubConfig.ExchangeCode(r.Context(), code)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to exchange token: %v", err), http.StatusInternalServerError)
		return
	}

	// Get user info
	githubUser, err := h.GitHubConfig.GetUser(r.Context(), token)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get user info: %v", err), http.StatusInternalServerError)
		return
	}

	// Store/update user in database
	githubID := strconv.FormatInt(githubUser.ID, 10)
	var githubName, githubAvatarURL *string
	if githubUser.Name != "" {
		githubName = &githubUser.Name
	}
	if githubUser.AvatarURL != "" {
		githubAvatarURL = &githubUser.AvatarURL
	}

	if err := h.DB.UpsertUser(githubID, githubUser.Login, githubName, githubAvatarURL); err != nil {
		http.Error(w, fmt.Sprintf("Failed to save user: %v", err), http.StatusInternalServerError)
		return
	}

	// Create session
	if err := h.SessionManager.CreateSession(w, githubID, githubUser.Login); err != nil {
		http.Error(w, fmt.Sprintf("Failed to create session: %v", err), http.StatusInternalServerError)
		return
	}

	fmt.Printf("Session created successfully for user %s (ID: %s)\n", githubUser.Login, githubID)

	// Redirect to the original page, or home if not available
	redirectTo := "/"
	if returnCookie, err := r.Cookie("oauth_return_to"); err == nil && returnCookie.Value != "" {
		redirectTo = returnCookie.Value
		// Clear the return cookie
		http.SetCookie(w, &http.Cookie{
			Name:     "oauth_return_to",
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			HttpOnly: true,
		})
	}
	http.Redirect(w, r, redirectTo, http.StatusSeeOther)
}

// Logout clears the session
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	h.SessionManager.ClearSession(w)
	// Redirect back to the original page
	redirectTo := r.Referer()
	if redirectTo == "" {
		redirectTo = "/"
	}
	http.Redirect(w, r, redirectTo, http.StatusSeeOther)
}
