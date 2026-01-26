package handlers

import (
	"net/http"
	"seigo/internal/http/middleware"
	"seigo/internal/model"
	"sort"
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

	// Get all errata and references for this edition
	allErrata, err := h.DB.GetErrataByEdition(bookID, editionID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	allReferences, err := h.DB.GetReferencesByEdition(bookID, editionID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Group errata and references by page
	pageMap := make(map[string]*model.PageWithErrata)

	// Process errata
	for _, erratum := range allErrata {
		pageKey := erratum.PageNorm
		if _, exists := pageMap[pageKey]; !exists {
			pageMap[pageKey] = &model.PageWithErrata{
				EditionID:  editionID,
				PageNorm:   erratum.PageNorm,
				PageLabel:  erratum.PageLabel,
				PageSort:   0, // Will be filled from pages table
				Errata:     []model.ErratumSummary{},
				References: []model.ReferenceSummary{},
				CreatedAt:  erratum.CreatedAt,
			}
		}

		// Add erratum summary to this page
		location := ""
		if erratum.Location != nil {
			location = *erratum.Location
		}
		summary := model.ErratumSummary{
			ID:               erratum.ID,
			Location:         location,
			Correction:       erratum.Correction,
			Note:             erratum.Note,
			IsFixed:          erratum.IsFixed,
			FixedFromEdition: erratum.FixedFromEdition,
			CreatedAt:        erratum.CreatedAt,
		}
		pageMap[pageKey].Errata = append(pageMap[pageKey].Errata, summary)

		// Update page created_at to earliest item
		if erratum.CreatedAt.Before(pageMap[pageKey].CreatedAt) {
			pageMap[pageKey].CreatedAt = erratum.CreatedAt
		}
	}

	// Process references
	for _, reference := range allReferences {
		pageKey := reference.PageNorm
		if _, exists := pageMap[pageKey]; !exists {
			pageMap[pageKey] = &model.PageWithErrata{
				EditionID:  editionID,
				PageNorm:   reference.PageNorm,
				PageLabel:  reference.PageLabel,
				PageSort:   0, // Will be filled from pages table
				Errata:     []model.ErratumSummary{},
				References: []model.ReferenceSummary{},
				CreatedAt:  reference.CreatedAt,
			}
		}

		// Add reference summary to this page
		refSummary := model.ReferenceSummary{
			ID:        reference.ID,
			Body:      reference.Body,
			CreatedAt: reference.CreatedAt,
		}
		pageMap[pageKey].References = append(pageMap[pageKey].References, refSummary)

		// Update page created_at to earliest item
		if reference.CreatedAt.Before(pageMap[pageKey].CreatedAt) {
			pageMap[pageKey].CreatedAt = reference.CreatedAt
		}
	}

	// Get page sort values
	for pageNorm, pageData := range pageMap {
		page, err := h.DB.GetPage(bookID, editionID, pageNorm)
		if err == nil && page.PageSort != nil {
			pageData.PageSort = *page.PageSort
		}
	}

	// Convert map to slice and sort
	var pagesWithErrata []model.PageWithErrata
	for _, pageData := range pageMap {
		pagesWithErrata = append(pagesWithErrata, *pageData)
	}

	// Sort by page_sort, then page_label
	sortPagesWithErrata(pagesWithErrata)

	// Get user from context
	user := middleware.GetUserFromContext(r.Context())

	isSystemAdmin := false
	if user != nil {
		isSystemAdmin = h.IsSystemAdminOrInDB(user.GitHubID)
	}

	data := map[string]interface{}{
		"Book":            book,
		"Edition":         edition,
		"PagesWithErrata": pagesWithErrata,
		"User":            user,
		"IsSystemAdmin":   isSystemAdmin,
		"Request":         r,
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
		isSystemAdmin := false
		if user != nil {
			isSystemAdmin = h.IsSystemAdminOrInDB(user.GitHubID)
		}
		data := map[string]interface{}{
			"Book":          book,
			"Editions":      editions,
			"User":          user,
			"IsSystemAdmin": isSystemAdmin,
			"Request":       r,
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
	// Valid values: "" (default, only errata), "post" (only posts without errata)

	var allPagesWithErrata []model.PageWithErrata
	var allSummaries []model.PageSummary

	if filterType == "post" {
		// Get page summaries for posts without errata
		allSummaries, err = h.DB.GetPagesSummaryByEdition(selectedEdition.BookID, selectedEdition.ID, filterType)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		// Convert to PageWithErrata format (but with no errata)
		for _, summary := range allSummaries {
			allPagesWithErrata = append(allPagesWithErrata, model.PageWithErrata{
				EditionID: summary.EditionID,
				PageNorm:  summary.PageNorm,
				PageLabel: summary.PageLabel,
				PageSort:  summary.PageSort,
				Errata:    []model.ErratumSummary{},
				PostCount: summary.PostCount,
				CreatedAt: summary.CreatedAt,
			})
		}
	} else {
		// Default: Get all errata and references for selected edition
		allErrata, err := h.DB.GetErrataByEdition(selectedEdition.BookID, selectedEdition.ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		allReferences, err := h.DB.GetReferencesByEdition(selectedEdition.BookID, selectedEdition.ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Group errata and references by page
		pageMap := make(map[string]*model.PageWithErrata)

		// Process errata
		for _, erratum := range allErrata {
			pageKey := erratum.PageNorm
			if _, exists := pageMap[pageKey]; !exists {
				pageMap[pageKey] = &model.PageWithErrata{
					EditionID:  selectedEdition.ID,
					PageNorm:   erratum.PageNorm,
					PageLabel:  erratum.PageLabel,
					PageSort:   0, // Will be filled from pages table
					Errata:     []model.ErratumSummary{},
					References: []model.ReferenceSummary{},
					CreatedAt:  erratum.CreatedAt,
				}
			}

			// Add erratum summary to this page
			location := ""
			if erratum.Location != nil {
				location = *erratum.Location
			}
			summary := model.ErratumSummary{
				ID:               erratum.ID,
				Location:         location,
				Correction:       erratum.Correction,
				Note:             erratum.Note,
				IsFixed:          erratum.IsFixed,
				FixedFromEdition: erratum.FixedFromEdition,
				CreatedAt:        erratum.CreatedAt,
			}
			pageMap[pageKey].Errata = append(pageMap[pageKey].Errata, summary)

			// Update page created_at to earliest item
			if erratum.CreatedAt.Before(pageMap[pageKey].CreatedAt) {
				pageMap[pageKey].CreatedAt = erratum.CreatedAt
			}
		}

		// Process references
		for _, reference := range allReferences {
			pageKey := reference.PageNorm
			if _, exists := pageMap[pageKey]; !exists {
				pageMap[pageKey] = &model.PageWithErrata{
					EditionID:  selectedEdition.ID,
					PageNorm:   reference.PageNorm,
					PageLabel:  reference.PageLabel,
					PageSort:   0, // Will be filled from pages table
					Errata:     []model.ErratumSummary{},
					References: []model.ReferenceSummary{},
					CreatedAt:  reference.CreatedAt,
				}
			}

			// Add reference summary to this page
			refSummary := model.ReferenceSummary{
				ID:        reference.ID,
				Body:      reference.Body,
				CreatedAt: reference.CreatedAt,
			}
			pageMap[pageKey].References = append(pageMap[pageKey].References, refSummary)

			// Update page created_at to earliest item
			if reference.CreatedAt.Before(pageMap[pageKey].CreatedAt) {
				pageMap[pageKey].CreatedAt = reference.CreatedAt
			}
		}

		// Get page sort values
		for pageNorm, pageData := range pageMap {
			page, err := h.DB.GetPage(selectedEdition.BookID, selectedEdition.ID, pageNorm)
			if err == nil && page.PageSort != nil {
				pageData.PageSort = *page.PageSort
			}
		}

		// Convert map to slice
		for _, pageData := range pageMap {
			allPagesWithErrata = append(allPagesWithErrata, *pageData)
		}
	}

	// Sort by page_sort, then page_label
	sortPagesWithErrata(allPagesWithErrata)

	// Pagination
	const itemsPerPage = 10
	pageStr := r.URL.Query().Get("page")
	page := 1
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	totalItems := len(allPagesWithErrata)
	totalPages := (totalItems + itemsPerPage - 1) / itemsPerPage
	if totalPages == 0 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}

	// Slice for current page
	startIdx := (page - 1) * itemsPerPage
	endIdx := startIdx + itemsPerPage
	if endIdx > totalItems {
		endIdx = totalItems
	}

	var pagesWithErrata []model.PageWithErrata
	if totalItems > 0 {
		pagesWithErrata = allPagesWithErrata[startIdx:endIdx]
	}

	// Get user from context
	user := middleware.GetUserFromContext(r.Context())

	isSystemAdmin := false
	if user != nil {
		isSystemAdmin = h.IsSystemAdminOrInDB(user.GitHubID)
	}

	data := map[string]interface{}{
		"Book":            book,
		"Editions":        editions,
		"SelectedEdition": selectedEdition,
		"PagesWithErrata": pagesWithErrata,
		"User":            user,
		"IsSystemAdmin":   isSystemAdmin,
		"CurrentPage":     page,
		"TotalPages":      totalPages,
		"TotalItems":      totalItems,
		"FilterType":      filterType,
		"Request":         r,
	}

	if err := h.Templates.ExecuteTemplate(w, "book_errata.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// sortPagesWithErrata sorts pages by page_sort first, then by page_label
func sortPagesWithErrata(pages []model.PageWithErrata) {
	sort.Slice(pages, func(i, j int) bool {
		if pages[i].PageSort != pages[j].PageSort {
			return pages[i].PageSort < pages[j].PageSort
		}
		return pages[i].PageLabel < pages[j].PageLabel
	})
}
