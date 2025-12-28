package page

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var (
	// Valid page label patterns
	pagePatternDigits       = regexp.MustCompile(`^[0-9０-９]+$`)
	pagePatternRoman        = regexp.MustCompile(`^(?i)(i|ii|iii|iv|v|vi|vii|viii|ix|x|xi|xii|xiii|xiv|xv|xvi|xvii|xviii|xix|xx|xxi|xxii|xxiii|xxiv|xxv|xxx|xl|l|lx|lxx|lxxx|xc|c)$`)
	pagePatternWithSection  = regexp.MustCompile(`^[a-zA-ZａｰｚＡ-Ｚ0-9０-９]+[\s\-－ー−–—―]+[a-zA-ZａｰｚＡ-Ｚ0-9０-９]+$`)
	pagePatternAppendix     = regexp.MustCompile(`^(?i)appendix[\s\-－ー−–—―]?[a-zA-Zａｰｚ]?[0-9０-９]*$`)
	pagePatternWithPrefix   = regexp.MustCompile(`^(?i)(p|fig|figure|table|tbl|ch|chapter)\.?[\s\-－ー−–—―]?[0-9０-９]+[a-zA-Zａｰｚ]?$`)
	pagePatternAlphaNumeric = regexp.MustCompile(`^[a-zA-Zａｰｚ][0-9０-９]+$`)
)

// ValidatePageLabel validates if a page label is in an acceptable format
// Returns error message if invalid, empty string if valid
func ValidatePageLabel(label string, maxPage int) string {
	// Trim whitespace
	label = strings.TrimSpace(label)

	// Check length
	if len(label) == 0 {
		return "ページ番号を入力してください"
	}
	if len(label) > 30 {
		return "ページ番号は30文字以内で入力してください"
	}

	// Check for valid characters only (alphanumeric, spaces, hyphens, dots, commas)
	if !isValidCharacters(label) {
		return "ページ番号に使用できない文字が含まれています"
	}

	// Normalize to half-width for pattern matching
	normalized := fullWidthToHalfWidth(label)

	// If it's all digits, validate the number
	if isAllDigits(label) {
		// Use normalized version for parsing
		num, err := strconv.Atoi(normalized)
		if err != nil {
			return "数値が大きすぎます"
		}
		if num <= 0 {
			return "ページ番号は1以上である必要があります"
		}
		if maxPage > 0 && num > maxPage {
			return "ページ番号がページ数を超えています（最大: " + strconv.Itoa(maxPage) + "）"
		}
		return ""
	}

	// Check against common page label patterns (using normalized version)
	if pagePatternRoman.MatchString(normalized) {
		return ""
	}
	if pagePatternWithSection.MatchString(normalized) {
		return ""
	}
	if pagePatternAppendix.MatchString(normalized) {
		return ""
	}
	if pagePatternWithPrefix.MatchString(normalized) {
		return ""
	}
	if pagePatternAlphaNumeric.MatchString(normalized) {
		return ""
	}

	// If none of the patterns match, it's likely invalid
	return "ページ番号の形式が不正です（例: 12, i, ii, a-1, appendix-a）"
}

// isValidCharacters checks if the string contains only valid characters for page labels
func isValidCharacters(s string) bool {
	for _, r := range s {
		// Allow:
		// - ASCII letters and digits
		// - Full-width letters and digits
		// - Spaces
		// - Hyphens and dashes
		// - Dots and commas
		if !(unicode.IsLetter(r) || unicode.IsDigit(r) ||
			r == ' ' || r == '-' || r == '.' || r == ',' ||
			r == '－' || r == 'ー' || r == '―' || r == '—' || r == '–') {
			return false
		}
	}
	return true
}

// isAllDigits checks if the string contains only ASCII or full-width digits
func isAllDigits(s string) bool {
	if len(s) == 0 {
		return false
	}
	// Convert full-width to half-width first
	s = fullWidthToHalfWidth(s)
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
