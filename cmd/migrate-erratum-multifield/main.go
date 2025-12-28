package main

import (
	"database/sql"
	"flag"
	"log"
	"regexp"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
	_ "github.com/mattn/go-sqlite3"
)

type ErrataItem struct {
	ID                 string
	BookID             string
	EditionID          string
	PageNorm           string
	Body               string
	FixedFromEditionID sql.NullString
	CreatedBy          sql.NullString
	UpdatedBy          sql.NullString
	CreatedAt          string
	UpdatedAt          string
}

type ParsedCheckbox struct {
	Location   string
	Correction string
	Note       string
	IsFixed    bool
}

func main() {
	dbPath := flag.String("db", "./seigo.db", "Path to SQLite database file")
	dryRun := flag.Bool("dry-run", false, "Print changes without applying them")
	flag.Parse()

	db, err := sql.Open("sqlite3", *dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	log.Printf("Database opened at %s", *dbPath)
	if *dryRun {
		log.Printf("DRY RUN MODE - No changes will be made")
	}

	// Get all erratum items
	rows, err := db.Query(`
		SELECT id, book_id, edition_id, page_norm, body, fixed_from_edition_id,
		       created_by, updated_by, created_at, updated_at
		FROM items
		WHERE item_type = 'erratum'
	`)
	if err != nil {
		log.Fatalf("Failed to query items: %v", err)
	}
	defer rows.Close()

	var items []ErrataItem
	for rows.Next() {
		var item ErrataItem
		if err := rows.Scan(&item.ID, &item.BookID, &item.EditionID, &item.PageNorm,
			&item.Body, &item.FixedFromEditionID, &item.CreatedBy, &item.UpdatedBy,
			&item.CreatedAt, &item.UpdatedAt); err != nil {
			log.Fatalf("Failed to scan item: %v", err)
		}
		items = append(items, item)
	}

	log.Printf("Found %d erratum items to migrate", len(items))

	updated := 0
	inserted := 0
	skipped := 0

	for _, item := range items {
		checkboxes := parseCheckboxes(item.Body)

		if len(checkboxes) == 0 {
			// No checkboxes - move entire body to location
			// Skip if body is empty
			if strings.TrimSpace(item.Body) == "" {
				log.Printf("Item %s: Empty body, skipping", item.ID)
				skipped++
				continue
			}
			log.Printf("Item %s: No checkboxes found, moving body to location", item.ID)
			if !*dryRun {
				_, err := db.Exec(`
					UPDATE items
					SET location = ?, correction = ?, note = ?, updated_at = ?
					WHERE id = ?
				`, item.Body, "", "", time.Now().UTC().Format(time.RFC3339), item.ID)
				if err != nil {
					log.Printf("Failed to update item %s: %v", item.ID, err)
					continue
				}
			}
			updated++
			continue
		}

		log.Printf("Item %s: Found %d checkboxes", item.ID, len(checkboxes))

		// First checkbox: update existing record
		first := checkboxes[0]
		// Skip if location is empty
		if strings.TrimSpace(first.Location) == "" {
			log.Printf("Item %s: First checkbox has empty location, skipping", item.ID)
			skipped++
			continue
		}
		if !*dryRun {
			isFixed := 0
			if first.IsFixed {
				isFixed = 1
			}
			_, err := db.Exec(`
				UPDATE items
				SET location = ?, correction = ?, note = ?, is_fixed = ?, updated_at = ?
				WHERE id = ?
			`, first.Location, first.Correction, first.Note, isFixed,
				time.Now().UTC().Format(time.RFC3339), item.ID)
			if err != nil {
				log.Printf("Failed to update first checkbox for item %s: %v", item.ID, err)
				continue
			}
		}
		updated++

		// Subsequent checkboxes: create new records
		for i := 1; i < len(checkboxes); i++ {
			cb := checkboxes[i]
			// Skip if location is empty
			if strings.TrimSpace(cb.Location) == "" {
				log.Printf("Item %s: Checkbox %d has empty location, skipping", item.ID, i)
				continue
			}
			newID := ulid.Make().String()
			now := time.Now().UTC().Format(time.RFC3339)

			if !*dryRun {
				isFixed := 0
				if cb.IsFixed {
					isFixed = 1
				}
				_, err := db.Exec(`
					INSERT INTO items (id, book_id, edition_id, page_norm, item_type,
					                   body, location, correction, note,
					                   is_fixed, fixed_from_edition_id,
					                   created_by, updated_by, created_at, updated_at)
					VALUES (?, ?, ?, ?, 'erratum', '', ?, ?, ?, ?, ?, ?, ?, ?, ?)
				`, newID, item.BookID, item.EditionID, item.PageNorm,
					cb.Location, cb.Correction, cb.Note, isFixed,
					item.FixedFromEditionID, item.CreatedBy, item.UpdatedBy, now, now)
				if err != nil {
					log.Printf("Failed to insert checkbox %d for item %s: %v", i, item.ID, err)
					continue
				}
			}
			inserted++
		}
	}

	log.Printf("Migration complete:")
	log.Printf("  Updated: %d items", updated)
	log.Printf("  Inserted: %d new items", inserted)
	log.Printf("  Skipped: %d items", skipped)
}

// parseCheckboxes parses markdown checkboxes from the body
func parseCheckboxes(body string) []ParsedCheckbox {
	lines := strings.Split(body, "\n")
	var checkboxes []ParsedCheckbox
	var currentCheckbox *ParsedCheckbox
	var correctionLines []string
	var noteLines []string
	inCorrection := false

	checkboxPattern := regexp.MustCompile(`^-\s+\[([ x])\]\s+(.*)$`)

	for _, line := range lines {
		// Check if this is a checkbox line
		if match := checkboxPattern.FindStringSubmatch(line); match != nil {
			// Save previous checkbox if exists
			if currentCheckbox != nil {
				currentCheckbox.Correction = strings.TrimSpace(strings.Join(correctionLines, "\n"))
				currentCheckbox.Note = strings.TrimSpace(strings.Join(noteLines, "\n"))
				checkboxes = append(checkboxes, *currentCheckbox)
			}

			// Start new checkbox
			isFixed := match[1] == "x"
			location := strings.TrimSpace(match[2])
			currentCheckbox = &ParsedCheckbox{
				Location: location,
				IsFixed:  isFixed,
			}
			correctionLines = []string{}
			noteLines = []string{}
			inCorrection = false
			continue
		}

		// If we're processing a checkbox, handle indented lines
		if currentCheckbox != nil {
			// Check if line is indented (2+ spaces)
			if strings.HasPrefix(line, "  ") {
				trimmed := strings.TrimLeft(line, " ")

				// Check if this is a correction line
				if isCorrectionLine(trimmed) {
					correctionLines = append(correctionLines, line)
					inCorrection = true
				} else if inCorrection {
					// If we're in a correction block, keep adding lines to it
					// This handles nested content under 誤: and 正:
					correctionLines = append(correctionLines, line)
				} else {
					// Otherwise, it's a note line
					noteLines = append(noteLines, line)
				}
			} else if strings.TrimSpace(line) == "" {
				// Empty line - preserve structure
				if inCorrection {
					correctionLines = append(correctionLines, line)
				} else {
					noteLines = append(noteLines, line)
				}
			}
		}
	}

	// Save last checkbox
	if currentCheckbox != nil {
		currentCheckbox.Correction = strings.TrimSpace(strings.Join(correctionLines, "\n"))
		currentCheckbox.Note = strings.TrimSpace(strings.Join(noteLines, "\n"))
		checkboxes = append(checkboxes, *currentCheckbox)
	}

	return checkboxes
}

// isCorrectionLine checks if a line is part of the correction block
func isCorrectionLine(line string) bool {
	// Remove leading whitespace for pattern matching
	trimmed := strings.TrimLeft(line, " ")

	patterns := []string{
		`^\*\*誤\*\*[:：]`,  // **誤**: or **誤**：
		`^誤[:：]`,          // 誤: or 誤：
		`^\*\*正\*\*[:：]`,  // **正**: or **正**：
		`^正[:：]`,          // 正: or 正：
		`^↓`,               // ↓
	}

	for _, pattern := range patterns {
		matched, _ := regexp.MatchString(pattern, trimmed)
		if matched {
			return true
		}
	}

	return false
}
