package main

import (
	"flag"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"seigo/internal/auth"
	"seigo/internal/db"
	"seigo/internal/http/handlers"
	"seigo/internal/http/middleware"
	"strings"

	"github.com/gomarkdown/markdown"
	"github.com/gomarkdown/markdown/html"
	"github.com/gomarkdown/markdown/parser"
)

func main() {
	// Parse command-line flags
	dbPath := flag.String("db", "./seigo.db", "Path to SQLite database file")
	listen := flag.String("listen", "127.0.0.1:8080", "Address to listen on")
	flag.Parse()

	// Get environment variables for GitHub OAuth
	githubClientID := os.Getenv("GITHUB_CLIENT_ID")
	githubClientSecret := os.Getenv("GITHUB_CLIENT_SECRET")
	githubRedirectURL := os.Getenv("GITHUB_REDIRECT_URL")
	sessionHMACKey := os.Getenv("SESSION_HMAC_KEY")
	baseURL := os.Getenv("BASE_URL")

	// Use defaults if not set (for development)
	if githubClientID == "" {
		githubClientID = "your_github_client_id"
		log.Println("Warning: GITHUB_CLIENT_ID not set, using placeholder")
	}
	if githubClientSecret == "" {
		githubClientSecret = "your_github_client_secret"
		log.Println("Warning: GITHUB_CLIENT_SECRET not set, using placeholder")
	}
	if githubRedirectURL == "" {
		githubRedirectURL = "http://127.0.0.1:8080/auth/callback"
		log.Printf("Using default redirect URL: %s", githubRedirectURL)
	}
	if sessionHMACKey == "" {
		sessionHMACKey = "default-development-hmac-key-change-in-production"
		log.Println("Warning: SESSION_HMAC_KEY not set, using default (not secure for production!)")
	}
	if baseURL == "" {
		baseURL = "http://127.0.0.1:8080"
		log.Printf("Using default BASE_URL: %s", baseURL)
	}

	// Open database
	database, err := db.Open(*dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer database.Close()

	log.Printf("Database opened at %s", *dbPath)

	// Load templates
	templates, err := loadTemplates()
	if err != nil {
		log.Fatalf("Failed to load templates: %v", err)
	}

	// Create GitHub OAuth config
	githubConfig := auth.NewGitHubConfig(githubClientID, githubClientSecret, githubRedirectURL)

	// Create session manager
	sessionManager := auth.NewSessionManager(sessionHMACKey)

	// Create CSRF manager (stateless HMAC; same key family as session signing)
	csrfManager := auth.NewCSRFManager(sessionHMACKey)

	// Create handler
	h := &handlers.Handler{
		DB:             database,
		Templates:      templates,
		GitHubConfig:   githubConfig,
		SessionManager: sessionManager,
		BaseURL:        baseURL,
	}

	// Create middleware
	authMiddleware := &middleware.AuthMiddleware{
		SessionManager: sessionManager,
		DB:             database,
	}
	csrfMiddleware := &middleware.CSRFMiddleware{
		CSRFManager: csrfManager,
	}

	// Set up routes
	mux := http.NewServeMux()

	// Static files
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))
	mux.Handle("/covers/", http.StripPrefix("/covers/", http.FileServer(http.Dir("/data/covers"))))

	// Authentication routes
	mux.HandleFunc("/auth/login", h.Login)
	mux.HandleFunc("/auth/callback", h.Callback)
	mux.HandleFunc("/auth/logout", h.Logout)

	// Public routes
	mux.HandleFunc("/", h.Home)

	// Admin routes (require authentication)
	mux.Handle("/admin", authMiddleware.RequireAuth(http.HandlerFunc(h.AdminHome)))
	mux.Handle("/admin/books", authMiddleware.RequireAuth(csrfMiddleware.RequireCSRF(http.HandlerFunc(h.CreateBookHandler))))
	mux.Handle("/admin/books/update", authMiddleware.RequireAuth(csrfMiddleware.RequireCSRF(http.HandlerFunc(h.UpdateBook))))
	mux.Handle("/admin/books/delete", authMiddleware.RequireAuth(csrfMiddleware.RequireCSRF(http.HandlerFunc(h.DeleteBook))))
	mux.Handle("/admin/books/upload-cover", authMiddleware.RequireAuth(csrfMiddleware.RequireCSRF(http.HandlerFunc(h.UploadBookCover))))
	mux.Handle("/admin/books/delete-cover", authMiddleware.RequireAuth(csrfMiddleware.RequireCSRF(http.HandlerFunc(h.DeleteBookCover))))
	mux.Handle("/admin/editions/delete", authMiddleware.RequireAuth(csrfMiddleware.RequireCSRF(http.HandlerFunc(h.DeleteEdition))))
	mux.Handle("/admin/pages/delete", authMiddleware.RequireAuth(csrfMiddleware.RequireCSRF(http.HandlerFunc(h.DeletePage))))
	mux.Handle("/admin/book-admins/add", authMiddleware.RequireAuth(csrfMiddleware.RequireCSRF(http.HandlerFunc(h.AddBookAdmin))))
	mux.Handle("/admin/book-admins/remove", authMiddleware.RequireAuth(csrfMiddleware.RequireCSRF(http.HandlerFunc(h.RemoveBookAdmin))))
	mux.Handle("/admin/system-admins/add", authMiddleware.RequireAuth(csrfMiddleware.RequireCSRF(http.HandlerFunc(h.AddSystemAdmin))))
	mux.Handle("/admin/system-admins/remove", authMiddleware.RequireAuth(csrfMiddleware.RequireCSRF(http.HandlerFunc(h.RemoveSystemAdmin))))

	// Import routes (system admin only)
	mux.HandleFunc("/admin/import", h.ImportPage)
	mux.Handle("/admin/import-execute", csrfMiddleware.RequireCSRF(http.HandlerFunc(h.ImportFromGitHub)))

	// Book-specific admin routes (require book admin permission)
	mux.Handle("/editions", csrfMiddleware.RequireCSRF(http.HandlerFunc(h.CreateEdition)))
	mux.Handle("/items", csrfMiddleware.RequireCSRF(http.HandlerFunc(h.CreateItem)))
	mux.Handle("/items/update", csrfMiddleware.RequireCSRF(http.HandlerFunc(h.UpdateItem)))
	mux.Handle("/items/update-status", csrfMiddleware.RequireCSRF(http.HandlerFunc(h.UpdateItemStatus)))

	// Post routes (require authentication)
	mux.Handle("/posts", csrfMiddleware.RequireCSRF(http.HandlerFunc(h.CreatePost)))

	// Reaction routes (require authentication)
	mux.Handle("/reactions/add", authMiddleware.RequireAuth(csrfMiddleware.RequireCSRF(http.HandlerFunc(h.AddReaction))))
	mux.Handle("/reactions/remove", authMiddleware.RequireAuth(csrfMiddleware.RequireCSRF(http.HandlerFunc(h.RemoveReaction))))

	// API routes
	mux.HandleFunc("/api/books/", h.GetEditionsAPI)

	// Export routes
	mux.HandleFunc("/export/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/errata.json") {
			h.ExportErrataJSON(w, r)
		} else if strings.HasSuffix(r.URL.Path, "/errata.md") {
			h.ExportErrataMarkdown(w, r)
		} else {
			http.NotFound(w, r)
		}
	})

	// Book routes
	mux.HandleFunc("/b/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/b/")
		parts := strings.Split(path, "/")

		if len(parts) == 1 || (len(parts) == 2 && parts[1] == "") {
			// /b/{book_id} - now shows errata page directly
			h.BookErrata(w, r)
		} else if len(parts) == 2 && parts[1] == "errata" {
			// /b/{book_id}/errata - redirect to /b/{book_id} for consistency
			http.Redirect(w, r, "/b/"+parts[0], http.StatusMovedPermanently)
		} else if len(parts) >= 2 && parts[1] == "admin" {
			// /b/{book_id}/admin
			bookAdminHandler := authMiddleware.RequireBookAdmin(middleware.ExtractBookIDFromPath)(http.HandlerFunc(h.BookAdmin))
			bookAdminHandler.ServeHTTP(w, r)
		} else if len(parts) >= 3 && parts[1] == "p" {
			// /b/{book_id}/p/{page_label} - cross-edition page
			h.CrossEditionPage(w, r)
		} else if len(parts) >= 4 && parts[1] == "e" && parts[3] == "p" {
			// /b/{book_id}/e/{edition_id}/p/{page_label}
			h.PageDetail(w, r)
		} else if len(parts) >= 4 && parts[1] == "e" && parts[3] == "errata" {
			// /b/{book_id}/e/{edition_id}/errata
			h.EditionErrata(w, r)
		} else {
			http.NotFound(w, r)
		}
	})

	// Wrap the mux with middlewares
	handler := csrfMiddleware.WithCSRFToken(authMiddleware.WithUser(mux))

	// Start server
	log.Printf("Starting server on http://%s", *listen)
	if err := http.ListenAndServe(*listen, handler); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func loadTemplates() (*template.Template, error) {
	// Create custom function map
	funcMap := template.FuncMap{
		"markdown": renderMarkdown,
		"add": func(a, b int) int {
			return a + b
		},
		"sub": func(a, b int) int {
			return a - b
		},
		"csrf_token": func(r *http.Request) string {
			return middleware.GetCSRFTokenFromContext(r.Context())
		},
	}

	// Get all template files
	pattern := filepath.Join("internal", "templates", "*.html")
	templates, err := template.New("").Funcs(funcMap).ParseGlob(pattern)
	if err != nil {
		return nil, err
	}

	return templates, nil
}

