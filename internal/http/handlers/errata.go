package handlers

import (
	"net/http"
	"seigo/internal/http/middleware"
	"seigo/internal/model"
	"strconv"
	"strings"
)

// EditionErrata shows errata for a specific edition
func (h *Handler) EditionErrata(w http.ResponseWriter, r *http.Request) {
	// Parse URL: /b/{book_id}/e/{edition_id}/errata
	path := strings.TrimPrefix(r.URL.Path, "/b/")
	parts := strings.Split(path, "/")

	if len(parts) < 4 {
		http.NotFound(w, r)
		return
	}

	bookID := parts[0]
	editionID := parts[2]

	// Get book
	book, err := h.DB.GetBook(bookID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Get edition
	edition, err := h.DB.GetEdition(bookID, editionID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Get all errata for this edition
	errata, err := h.DB.GetErrataByEdition(bookID, editionID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Get user from context
	user := middleware.GetUserFromContext(r.Context())

	data := map[string]interface{}{
		"Book":    book,
		"Edition": edition,
		"Errata":  errata,
		"User":    user,
	}

	if err := h.Templates.ExecuteTemplate(w, "edition_errata.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// BookErrata shows errata for a book with edition selector
func (h *Handler) BookErrata(w http.ResponseWriter, r *http.Request) {
	// Parse URL: /b/{book_id}/errata
	bookID := strings.TrimPrefix(r.URL.Path, "/b/")
	bookID = strings.TrimSuffix(bookID, "/errata")

	// Get book
	book, err := h.DB.GetBook(bookID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Get all editions
	editions, err := h.DB.GetEditionsByBook(bookID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if len(editions) == 0 {
		// No editions yet
		user := middleware.GetUserFromContext(r.Context())
		data := map[string]interface{}{
			"Book":     book,
			"Editions": editions,
			"User":     user,
		}
		if err := h.Templates.ExecuteTemplate(w, "book_errata.html", data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	// Get selected edition from query parameter, or default to latest (highest edition_order)
	selectedEditionID := r.URL.Query().Get("edition")
	var selectedEdition *model.Edition

	if selectedEditionID != "" {
		// Find the selected edition
		for i := range editions {
			if editions[i].ID == selectedEditionID {
				selectedEdition = &editions[i]
				break
			}
		}
	}

	// If no valid selection, use the latest edition (highest edition_order)
	if selectedEdition == nil {
		selectedEdition = &editions[0] // editions are ordered by edition_order DESC from DB
		for i := range editions {
			if editions[i].EditionOrder > selectedEdition.EditionOrder {
				selectedEdition = &editions[i]
			}
		}
	}

	// Get filter type from query parameter
	filterType := r.URL.Query().Get("filter")
	// Valid values: "" (all), "erratum" (only errata), "post" (only posts)

	// Get page summaries for selected edition
	allSummaries, err := h.DB.GetPagesSummaryByEdition(selectedEdition.BookID, selectedEdition.ID, filterType)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Pagination
	const itemsPerPage = 10
	pageStr := r.URL.Query().Get("page")
	page := 1
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	totalItems := len(allSummaries)
	totalPages := (totalItems + itemsPerPage - 1) / itemsPerPage
	if totalPages == 0 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}

	// Slice summaries for current page
	startIdx := (page - 1) * itemsPerPage
	endIdx := startIdx + itemsPerPage
	if endIdx > totalItems {
		endIdx = totalItems
	}

	var summaries []model.PageSummary
	if totalItems > 0 {
		summaries = allSummaries[startIdx:endIdx]
	}

	// Get user from context
	user := middleware.GetUserFromContext(r.Context())

	data := map[string]interface{}{
		"Book":            book,
		"Editions":        editions,
		"SelectedEdition": selectedEdition,
		"Summaries":       summaries,
		"User":            user,
		"CurrentPage":     page,
		"TotalPages":      totalPages,
		"TotalItems":      totalItems,
		"FilterType":      filterType,
	}

	if err := h.Templates.ExecuteTemplate(w, "book_errata.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
