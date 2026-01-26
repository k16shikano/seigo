package handlers

import (
	"net/http"
	"seigo/internal/http/middleware"
	"seigo/internal/model"
	"seigo/internal/page"
	"strings"
)

// CrossEditionPage shows a page across all editions of a book
func (h *Handler) CrossEditionPage(w http.ResponseWriter, r *http.Request) {
	// Parse URL: /b/{book_id}/p/{page_label}
	path := strings.TrimPrefix(r.URL.Path, "/b/")
	parts := strings.Split(path, "/")

	if len(parts) < 3 || parts[1] != "p" {
		http.NotFound(w, r)
		return
	}

	bookID := parts[0]
	pageLabel := parts[2]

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

	// Normalize page label
	pageNorm := page.NormalizePageLabel(pageLabel)

	// Get page items for each edition
	type EditionPageData struct {
		Edition *model.Edition
		Page    *model.Page
		Items   []model.PageItem
	}

	var editionPages []EditionPageData

	for _, edition := range editions {
		// Try to get page for this edition
		pg, err := h.DB.GetPage(edition.BookID, edition.ID, pageNorm)
		if err != nil {
			// Page doesn't exist in this edition, skip
			continue
		}

		// Get items for this page
		items, err := h.DB.GetPageItems(edition.BookID, edition.ID, pageNorm)
		if err != nil {
			continue
		}

		editionPages = append(editionPages, EditionPageData{
			Edition: &edition,
			Page:    pg,
			Items:   items,
		})
	}

	// Get user from context
	user := middleware.GetUserFromContext(r.Context())

	isSystemAdmin := false
	if user != nil {
		isSystemAdmin = h.IsSystemAdminOrInDB(user.GitHubID)
	}

	data := map[string]interface{}{
		"Book":          book,
		"PageLabel":     pageLabel,
		"PageNorm":      pageNorm,
		"EditionPages":  editionPages,
		"User":          user,
		"IsSystemAdmin": isSystemAdmin,
	}

	if err := h.Templates.ExecuteTemplate(w, "cross_edition_page.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