// renderMarkdown converts Markdown (GFM) to HTML with proper handling of soft breaks and list continuations
func renderMarkdown(md string) template.HTML {
	if md == "" {
		return ""
	}

	// Preprocess: Mark list continuation lines with special markers
	md = markListContinuations(md)

	// Add trailing spaces for soft breaks in non-list-item lines
	md = addSoftBreaks(md)

	// Create parser with GFM extensions
	extensions := parser.CommonExtensions | parser.AutoHeadingIDs
	p := parser.NewWithExtensions(extensions)

	// Create HTML renderer
	htmlFlags := html.CommonFlags | html.HrefTargetBlank
	opts := html.RendererOptions{Flags: htmlFlags}
	renderer := html.NewRenderer(opts)

	// Convert markdown to HTML
	doc := p.Parse([]byte(md))
	htmlBytes := markdown.Render(doc, renderer)
	htmlStr := string(htmlBytes)

	// Post-process: Convert task list syntax to HTML checkboxes
	// Handle both <li>[ ] and <li><p>[ ] patterns
	uncheckedPattern := regexp.MustCompile(`<li>(<p>)?\[ \]\s*`)
	checkedPatternX := regexp.MustCompile(`<li>(<p>)?\[x\]\s*`)
	checkedPatternXCap := regexp.MustCompile(`<li>(<p>)?\[X\]\s*`)

	htmlStr = uncheckedPattern.ReplaceAllString(htmlStr, `<li class="task-list-item">$1<input type="checkbox" disabled> `)
	htmlStr = checkedPatternX.ReplaceAllString(htmlStr, `<li class="task-list-item">$1<input type="checkbox" checked disabled> `)
	htmlStr = checkedPatternXCap.ReplaceAllString(htmlStr, `<li class="task-list-item">$1<input type="checkbox" checked disabled> `)

	// Post-process: Convert continuation markers to div elements
	htmlStr = convertContinuationMarkers(htmlStr)

	return template.HTML(htmlStr)
}

