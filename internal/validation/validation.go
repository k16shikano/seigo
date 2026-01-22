package validation

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Field length limits
const (
	MaxBookID           = 100
	MaxBookTitle        = 200
	MaxAuthor           = 100
	MaxISBN             = 20
	MaxDescription      = 1000
	MaxErrataLocation   = 500
	MaxErrataCorrection = 2000
	MaxErrataNote       = 1000
	MaxPostBody         = 5000
	MaxItemBody         = 5000
	MaxEditionLabel     = 100
)

var (
	// Alphanumeric with hyphens and underscores for book IDs
	bookIDPattern = regexp.MustCompile(`^[a-zA-Z0-9\-_]+$`)

	// ISBN-10 or ISBN-13 format
	isbnPattern = regexp.MustCompile(`^(978|979)?[0-9\-]{9,13}[0-9X]$`)
)

// ValidateBookID validates book ID format and length
func ValidateBookID(id string) error {
	if len(id) == 0 {
		return errors.New("book ID is required")
	}
	if utf8.RuneCountInString(id) > MaxBookID {
		return fmt.Errorf("book ID exceeds maximum length of %d", MaxBookID)
	}
	if !bookIDPattern.MatchString(id) {
		return errors.New("book ID must contain only letters, numbers, hyphens, and underscores")
	}
	return nil
}

// ValidateText validates text length
func ValidateText(text string, fieldName string, maxLen int) error {
	if utf8.RuneCountInString(text) > maxLen {
		return fmt.Errorf("%s exceeds maximum length of %d characters", fieldName, maxLen)
	}
	return nil
}

// ValidateURL validates URL format
func ValidateURL(urlStr string) error {
	if urlStr == "" {
		return nil // Optional field
	}
	u, err := url.Parse(urlStr)
	if err != nil {
		return errors.New("invalid URL format")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("URL must use http or https scheme")
	}
	return nil
}

// ValidateISBN validates ISBN format
func ValidateISBN(isbn string) error {
	if isbn == "" {
		return nil // Optional field
	}
	// Remove spaces and hyphens for validation
	cleaned := strings.ReplaceAll(isbn, "-", "")
	cleaned = strings.ReplaceAll(cleaned, " ", "")

	if !isbnPattern.MatchString(cleaned) {
		return errors.New("invalid ISBN format")
	}
	return nil
}

// SanitizeMarkdown removes potentially dangerous content from markdown
func SanitizeMarkdown(md string) string {
	// Remove <script> tags
	scriptPattern := regexp.MustCompile(`(?i)<script[^>]*>.*?</script>`)
	md = scriptPattern.ReplaceAllString(md, "")

	// Remove javascript: URLs
	jsPattern := regexp.MustCompile(`(?i)javascript:`)
	md = jsPattern.ReplaceAllString(md, "")

	// Remove data: URLs (except images)
	dataPattern := regexp.MustCompile(`(?i)data:(?!image/)`)
	md = dataPattern.ReplaceAllString(md, "")

	return md
}
