package page

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var multiSpaceRegex = regexp.MustCompile(`\s+`)

// NormalizePageLabel normalizes a page label for consistent lookup across editions
func NormalizePageLabel(label string) string {
	// Trim whitespace
	s := strings.TrimSpace(label)

	// Convert full-width characters to half-width
	s = fullWidthToHalfWidth(s)

	// Normalize hyphens and dashes to standard hyphen
	s = normalizeHyphens(s)

	// Remove all spaces, hyphens, and dots for consistent matching
	// This ensures "a-1", "a 1", "a.1", "A-1", "Ａー１" all become "a1"
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "-", "")
	s = strings.ReplaceAll(s, ".", "")

	// Convert to lowercase for case-insensitive matching
	s = strings.ToLower(s)

	// Check if it's only digits (after removing leading zeros)
	if isOnlyDigits(s) {
		return removeLeadingZeros(s)
	}

	return s
}

// fullWidthToHalfWidth converts full-width characters to half-width
func fullWidthToHalfWidth(s string) string {
	var result strings.Builder
	for _, r := range s {
		// Full-width ASCII variants (0xFF01-0xFF5E) to half-width
		if r >= 0xFF01 && r <= 0xFF5E {
			result.WriteRune(r - 0xFEE0)
		} else {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// normalizeHyphens converts various hyphen and dash characters to standard hyphen
func normalizeHyphens(s string) string {
	// Replace various dash/hyphen characters with standard hyphen-minus
	replacements := []rune{
		'－', // Full-width hyphen-minus (U+FF0D)
		'ー', // Katakana-hiragana prolonged sound mark (U+30FC)
		'―', // Horizontal bar (U+2015)
		'—', // Em dash (U+2014)
		'–', // En dash (U+2013)
	}

	for _, old := range replacements {
		s = strings.ReplaceAll(s, string(old), "-")
	}
	return s
}

func isOnlyDigits(s string) bool {
	if len(s) == 0 {
		return false
	}
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func removeLeadingZeros(s string) string {
	// Convert to int and back to remove leading zeros
	// "0012" -> 12 -> "12"
	// "0" -> 0 -> "0"
	n, err := strconv.Atoi(s)
	if err != nil {
		return s
	}
	return strconv.Itoa(n)
}

// CalculatePageSort calculates a sort order value for a page label
// Order: Roman numerals < Arabic numerals < Other (alphabetical with numeric parts sorted numerically)
func CalculatePageSort(label string) int {
	normalized := NormalizePageLabel(label)

	// Try to parse as Roman numeral (lowercase after normalization)
	if romanValue, ok := parseRomanNumeral(normalized); ok {
		// Roman numerals: 0-999999
		return romanValue
	}

	// Try to parse as pure Arabic numeral
	if num, err := strconv.Atoi(normalized); err == nil {
		// Arabic numerals: 1000000-1999999
		return 1000000 + num
	}

	// Other formats: extract prefix and numeric part
	// e.g., "p5" -> prefix="p", num=5; "p12" -> prefix="p", num=12
	prefix, num, suffix := extractPrefixNumberSuffix(normalized)

	if num >= 0 {
		// Has numeric part: sort by prefix (alphabetically), then number (numerically), then suffix
		prefixCode := stringToCode(prefix, 3)  // Use first 3 chars of prefix
		suffixCode := stringToCode(suffix, 2)  // Use first 2 chars of suffix
		// Range: 2000000 + (prefix code * 1000000) + (number * 100) + suffix code
		// This keeps same prefix together and sorts by number within that group
		return 2000000 + (prefixCode%1000)*1000000 + (num%10000)*100 + (suffixCode%100)
	}

	// No numeric part: use hash for consistent ordering
	hashValue := 0
	for i, r := range normalized {
		if i >= 4 {
			break
		}
		hashValue = hashValue*256 + int(r)
	}
	return 200000000 + (hashValue % 100000000)
}

// extractPrefixNumberSuffix splits a string into prefix, number, and suffix
// e.g., "p5a" -> ("p", 5, "a"), "abc" -> ("abc", -1, ""), "123" -> ("", 123, "")
func extractPrefixNumberSuffix(s string) (string, int, string) {
	if s == "" {
		return "", -1, ""
	}

	// Find first digit
	firstDigit := -1
	for i, r := range s {
		if unicode.IsDigit(r) {
			firstDigit = i
			break
		}
	}

	if firstDigit == -1 {
		// No digits
		return s, -1, ""
	}

	prefix := s[:firstDigit]

	// Find last consecutive digit
	lastDigit := firstDigit
	for i := firstDigit + 1; i < len(s); i++ {
		if unicode.IsDigit(rune(s[i])) {
			lastDigit = i
		} else {
			break
		}
	}

	numStr := s[firstDigit : lastDigit+1]
	suffix := ""
	if lastDigit+1 < len(s) {
		suffix = s[lastDigit+1:]
	}

	num, err := strconv.Atoi(numStr)
	if err != nil {
		return s, -1, ""
	}

	return prefix, num, suffix
}

// stringToCode converts a string to a numeric code for sorting
func stringToCode(s string, maxChars int) int {
	code := 0
	for i, r := range s {
		if i >= maxChars {
			break
		}
		code = code*128 + int(r)
	}
	return code
}

// parseRomanNumeral converts a Roman numeral string to an integer
// Returns (value, true) if valid Roman numeral, (0, false) otherwise
func parseRomanNumeral(s string) (int, bool) {
	if s == "" {
		return 0, false
	}

	romanMap := map[rune]int{
		'i': 1,
		'v': 5,
		'x': 10,
		'l': 50,
		'c': 100,
		'd': 500,
		'm': 1000,
	}

	// Check if all characters are valid Roman numeral characters
	for _, r := range s {
		if _, ok := romanMap[r]; !ok {
			return 0, false
		}
	}

	// Convert Roman numeral to integer
	total := 0
	prevValue := 0

	for i := len(s) - 1; i >= 0; i-- {
		r := rune(s[i])
		value := romanMap[r]

		if value < prevValue {
			total -= value
		} else {
			total += value
		}
		prevValue = value
	}

	// Validate that the result is reasonable (1-3999 for standard Roman numerals)
	if total < 1 || total > 3999 {
		return 0, false
	}

	return total, true
}