// markListContinuations marks indented continuation lines in lists with special markers
func markListContinuations(md string) string {
	lines := strings.Split(md, "\n")
	result := make([]string, 0, len(lines))

	listItemPattern := regexp.MustCompile(`^[ ]{0,3}[-*+]\s`)
	continuationPattern := regexp.MustCompile(`^[ ]{2,}(\S.*)$`)
	codeBlockPattern := regexp.MustCompile("^```")

	inCodeBlock := false
	inList := false

	for _, line := range lines {
		// Track code blocks
		if codeBlockPattern.MatchString(strings.TrimSpace(line)) {
			inCodeBlock = !inCodeBlock
			result = append(result, line)
			inList = false
			continue
		}

		if inCodeBlock {
			result = append(result, line)
			continue
		}

		// Check if this is a list item
		if listItemPattern.MatchString(line) {
			result = append(result, line)
			inList = true
			continue
		}

		// Check if this is a continuation line (2+ spaces indented after a list item)
		if inList {
			if matches := continuationPattern.FindStringSubmatch(line); matches != nil {
				// Mark continuation line with special marker
				result = append(result, "::CONT::"+matches[1])
				continue
			}
		}

		// Empty line or other content
		if strings.TrimSpace(line) == "" {
			result = append(result, line)
			// Keep list context through empty lines
		} else {
			result = append(result, line)
			inList = false
		}
	}

	return strings.Join(result, "\n")
}

