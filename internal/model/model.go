package model

import "time"

// Book represents a book
type Book struct {
	ID             string
	Title          string
	Author         *string
	PublisherURL   *string
	ISBN           *string
	Description    *string
	CoverImagePath *string
	CreatedAt      time.Time
	UpdatedAt      time.Time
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
