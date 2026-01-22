package model

import (
	"strings"
	"time"
)

// Book represents a book
type Book struct {
	ID              string
	Title           string
	Author          *string
	PublisherURL    *string
	ISBN            *string
	Description     *string
	CoverImagePath  *string
	SlackWebhookURL *string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Edition represents a specific edition/printing of a book
type Edition struct {
	ID            string    `json:"id"`
	BookID        string    `json:"book_id"`
	Label         string    `json:"label"`
	EditionOrder  int       `json:"edition_order"`
	PageCountHint *int      `json:"page_count_hint,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Page represents a page in a specific edition
type Page struct {
	BookID    string
	EditionID string
	PageNorm  string
	PageLabel string
	PageSort  *int
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Item represents a page item (erratum or reference)
type Item struct {
	ID                  string
	BookID              string
	EditionID           string
	PageNorm            string
	ItemType            string // "erratum" or "reference"
	Body                string  // Used for reference items
	Location            *string // Used for erratum items (required for erratum)
	Correction          *string // Used for erratum items (optional)
	Note                *string // Used for erratum items (optional)
	IsFixed             bool
	FixedFromEditionID  *string
	CreatedBy           *string
	UpdatedBy           *string
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// Post represents a comment/discussion on a page or item
type Post struct {
	ID        string
	BookID    string
	EditionID string
	PageNorm  string
	ItemID    *string
	Body      string
	CreatedBy *string
	CreatedAt time.Time
}

// Link represents an external link attached to an item or page
type Link struct {
	ID         string
	TargetType string // "item" or "page"
	TargetID   string
	URL        string
	Label      *string
	CreatedBy  *string
	CreatedAt  time.Time
}

// PageItem is the external display format combining erratum/reference with edition info
type PageItem struct {
	Item
	PageLabel        string // Display label for the page (from pages table)
	FixedFromEdition *Edition
	Creator          *User  // The user who created this item
	Links            []Link
	Posts            []Post
	Reactions        []ReactionWithUser // Reactions to this item
}

// CombinedBody returns the combined markdown body for erratum items (checkbox format)
func (p *PageItem) CombinedBody() string {
	if p.ItemType != "erratum" {
		return ""
	}

	var parts []string
	checkbox := "- [ ] "
	if p.IsFixed {
		checkbox = "- [x] "
	}

	// Add location (or empty if nil)
	locationText := ""
	if p.Location != nil {
		locationText = *p.Location
	}
	parts = append(parts, checkbox+locationText)

	if p.Correction != nil && *p.Correction != "" {
		// Add correction with 2-space indentation for each line
		correctionLines := splitLines(*p.Correction)
		for _, line := range correctionLines {
			parts = append(parts, "  "+line)
		}
	}

	if p.Note != nil && *p.Note != "" {
		// Add note with 2-space indentation for each line
		noteLines := splitLines(*p.Note)
		for _, line := range noteLines {
			parts = append(parts, "  "+line)
		}
	}

	return joinLines(parts)
}

// Helper functions
func splitLines(s string) []string {
	// Split by \n but preserve empty lines
	lines := make([]string, 0)
	current := ""
	for _, r := range s {
		if r == '\n' {
			lines = append(lines, current)
			current = ""
		} else if r != '\r' {
			current += string(r)
		}
	}
	if current != "" || len(lines) == 0 {
		lines = append(lines, current)
	}
	return lines
}

func joinLines(lines []string) string {
	result := ""
	for i, line := range lines {
		if i > 0 {
			result += "\n"
		}
		result += line
	}
	return result
}

// PagePost is the display format for posts with creator information
type PagePost struct {
	Post
	Creator   *User              // The user who created this post
	Reactions []ReactionWithUser // Reactions to this post
}

// User represents a GitHub user
type User struct {
	GitHubID        string
	GitHubUsername  string
	GitHubName      *string
	GitHubAvatarURL *string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// BookAdmin represents an administrator for a specific book
type BookAdmin struct {
	BookID    string
	GitHubID  string
	CreatedAt time.Time
}

// Reaction represents a user's reaction to an item or post
type Reaction struct {
	ID           string
	TargetType   string // "item" or "post"
	TargetID     string
	UserGitHubID string
	ReactionType string // "plus_one", "minus_one", "under_review", "not_an_erratum"
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// ReactionWithUser is the display format for reactions with user information
type ReactionWithUser struct {
	Reaction
	User *User
}

// PageSummary represents a summary of items on a page for the errata list
type PageSummary struct {
	EditionID       string
	PageNorm        string
	PageLabel       string
	PageSort        int
	HasErratum      bool
	HasPost         bool
	ErratumLocation string // Location of the first erratum if exists
	ErratumBody     string // Body of the first reference if exists (for backward compat)
	PostCount       int
	ErratumCount    int
	CreatedAt       time.Time
}

// PageWithErrata represents a page with all its errata for the errata list
type PageWithErrata struct {
	EditionID  string
	PageNorm   string
	PageLabel  string
	PageSort   int
	Errata     []ErratumSummary
	References []ReferenceSummary
	PostCount  int
	CreatedAt  time.Time
}

// ErratumSummary represents a summary of an erratum for the errata list
type ErratumSummary struct {
	ID               string
	Location         string
	Correction       *string
	Note             *string
	IsFixed          bool
	FixedFromEdition *Edition
	CreatedAt        time.Time
}

// ReferenceSummary represents a summary of a reference for the errata list
type ReferenceSummary struct {
	ID        string
	Body      string
	CreatedAt time.Time
}

// Digest returns a short plain text digest of the reference body
func (r *ReferenceSummary) Digest() string {
	body := r.Body
	// Remove markdown formatting and normalize whitespace
	body = strings.ReplaceAll(body, "\n", " ")
	body = strings.ReplaceAll(body, "  ", " ")
	body = strings.TrimSpace(body)
	// Truncate if too long (character-safe)
	return truncateString(body, 80)
}

// Digest returns a short plain text digest of the erratum content (correction + note)
func (e *ErratumSummary) Digest() string {
	var parts []string

	// Add correction if present
	if e.Correction != nil && *e.Correction != "" {
		correction := *e.Correction
		// Remove markdown formatting and normalize whitespace
		correction = strings.ReplaceAll(correction, "\n", " ")
		correction = strings.ReplaceAll(correction, "  ", " ")
		correction = strings.TrimSpace(correction)
		// Truncate if too long (character-safe)
		correction = truncateString(correction, 80)
		parts = append(parts, correction)
	}

	// Add note if present
	if e.Note != nil && *e.Note != "" {
		note := *e.Note
		// Remove markdown formatting and normalize whitespace
		note = strings.ReplaceAll(note, "\n", " ")
		note = strings.ReplaceAll(note, "  ", " ")
		note = strings.TrimSpace(note)
		// Truncate if too long (character-safe)
		note = truncateString(note, 80)
		parts = append(parts, note)
	}

	if len(parts) == 0 {
		return ""
	}

	// Join with " / "
	return strings.Join(parts, " / ")
}

// truncateString truncates a string to maxLen characters (not bytes) safely
func truncateString(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen-3]) + "..."
}