// addSoftBreaks adds trailing spaces for soft line breaks
func addSoftBreaks(md string) string {
	lines := strings.Split(md, "\n")
	result := make([]string, 0, len(lines))

	codeBlockPattern := regexp.MustCompile("^```")
	listItemPattern := regexp.MustCompile(`^[ ]{0,3}[-*+]\s`)
	markerPattern := regexp.MustCompile(`^::CONT::`)

	inCodeBlock := false

	for i, line := range lines {
		// Track code blocks
		if codeBlockPattern.MatchString(strings.TrimSpace(line)) {
			inCodeBlock = !inCodeBlock
			result = append(result, line)
			continue
		}

		if inCodeBlock {
			result = append(result, line)
			continue
		}

		// Don't modify empty lines
		if strings.TrimSpace(line) == "" {
			result = append(result, line)
			continue
		}

		// Don't modify list item lines
		if listItemPattern.MatchString(line) {
			result = append(result, line)
			continue
		}

		// Don't modify continuation marker lines
		if markerPattern.MatchString(line) {
			result = append(result, line)
			continue
		}

		// Don't add spaces if already has trailing spaces
		if strings.HasSuffix(line, "  ") {
			result = append(result, line)
			continue
		}

		// Add trailing spaces if next line exists and is not empty
		if i < len(lines)-1 && strings.TrimSpace(lines[i+1]) != "" {
			result = append(result, line+"  ")
		} else {
			result = append(result, line)
		}
	}

	return strings.Join(result, "\n")
}

// convertContinuationMarkers converts continuation markers to div elements
func convertContinuationMarkers(html string) string {
	// Extract continuation markers from <p> tags
	html = extractContinuationsFromParagraphs(html)

	// Group consecutive continuation markers into blocks
	lines := strings.Split(html, "\n")
	var result []string
	var continuationLines []string

	for _, line := range lines {
		if strings.Contains(line, `::CONT::`) {
			// Extract the content after ::CONT:: (stop at special markers)
			contPattern := regexp.MustCompile(`::CONT::(.*)$`)
			if matches := contPattern.FindStringSubmatch(line); matches != nil {
				content := matches[1]
				// Remove any closing tags that shouldn't be in the continuation line
				content = strings.ReplaceAll(content, `</li>`, ``)
				content = strings.ReplaceAll(content, `</p>`, ``)
				continuationLines = append(continuationLines, content)
			}
		} else {
			// Not a continuation line - flush any accumulated continuation lines
			if len(continuationLines) > 0 {
				result = append(result, `<div class="task-continuation-block">`)
				for _, cont := range continuationLines {
					result = append(result, `<div class="task-continuation-line">`+cont+`</div>`)
				}
				result = append(result, `</div>`)
				continuationLines = nil
			}
			result = append(result, line)
		}
	}

	// Flush any remaining continuation lines
	if len(continuationLines) > 0 {
		result = append(result, `<div class="task-continuation-block">`)
		for _, cont := range continuationLines {
			result = append(result, `<div class="task-continuation-line">`+cont+`</div>`)
		}
		result = append(result, `</div>`)
	}

	return strings.Join(result, "\n")
}

// extractContinuationsFromParagraphs extracts continuation markers from inside <p> tags
func extractContinuationsFromParagraphs(html string) string {
	// Pattern: <p>text with ::CONT:: markers</p>
	// We need to close <p> before ::CONT:: and not reopen it
	lines := strings.Split(html, "\n")
	var result []string

	for _, line := range lines {
		if strings.Contains(line, `<p>`) && strings.Contains(line, `::CONT::`) {
			// Split at first ::CONT::
			idx := strings.Index(line, `::CONT::`)
			before := line[:idx]
			after := line[idx:]

			// Close any open <p> tag in before
			if strings.Contains(before, `<p>`) && !strings.Contains(before, `</p>`) {
				before = before + `</p>`
			}

			result = append(result, before)
			result = append(result, after)
		} else {
			result = append(result, line)
		}
	}

	return strings.Join(result, "\n")
}
