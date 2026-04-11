package handlers

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"seigo/internal/auth"
	"seigo/internal/db"
	"seigo/internal/http/middleware"
	"seigo/internal/model"
	"seigo/internal/notification"
	"seigo/internal/page"
	"seigo/internal/validation"
	"strconv"
	"strings"
)

type Handler struct {
	DB             *db.DB
	Templates      *template.Template
	GitHubConfig   *auth.GitHubConfig
	SessionManager *auth.SessionManager
	BaseURL        string
}

// Home shows the list of all books
func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	// Get search and sort parameters from query
	search := r.URL.Query().Get("search")
	sortBy := r.URL.Query().Get("sort")
	if sortBy == "" {
		sortBy = "updated_desc" // Default: most recently updated
	}

	books, err := h.DB.GetBooksWithFilter(search, sortBy)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Get user from context (set by middleware)
	user := middleware.GetUserFromContext(r.Context())

	isSystemAdmin := false
	if user != nil {
		isSystemAdmin = h.IsSystemAdminOrInDB(user.GitHubID)
	}

	data := map[string]interface{}{
		"Books":         books,
		"User":          user,
		"IsSystemAdmin": isSystemAdmin,
		"Search":        search,
		"Sort":          sortBy,
		"Request":       r,
	}

	if err := h.Templates.ExecuteTemplate(w, "home.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// BookDetail shows a book and its editions
func (h *Handler) BookDetail(w http.ResponseWriter, r *http.Request) {
	bookID := strings.TrimPrefix(r.URL.Path, "/b/")
	if idx := strings.Index(bookID, "/"); idx != -1 {
		bookID = bookID[:idx]
	}

	book, err := h.DB.GetBook(bookID)
	if err != nil {
		if err == sql.ErrNoRows {
			http.NotFound(w, r)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	editions, err := h.DB.GetEditionsByBook(bookID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Get user from context
	user := middleware.GetUserFromContext(r.Context())

	// Check if user is book admin or system admin
	isBookAdmin := false
	if user != nil {
		isBookAdmin, _ = h.DB.IsBookAdmin(bookID, user.GitHubID)
		// System admins can manage all books
		if !isBookAdmin {
			isBookAdmin = h.IsSystemAdminOrInDB(user.GitHubID)
		}
	}

	// Get recent errata for all editions (to display on book top page)
	type EditionErrata struct {
		Edition model.Edition
		Errata  []model.PageItem
	}
	var recentErrata []EditionErrata
	for _, edition := range editions {
		errata, err := h.DB.GetErrataByEdition(edition.BookID, edition.ID)
		if err != nil {
			continue
		}
		// Limit to first 5 errata per edition for book top page
		if len(errata) > 5 {
			errata = errata[:5]
		}
		if len(errata) > 0 {
			recentErrata = append(recentErrata, EditionErrata{
				Edition: edition,
				Errata:  errata,
			})
		}
	}

	isSystemAdmin := false
	if user != nil {
		isSystemAdmin = h.IsSystemAdminOrInDB(user.GitHubID)
	}

	data := map[string]interface{}{
		"Book":          book,
		"Editions":      editions,
		"User":          user,
		"IsBookAdmin":   isBookAdmin,
		"IsSystemAdmin": isSystemAdmin,
		"RecentErrata":  recentErrata,
		"Request":       r,
	}

	if err := h.Templates.ExecuteTemplate(w, "book.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// PageDetail shows a specific page in an edition
func (h *Handler) PageDetail(w http.ResponseWriter, r *http.Request) {
	// Parse URL: /b/{book_id}/e/{edition_id}/p/{page_label}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/b/"), "/")
	if len(parts) < 5 {
		http.NotFound(w, r)
		return
	}

	bookID := parts[0]
	editionID := parts[2]
	pageLabel := parts[4]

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

	// Upsert page
	pageNorm, err := h.DB.UpsertPage(bookID, editionID, pageLabel, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Get page
	pg, err := h.DB.GetPage(bookID, editionID, pageNorm)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Get all page items
	items, err := h.DB.GetPageItems(bookID, editionID, pageNorm)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Get reactions for each item
	for i := range items {
		items[i].Reactions, err = h.DB.GetReactionsByItem(items[i].ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	// Separate errata and references
	var errata []model.PageItem
	var references []model.PageItem
	for _, item := range items {
		if item.ItemType == "erratum" {
			errata = append(errata, item)
		} else if item.ItemType == "reference" {
			references = append(references, item)
		}
	}

	// Get all posts for this page (not just for items)
	allPosts, err := h.DB.GetPostsByPage(bookID, editionID, pageNorm)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Load reactions for each post
	for i := range allPosts {
		allPosts[i].Reactions, err = h.DB.GetReactionsByTarget("post", allPosts[i].ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	// Get all editions for this book (for the fixed_from dropdown)
	editions, err := h.DB.GetEditionsByBook(bookID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Get user from context
	user := middleware.GetUserFromContext(r.Context())

	// Check if user is book admin or system admin
	isBookAdmin := false
	if user != nil {
		isBookAdmin, _ = h.DB.IsBookAdmin(bookID, user.GitHubID)
		// System admins can manage all books
		if !isBookAdmin {
			isBookAdmin = h.IsSystemAdminOrInDB(user.GitHubID)
		}
	}

	// Get user's reactions for this page if logged in
	userReactions := make(map[string]string) // targetID -> reactionType
	if user != nil {
		// Get reactions for all items
		for _, item := range items {
			userReaction, err := h.DB.GetUserReactionForTarget("item", item.ID, user.GitHubID)
			if err == nil && userReaction != nil {
				userReactions[item.ID] = userReaction.ReactionType
			}
		}
		// Get reactions for all posts
		for i := range allPosts {
			userReaction, err := h.DB.GetUserReactionForTarget("post", allPosts[i].ID, user.GitHubID)
			if err == nil && userReaction != nil {
				userReactions[allPosts[i].ID] = userReaction.ReactionType
			}
		}
	}

	isSystemAdmin := false
	if user != nil {
		isSystemAdmin = h.IsSystemAdminOrInDB(user.GitHubID)
	}

	data := map[string]interface{}{
		"Book":          book,
		"Edition":       edition,
		"Page":          pg,
		"Errata":        errata,
		"References":    references,
		"Posts":         allPosts,
		"Editions":      editions,
		"User":          user,
		"IsBookAdmin":   isBookAdmin,
		"IsSystemAdmin": isSystemAdmin,
		"UserReactions": userReactions,
		"Request":       r,
	}

	if err := h.Templates.ExecuteTemplate(w, "page.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// UpdateItem handles item update (admin only)
func (h *Handler) UpdateItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Require authentication
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	itemID := r.FormValue("item_id")
	editionID := r.FormValue("edition_id")
	pageLabel := r.FormValue("page_label")
	itemType := r.FormValue("item_type")
	body := r.FormValue("body")
	location := r.FormValue("location")
	correction := r.FormValue("correction")
	note := r.FormValue("note")

	if itemID == "" || editionID == "" || pageLabel == "" || itemType == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Get the item to access book_id (need this for redirect URL)
	item, err := h.DB.GetItem(itemID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Check if user is book admin
	edition, err := h.DB.GetEdition(item.BookID, editionID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	isBookAdmin, err := h.DB.IsBookAdmin(edition.BookID, user.GitHubID)
	if err != nil {
		http.Error(w, "Error checking permissions", http.StatusInternalServerError)
		return
	}
	// System admins can manage all books
	if !isBookAdmin && !h.IsSystemAdminOrInDB(user.GitHubID) {
		http.Error(w, "Forbidden: You are not an admin for this book", http.StatusForbidden)
		return
	}

	// If this is an erratum and location is empty, delete the item
	if itemType == "erratum" && location == "" {
		err = h.DB.DeleteItem(itemID)
		if err != nil {
			http.Error(w, "Error deleting item: "+err.Error(), http.StatusInternalServerError)
			return
		}
		// Redirect back to the page
		redirectToBookPage(w, r, edition.BookID, editionID, pageLabel)
		return
	}

	// Validate based on item type
	if itemType == "erratum" {
		if location == "" {
			http.Error(w, "Location is required for erratum items", http.StatusBadRequest)
			return
		}
		if location != "" {
			if err := validation.ValidateText(location, "location", validation.MaxErrataLocation); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		}
		if correction != "" {
			if err := validation.ValidateText(correction, "correction", validation.MaxErrataCorrection); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		}
		if note != "" {
			if err := validation.ValidateText(note, "note", validation.MaxErrataNote); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		}
	} else if itemType == "reference" {
		if body == "" {
			http.Error(w, "Body is required for reference items", http.StatusBadRequest)
			return
		}
		if err := validation.ValidateText(body, "body", validation.MaxItemBody); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		body = validation.SanitizeMarkdown(body)
	}

	var isFixed bool
	var fixedFromEditionID *string
	var locationPtr, correctionPtr, notePtr *string

	if itemType == "erratum" {
		isFixedStr := r.FormValue("is_fixed")
		isFixed = isFixedStr == "true"

		if isFixed {
			fixedFrom := r.FormValue("fixed_from_edition_id")
			if fixedFrom != "" {
				fixedFromEditionID = &fixedFrom
			}
		}

		// Set pointers for erratum fields
		if location != "" {
			locationPtr = &location
		}
		if correction != "" {
			correctionPtr = &correction
		}
		if note != "" {
			notePtr = &note
		}
	}

	// Update item
	err = h.DB.UpdateItem(itemID, itemType, body, locationPtr, correctionPtr, notePtr, isFixed, fixedFromEditionID, &user.GitHubID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Redirect back to the page
	redirectToBookPage(w, r, edition.BookID, editionID, pageLabel)
}

// CreateItem handles item creation
func (h *Handler) CreateItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Require authentication for posting
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		// Save the return URL and redirect to login
		http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	bookID := r.FormValue("book_id")
	editionID := r.FormValue("edition_id")
	pageLabel := r.FormValue("page_label")
	itemType := r.FormValue("item_type")
	body := r.FormValue("body")
	location := r.FormValue("location")
	correction := r.FormValue("correction")
	note := r.FormValue("note")

	if bookID == "" || editionID == "" || pageLabel == "" || itemType == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Validate based on item type
	if itemType == "erratum" {
		if location == "" {
			http.Error(w, "Location is required for erratum items", http.StatusBadRequest)
			return
		}
		if location != "" {
			if err := validation.ValidateText(location, "location", validation.MaxErrataLocation); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		}
		if correction != "" {
			if err := validation.ValidateText(correction, "correction", validation.MaxErrataCorrection); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		}
		if note != "" {
			if err := validation.ValidateText(note, "note", validation.MaxErrataNote); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		}
	} else if itemType == "reference" {
		if body == "" {
			http.Error(w, "Body is required for reference items", http.StatusBadRequest)
			return
		}
		if err := validation.ValidateText(body, "body", validation.MaxItemBody); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		body = validation.SanitizeMarkdown(body)
	}

	// Resolve edition within this book (edition IDs are scoped per book)
	edition, err := h.DB.GetEdition(bookID, editionID)
	if err != nil {
		http.Error(w, "Edition not found", http.StatusNotFound)
		return
	}

	// Check if user is book admin (only admins can create items directly)
	isBookAdmin, err := h.DB.IsBookAdmin(bookID, user.GitHubID)
	if err != nil {
		http.Error(w, "Error checking permissions", http.StatusInternalServerError)
		return
	}
	// System admins can manage all books
	isAdmin := isBookAdmin || h.IsSystemAdminOrInDB(user.GitHubID)
	if !isAdmin {
		http.Error(w, "Forbidden: Only book administrators can create items", http.StatusForbidden)
		return
	}

	// Validate page label
	maxPage := 0
	if edition.PageCountHint != nil {
		maxPage = *edition.PageCountHint
	}
	if errMsg := page.ValidatePageLabel(pageLabel, maxPage); errMsg != "" {
		http.Error(w, errMsg, http.StatusBadRequest)
		return
	}

	pageNorm := page.NormalizePageLabel(pageLabel)

	// Ensure page exists (create if it doesn't)
	_, err = h.DB.UpsertPage(bookID, editionID, pageLabel, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var isFixed bool
	var fixedFromEditionID *string
	var locationPtr, correctionPtr, notePtr *string

	if itemType == "erratum" {
		isFixedStr := r.FormValue("is_fixed")
		isFixed = isFixedStr == "true"

		if isFixed {
			fixedFrom := r.FormValue("fixed_from_edition_id")
			if fixedFrom != "" {
				fixedFromEditionID = &fixedFrom
			}
		}

		// Set pointers for erratum fields
		if location != "" {
			locationPtr = &location
		}
		if correction != "" {
			correctionPtr = &correction
		}
		if note != "" {
			notePtr = &note
		}
	}

	// Save item with creator information
	_, err = h.DB.CreateItem(bookID, editionID, pageNorm, itemType, body, locationPtr, correctionPtr, notePtr, isFixed, fixedFromEditionID, &user.GitHubID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Send Slack notification asynchronously
	go func() {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic in CreateItem slack goroutine: %v", rec)
			}
		}()
		book, err := h.DB.GetBook(edition.BookID)
		if err != nil || book.SlackWebhookURL == nil {
			return // No webhook configured or error fetching book
		}

		// Prepare content preview
		content := ""
		if itemType == "erratum" {
			if locationPtr != nil {
				content = *locationPtr
			}
		} else {
			content = body
		}

		event := notification.NotificationEvent{
			Type:         itemType,
			BookTitle:    book.Title,
			PageLabel:    pageLabel,
			EditionLabel: edition.Label,
			Author:       user.GitHubUsername,
			Content:      content,
			URL:          fmt.Sprintf("%s/b/%s/e/%s/p/%s", h.BaseURL, edition.BookID, editionID, pageLabel),
		}

		if err := notification.SendSlackNotification(*book.SlackWebhookURL, event); err != nil {
			log.Printf("Failed to send Slack notification: %v", err)
		}
	}()

	// Redirect back to the page
	redirectToBookPage(w, r, edition.BookID, editionID, pageLabel)
}

// CreateBook handles book creation
func (h *Handler) CreateBook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	id := r.FormValue("id")
	title := r.FormValue("title")

	// Validate book ID
	if err := validation.ValidateBookID(id); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Validate title
	if err := validation.ValidateText(title, "title", validation.MaxBookTitle); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Validate book ID
	if err := validation.ValidateBookID(id); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Validate title
	if err := validation.ValidateText(title, "title", validation.MaxBookTitle); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.DB.CreateBook(id, title); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/b/"+id, http.StatusSeeOther)
}

// UpdateBook handles book metadata updates
func (h *Handler) UpdateBook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	bookID := r.FormValue("book_id")
	title := r.FormValue("title")

	if bookID == "" || title == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Validate title
	if err := validation.ValidateText(title, "title", validation.MaxBookTitle); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Parse optional fields
	var author, publisherURL, isbn, description, slackWebhookURL *string
	if a := r.FormValue("author"); a != "" {
		if err := validation.ValidateText(a, "author", validation.MaxAuthor); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		author = &a
	}
	if p := r.FormValue("publisher_url"); p != "" {
		if err := validation.ValidateURL(p); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		publisherURL = &p
	}
	if i := r.FormValue("isbn"); i != "" {
		if err := validation.ValidateISBN(i); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		isbn = &i
	}
	if d := r.FormValue("description"); d != "" {
		if err := validation.ValidateText(d, "description", validation.MaxDescription); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		description = &d
	}
	if s := r.FormValue("slack_webhook_url"); s != "" {
		if err := validation.ValidateURL(s); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		slackWebhookURL = &s
	}

	if err := h.DB.UpdateBook(bookID, title, author, publisherURL, isbn, description, slackWebhookURL); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/b/"+bookID, http.StatusSeeOther)
}

// CreatePost handles post/comment creation
func (h *Handler) CreatePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Require authentication for posting
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	bookID := r.FormValue("book_id")
	editionID := r.FormValue("edition_id")
	pageLabel := r.FormValue("page_label")
	body := r.FormValue("body")

	if bookID == "" || editionID == "" || pageLabel == "" || body == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Validate and sanitize body
	if err := validation.ValidateText(body, "body", validation.MaxPostBody); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	body = validation.SanitizeMarkdown(body)

	// Resolve edition within this book (edition IDs are scoped per book)
	edition, err := h.DB.GetEdition(bookID, editionID)
	if err != nil {
		http.Error(w, "Edition not found", http.StatusNotFound)
		return
	}

	// Validate page label
	maxPage := 0
	if edition.PageCountHint != nil {
		maxPage = *edition.PageCountHint
	}
	if errMsg := page.ValidatePageLabel(pageLabel, maxPage); errMsg != "" {
		http.Error(w, errMsg, http.StatusBadRequest)
		return
	}

	pageNorm := page.NormalizePageLabel(pageLabel)

	// Get or create the PageItem for this page
	pageItem, err := h.DB.GetOrCreatePageItem(bookID, editionID, pageNorm)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Create post attached to the PageItem
	_, err = h.DB.CreatePost(bookID, editionID, pageNorm, &pageItem.ID, body, user.GitHubID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Send Slack notification asynchronously
	go func() {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic in CreatePost slack goroutine: %v", rec)
			}
		}()
		book, err := h.DB.GetBook(edition.BookID)
		if err != nil || book.SlackWebhookURL == nil {
			return // No webhook configured or error fetching book
		}

		event := notification.NotificationEvent{
			Type:         "post",
			BookTitle:    book.Title,
			PageLabel:    pageLabel,
			EditionLabel: edition.Label,
			Author:       user.GitHubUsername,
			Content:      body,
			URL:          fmt.Sprintf("%s/b/%s/e/%s/p/%s", h.BaseURL, edition.BookID, editionID, pageLabel),
		}

		if err := notification.SendSlackNotification(*book.SlackWebhookURL, event); err != nil {
			log.Printf("Failed to send Slack notification: %v", err)
		}
	}()

	// Redirect back to the page (edition already retrieved for validation)
	redirectToBookPage(w, r, edition.BookID, editionID, pageLabel)
}

// CreateEdition handles edition creation
func (h *Handler) CreateEdition(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	id := r.FormValue("id")
	bookID := r.FormValue("book_id")
	label := r.FormValue("label")
	editionOrderStr := r.FormValue("edition_order")

	if id == "" || bookID == "" || label == "" || editionOrderStr == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Validate label
	if err := validation.ValidateText(label, "label", validation.MaxEditionLabel); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	editionOrder, err := strconv.Atoi(editionOrderStr)
	if err != nil {
		http.Error(w, "Invalid edition_order", http.StatusBadRequest)
		return
	}

	var pageCountHint *int
	if pch := r.FormValue("page_count_hint"); pch != "" {
		if val, err := strconv.Atoi(pch); err == nil {
			pageCountHint = &val
		}
	}

	if err := h.DB.CreateEdition(id, bookID, label, editionOrder, pageCountHint); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/b/"+bookID, http.StatusSeeOther)
}

// redirectToBookPage redirects to /b/{book}/e/{edition}/p/{page} with path segments escaped for valid Location headers.
func redirectToBookPage(w http.ResponseWriter, r *http.Request, bookID, editionID, pageLabel string) {
	loc := fmt.Sprintf("/b/%s/e/%s/p/%s",
		url.PathEscape(bookID),
		url.PathEscape(editionID),
		url.PathEscape(pageLabel))
	http.Redirect(w, r, loc, http.StatusSeeOther)
}
