package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"seigo/internal/auth"
	"seigo/internal/http/middleware"
	"seigo/internal/validation"
	"strings"
)

// IsSystemAdmin checks if a user is a system administrator based on EDITOR_ALLOWLIST env var
func IsSystemAdmin(githubID string) bool {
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

// IsSystemAdminOrInDB checks if a user is a system admin (from env var or database)
func (h *Handler) IsSystemAdminOrInDB(githubID string) bool {
	// First check EDITOR_ALLOWLIST (bootstrap admins)
	if IsSystemAdmin(githubID) {
		return true
	}

	// Then check database
	isAdmin, err := h.DB.IsSystemAdminDB(githubID)
	if err != nil {
		// Log error but don't fail - fall back to false
		return false
	}
	return isAdmin
}

// AdminHome shows the global admin page
func (h *Handler) AdminHome(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
		return
	}

	// Check if user is system admin - REQUIRED for admin page
	if !h.IsSystemAdminOrInDB(user.GitHubID) {
		http.Error(w, "Forbidden: Only system administrators can access this page", http.StatusForbidden)
		return
	}

	books, err := h.DB.GetAllBooks()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Get all system administrators
	systemAdmins, err := h.DB.GetAllSystemAdmins()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Books":        books,
		"User":         user,
		"SystemAdmins": systemAdmins,
		"Request":      r,
	}

	if err := h.Templates.ExecuteTemplate(w, "admin_home.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// BookAdmin shows the book admin page
func (h *Handler) BookAdmin(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())

	// Extract book ID from path
	bookID := middleware.ExtractBookIDFromPath(r)

	book, err := h.DB.GetBook(bookID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	editions, err := h.DB.GetEditionsByBook(bookID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	admins, err := h.DB.GetBookAdmins(bookID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	pages, err := h.DB.GetPagesForBook(bookID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Book":     book,
		"Editions": editions,
		"Admins":   admins,
		"Pages":    pages,
		"User":     user,
		"Request":  r,
	}

	if err := h.Templates.ExecuteTemplate(w, "book_admin.html", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// AddBookAdmin adds a user as a book admin
func (h *Handler) AddBookAdmin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	bookID := r.FormValue("book_id")
	githubUsername := r.FormValue("github_username")

	if bookID == "" || githubUsername == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Get GitHub user info by username
	githubUser, err := auth.GetUserByUsername(r.Context(), githubUsername)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to find GitHub user '%s': %v", githubUsername, err), http.StatusBadRequest)
		return
	}

	githubID := fmt.Sprintf("%d", githubUser.ID)

	// Upsert user in our database
	var name, avatarURL *string
	if githubUser.Name != "" {
		name = &githubUser.Name
	}
	if githubUser.AvatarURL != "" {
		avatarURL = &githubUser.AvatarURL
	}
	if err := h.DB.UpsertUser(githubID, githubUser.Login, name, avatarURL); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Add as book admin
	if err := h.DB.AddBookAdmin(bookID, githubID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/b/"+bookID+"/admin", http.StatusSeeOther)
}

// RemoveBookAdmin removes a user as a book admin
func (h *Handler) RemoveBookAdmin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	bookID := r.FormValue("book_id")
	githubID := r.FormValue("github_id")

	if bookID == "" || githubID == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	if err := h.DB.RemoveBookAdmin(bookID, githubID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/b/"+bookID+"/admin", http.StatusSeeOther)
}

// UpdateItemStatus updates the fix status of an item (admin only)
func (h *Handler) UpdateItemStatus(w http.ResponseWriter, r *http.Request) {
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
	isFixedStr := r.FormValue("is_fixed")
	fixedFromEditionID := r.FormValue("fixed_from_edition_id")

	if itemID == "" {
		http.Error(w, "Missing item_id", http.StatusBadRequest)
		return
	}

	// Get item to find the book ID
	item, err := h.DB.GetItem(itemID)
	if err != nil {
		http.Error(w, "Item not found", http.StatusNotFound)
		return
	}

	// Get edition to find the book ID
	edition, err := h.DB.GetEdition(item.BookID, item.EditionID)
	if err != nil {
		http.Error(w, "Edition not found", http.StatusNotFound)
		return
	}

	// Check if user is book admin or system admin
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

	isFixed := isFixedStr == "true"

	var fixedFromPtr *string
	if isFixed && fixedFromEditionID != "" {
		fixedFromPtr = &fixedFromEditionID
	}

	// Update item in database
	if err := h.DB.UpdateItemStatus(itemID, isFixed, fixedFromPtr); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Redirect back to referrer or book page
	referer := r.Header.Get("Referer")
	if referer == "" {
		referer = "/"
	}
	http.Redirect(w, r, referer, http.StatusSeeOther)
}

// CreateBookHandler is the admin version of creating a book
func (h *Handler) CreateBookHandler(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
		return
	}

	// Check if user is a system administrator
	if !h.IsSystemAdminOrInDB(user.GitHubID) {
		http.Error(w, "Forbidden: Only system administrators can create books", http.StatusForbidden)
		return
	}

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

	if id == "" || title == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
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

	// Create book
	if err := h.DB.CreateBook(id, title); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Add current user as admin
	if err := h.DB.AddBookAdmin(id, user.GitHubID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Create a dummy user entry if it doesn't exist
	// (This is a workaround for the foreign key constraint)
	h.DB.UpsertUser(user.GitHubID, user.GitHubUsername, nil, nil)

	http.Redirect(w, r, "/b/"+id+"/admin", http.StatusSeeOther)
}

// DeleteBook deletes a book (system admin only)
func (h *Handler) DeleteBook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
		return
	}

	// Check if user is a system administrator
	if !h.IsSystemAdminOrInDB(user.GitHubID) {
		http.Error(w, "Forbidden: Only system administrators can delete books", http.StatusForbidden)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	bookID := r.FormValue("book_id")
	if bookID == "" {
		http.Error(w, "Missing book_id", http.StatusBadRequest)
		return
	}

	if err := h.DB.DeleteBook(bookID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

// DeleteEdition deletes an edition (book admin or system admin)
func (h *Handler) DeleteEdition(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	editionID := r.FormValue("edition_id")
	bookID := r.FormValue("book_id")
	if editionID == "" || bookID == "" {
		http.Error(w, "Missing edition_id or book_id", http.StatusBadRequest)
		return
	}

	// Check if user is book admin or system admin
	isBookAdmin, err := h.DB.IsBookAdmin(bookID, user.GitHubID)
	if err != nil {
		http.Error(w, "Error checking permissions", http.StatusInternalServerError)
		return
	}
	// System admins can manage all books
	if !isBookAdmin && !h.IsSystemAdminOrInDB(user.GitHubID) {
		http.Error(w, "Forbidden: You are not an admin for this book", http.StatusForbidden)
		return
	}

	if err := h.DB.DeleteEdition(bookID, editionID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/b/"+bookID+"/admin", http.StatusSeeOther)
}

// DeleteBookCover handles book cover image deletion
func (h *Handler) DeleteBookCover(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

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
	if bookID == "" {
		http.Error(w, "Missing book_id", http.StatusBadRequest)
		return
	}

	// Check if user is book admin or system admin
	isBookAdmin, err := h.DB.IsBookAdmin(bookID, user.GitHubID)
	if err != nil {
		http.Error(w, "Error checking permissions", http.StatusInternalServerError)
		return
	}
	if !isBookAdmin && !h.IsSystemAdminOrInDB(user.GitHubID) {
		http.Error(w, "Forbidden: You are not an admin for this book", http.StatusForbidden)
		return
	}

	// Get current cover path
	book, err := h.DB.GetBook(bookID)
	if err != nil {
		http.Error(w, "Book not found", http.StatusNotFound)
		return
	}

	// Delete file if exists
	if book.CoverImagePath != nil && *book.CoverImagePath != "" {
		// Remove leading slash and prepend /data
		filepath := "/data" + *book.CoverImagePath
		os.Remove(filepath) // Ignore error if file doesn't exist
	}

	// Update database to remove cover path
	if err := h.DB.UpdateBookCoverImage(bookID, ""); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/b/"+bookID+"/admin", http.StatusSeeOther)
}

// UploadBookCover handles book cover image upload
func (h *Handler) UploadBookCover(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
		return
	}

	// Parse multipart form (10 MB max)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	bookID := r.FormValue("book_id")
	if bookID == "" {
		http.Error(w, "Missing book_id", http.StatusBadRequest)
		return
	}

	// Check if user is book admin or system admin
	isBookAdmin, err := h.DB.IsBookAdmin(bookID, user.GitHubID)
	if err != nil {
		http.Error(w, "Error checking permissions", http.StatusInternalServerError)
		return
	}
	if !isBookAdmin && !h.IsSystemAdminOrInDB(user.GitHubID) {
		http.Error(w, "Forbidden: You are not an admin for this book", http.StatusForbidden)
		return
	}

	// Get uploaded file
	file, header, err := r.FormFile("cover_image")
	if err != nil {
		http.Error(w, "No file uploaded", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Validate file type
	contentType := header.Header.Get("Content-Type")
	if contentType != "image/jpeg" && contentType != "image/png" {
		http.Error(w, "Only JPEG and PNG images are allowed", http.StatusBadRequest)
		return
	}

	// Create covers directory if it doesn't exist
	coversDir := "/data/covers"
	if err := os.MkdirAll(coversDir, 0755); err != nil {
		http.Error(w, "Failed to create covers directory", http.StatusInternalServerError)
		return
	}

	// Generate filename with extension
	ext := ".jpg"
	if contentType == "image/png" {
		ext = ".png"
	}
	filename := bookID + ext

	// Save file
	filepath := fmt.Sprintf("%s/%s", coversDir, filename)
	dst, err := os.Create(filepath)
	if err != nil {
		http.Error(w, "Failed to save file", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		http.Error(w, "Failed to write file", http.StatusInternalServerError)
		return
	}

	// Update database
	relativePath := "/covers/" + filename
	if err := h.DB.UpdateBookCoverImage(bookID, relativePath); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/b/"+bookID+"/admin", http.StatusSeeOther)
}

func extractBookIDFromAdminPath(path string) string {
	// /b/{book_id}/admin -> book_id
	if !strings.HasPrefix(path, "/b/") {
		return ""
	}

	parts := strings.Split(strings.TrimPrefix(path, "/b/"), "/")
	if len(parts) > 0 {
		return parts[0]
	}
	return ""
}

// DeletePage handles page deletion
func (h *Handler) DeletePage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	editionID := r.FormValue("edition_id")
	pageNorm := r.FormValue("page_norm")
	bookID := r.FormValue("book_id")

	if editionID == "" || pageNorm == "" || bookID == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Check if user is book admin or system admin
	isBookAdmin, err := h.DB.IsBookAdmin(bookID, user.GitHubID)
	if err != nil {
		http.Error(w, "Error checking permissions", http.StatusInternalServerError)
		return
	}
	if !isBookAdmin && !h.IsSystemAdminOrInDB(user.GitHubID) {
		http.Error(w, "Forbidden: You are not an admin for this book", http.StatusForbidden)
		return
	}

	// Delete the page
	if err := h.DB.DeletePage(bookID, editionID, pageNorm); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Redirect to book admin page
	http.Redirect(w, r, "/b/"+bookID+"/admin", http.StatusSeeOther)
}

// AddSystemAdmin adds a user as a system administrator
func (h *Handler) AddSystemAdmin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
		return
	}

	// Only system admins can add other system admins
	if !h.IsSystemAdminOrInDB(user.GitHubID) {
		http.Error(w, "Forbidden: Only system administrators can add other system admins", http.StatusForbidden)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	githubUsername := r.FormValue("github_username")
	if githubUsername == "" {
		http.Error(w, "Missing github_username", http.StatusBadRequest)
		return
	}

	// Get GitHub user info by username
	githubUser, err := auth.GetUserByUsername(r.Context(), githubUsername)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to find GitHub user '%s': %v", githubUsername, err), http.StatusBadRequest)
		return
	}

	githubID := fmt.Sprintf("%d", githubUser.ID)

	// Upsert user in our database
	var name, avatarURL *string
	if githubUser.Name != "" {
		name = &githubUser.Name
	}
	if githubUser.AvatarURL != "" {
		avatarURL = &githubUser.AvatarURL
	}
	if err := h.DB.UpsertUser(githubID, githubUser.Login, name, avatarURL); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Add as system admin
	if err := h.DB.AddSystemAdmin(githubID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

// RemoveSystemAdmin removes a user from system administrators
func (h *Handler) RemoveSystemAdmin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Redirect(w, r, "/auth/login", http.StatusSeeOther)
		return
	}

	// Only system admins can remove other system admins
	if !h.IsSystemAdminOrInDB(user.GitHubID) {
		http.Error(w, "Forbidden: Only system administrators can remove other system admins", http.StatusForbidden)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	githubID := r.FormValue("github_id")
	if githubID == "" {
		http.Error(w, "Missing github_id", http.StatusBadRequest)
		return
	}

	// Prevent removing yourself
	if githubID == user.GitHubID {
		http.Error(w, "Cannot remove yourself as system admin", http.StatusBadRequest)
		return
	}

	if err := h.DB.RemoveSystemAdmin(githubID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}
