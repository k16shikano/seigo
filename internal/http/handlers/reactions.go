package handlers

import (
	"net/http"
	"seigo/internal/http/middleware"
)

// AddReaction adds or updates a user's reaction to an item
func (h *Handler) AddReaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get user from context
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	itemID := r.FormValue("item_id")
	reactionType := r.FormValue("reaction_type")
	redirectURL := r.FormValue("redirect_url")

	if itemID == "" || reactionType == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Determine target type (item or post)
	targetType := "item"
	// Check if it's an item
	_, err := h.DB.GetItem(itemID)
	if err != nil {
		// Not an item, check if it's a post
		_, err = h.DB.GetPost(itemID)
		if err != nil {
			http.Error(w, "Invalid item_id", http.StatusBadRequest)
			return
		}
		targetType = "post"
	}

	// Validate reaction type
	validReactionTypes := map[string]bool{
		"plus_one":        true,
		"minus_one":       true,
		"under_review":    true,
		"not_an_erratum":  true,
	}

	if !validReactionTypes[reactionType] {
		http.Error(w, "Invalid reaction type", http.StatusBadRequest)
		return
	}

	// Check if admin-only reaction types
	if reactionType == "under_review" || reactionType == "not_an_erratum" {
		// Check if user is system admin or book admin
		isSystemAdmin := h.IsSystemAdminOrInDB(user.GitHubID)

		if !isSystemAdmin {
			// Check if book admin - need to get item first to know which book
			// For now, just check system admin
			http.Error(w, "Only admins can use this reaction type", http.StatusForbidden)
			return
		}
	}

	// Add or update reaction
	err = h.DB.AddReaction(targetType, itemID, user.GitHubID, reactionType)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if redirectURL != "" {
		http.Redirect(w, r, redirectURL, http.StatusSeeOther)
	} else {
		w.WriteHeader(http.StatusOK)
	}
}

// RemoveReaction removes a user's reaction from an item
func (h *Handler) RemoveReaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get user from context
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	itemID := r.FormValue("item_id")
	redirectURL := r.FormValue("redirect_url")

	if itemID == "" {
		http.Error(w, "Missing item_id", http.StatusBadRequest)
		return
	}

	// Determine target type (item or post)
	targetType := "item"
	// Check if it's an item
	_, err := h.DB.GetItem(itemID)
	if err != nil {
		// Not an item, check if it's a post
		_, err = h.DB.GetPost(itemID)
		if err != nil {
			http.Error(w, "Invalid item_id", http.StatusBadRequest)
			return
		}
		targetType = "post"
	}

	// Remove reaction
	err = h.DB.RemoveReaction(targetType, itemID, user.GitHubID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if redirectURL != "" {
		http.Redirect(w, r, redirectURL, http.StatusSeeOther)
	} else {
		w.WriteHeader(http.StatusOK)
	}
}
