package db

import (
	"database/sql"
	"fmt"
	"seigo/internal/model"
	"seigo/internal/page"
	"time"

	"github.com/oklog/ulid/v2"
)

// GetBook retrieves a book by ID
func (db *DB) GetBook(id string) (*model.Book, error) {
	var book model.Book
	var createdAt, updatedAt string
	var author, publisherURL, isbn, description, coverImagePath, slackWebhookURL sql.NullString

	err := db.QueryRow(`
		SELECT id, title, author, publisher_url, isbn, description, cover_image_path, slack_webhook_url, created_at, updated_at
		FROM books
		WHERE id = ?
	`, id).Scan(&book.ID, &book.Title, &author, &publisherURL, &isbn, &description, &coverImagePath, &slackWebhookURL, &createdAt, &updatedAt)

	if err != nil {
		return nil, err
	}

	if author.Valid {
		book.Author = &author.String
	}
	if publisherURL.Valid {
		book.PublisherURL = &publisherURL.String
	}
	if isbn.Valid {
		book.ISBN = &isbn.String
	}
	if description.Valid {
		book.Description = &description.String
	}
	if coverImagePath.Valid {
		book.CoverImagePath = &coverImagePath.String
	}
	if slackWebhookURL.Valid {
		book.SlackWebhookURL = &slackWebhookURL.String
	}

	book.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	book.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)

	return &book, nil
}

// GetAllBooks retrieves all books
func (db *DB) GetAllBooks() ([]model.Book, error) {
	return db.GetBooksWithFilter("", "updated_desc")
}

// GetBooksWithFilter retrieves books with optional search and sorting
// sortBy options: "updated_desc" (default), "updated_asc", "title_asc", "title_desc", "created_desc", "created_asc"
func (db *DB) GetBooksWithFilter(search string, sortBy string) ([]model.Book, error) {
	query := `
		SELECT id, title, author, publisher_url, isbn, description, cover_image_path, slack_webhook_url, created_at, updated_at
		FROM books
		WHERE 1=1
	`

	var args []interface{}

	// Add search filter if provided
	if search != "" {
		query += ` AND (title LIKE ? OR id LIKE ? OR author LIKE ?)`
		searchPattern := "%" + search + "%"
		args = append(args, searchPattern, searchPattern, searchPattern)
	}

	// Add sorting
	switch sortBy {
	case "title_asc":
		query += ` ORDER BY title ASC`
	case "title_desc":
		query += ` ORDER BY title DESC`
	case "created_asc":
		query += ` ORDER BY created_at ASC`
	case "created_desc":
		query += ` ORDER BY created_at DESC`
	case "updated_asc":
		query += ` ORDER BY updated_at ASC`
	default: // "updated_desc" is default
		query += ` ORDER BY updated_at DESC`
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []model.Book
	for rows.Next() {
		var book model.Book
		var createdAt, updatedAt string
		var author, publisherURL, isbn, description, coverImagePath, slackWebhookURL sql.NullString

		if err := rows.Scan(&book.ID, &book.Title, &author, &publisherURL, &isbn, &description, &coverImagePath, &slackWebhookURL, &createdAt, &updatedAt); err != nil {
			return nil, err
		}

		if author.Valid {
			book.Author = &author.String
		}
		if publisherURL.Valid {
			book.PublisherURL = &publisherURL.String
		}
		if isbn.Valid {
			book.ISBN = &isbn.String
		}
		if description.Valid {
			book.Description = &description.String
		}
		if coverImagePath.Valid {
			book.CoverImagePath = &coverImagePath.String
		}
		if slackWebhookURL.Valid {
			book.SlackWebhookURL = &slackWebhookURL.String
		}

		book.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		book.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
		books = append(books, book)
	}

	return books, rows.Err()
}

// CreateBook creates a new book
func (db *DB) CreateBook(id, title string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := db.Exec(`
		INSERT INTO books (id, title, created_at, updated_at)
		VALUES (?, ?, ?, ?)
	`, id, title, now, now)
	return err
}

// GetEditionsByBook retrieves all editions for a book
func (db *DB) GetEditionsByBook(bookID string) ([]model.Edition, error) {
	rows, err := db.Query(`
		SELECT id, book_id, label, edition_order, page_count_hint, created_at, updated_at
		FROM editions
		WHERE book_id = ?
		ORDER BY edition_order ASC
	`, bookID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var editions []model.Edition
	for rows.Next() {
		var edition model.Edition
		var createdAt, updatedAt string
		var pageCountHint sql.NullInt64

		if err := rows.Scan(&edition.ID, &edition.BookID, &edition.Label,
			&edition.EditionOrder, &pageCountHint, &createdAt, &updatedAt); err != nil {
			return nil, err
		}

		if pageCountHint.Valid {
			hint := int(pageCountHint.Int64)
			edition.PageCountHint = &hint
		}

		edition.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		edition.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)
		editions = append(editions, edition)
	}

	return editions, rows.Err()
}

// GetEdition retrieves an edition by ID
func (db *DB) GetEdition(bookID, id string) (*model.Edition, error) {
	var edition model.Edition
	var createdAt, updatedAt string
	var pageCountHint sql.NullInt64

	err := db.QueryRow(`
		SELECT id, book_id, label, edition_order, page_count_hint, created_at, updated_at
		FROM editions
		WHERE book_id = ? AND id = ?
	`, bookID, id).Scan(&edition.ID, &edition.BookID, &edition.Label,
		&edition.EditionOrder, &pageCountHint, &createdAt, &updatedAt)

	if err != nil {
		return nil, err
	}

	if pageCountHint.Valid {
		hint := int(pageCountHint.Int64)
		edition.PageCountHint = &hint
	}

	edition.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	edition.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)

	return &edition, nil
}

// CreateEdition creates a new edition
func (db *DB) CreateEdition(id, bookID, label string, editionOrder int, pageCountHint *int) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := db.Exec(`
		INSERT INTO editions (id, book_id, label, edition_order, page_count_hint, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, id, bookID, label, editionOrder, pageCountHint, now, now)
	return err
}

// UpsertPage creates or updates a page
func (db *DB) UpsertPage(editionID, pageLabel string, pageSort *int) (string, error) {
	pageNorm := page.NormalizePageLabel(pageLabel)
	now := time.Now().UTC().Format(time.RFC3339)

	// Get book_id from edition (for new schema with composite keys)
	var bookID string
	err := db.QueryRow("SELECT book_id FROM editions WHERE id = ?", editionID).Scan(&bookID)
	if err != nil {
		return "", fmt.Errorf("failed to get book_id for edition %s: %w", editionID, err)
	}

	// Calculate page_sort automatically if not provided
	var sortValue int
	if pageSort != nil {
		sortValue = *pageSort
	} else {
		sortValue = page.CalculatePageSort(pageLabel)
	}

	_, err = db.Exec(`
		INSERT INTO pages (book_id, edition_id, page_norm, page_label, page_sort, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(book_id, edition_id, page_norm) DO UPDATE SET
			page_label = excluded.page_label,
			page_sort = excluded.page_sort,
			updated_at = excluded.updated_at
	`, bookID, editionID, pageNorm, pageLabel, sortValue, now, now)

	return pageNorm, err
}

// GetPageItems retrieves all items for a specific page
func (db *DB) GetPageItems(bookID, editionID, pageNorm string) ([]model.PageItem, error) {
	rows, err := db.Query(`
		SELECT i.id, i.book_id, i.edition_id, i.page_norm, i.item_type, i.body,
		       i.location, i.correction, i.note,
		       i.is_fixed, i.fixed_from_edition_id, i.created_by, i.updated_by,
		       i.created_at, i.updated_at,
		       u.github_id, u.github_username, u.github_name, u.github_avatar_url,
		       p.page_label
		FROM items i
		LEFT JOIN users u ON i.created_by = u.github_id
		LEFT JOIN pages p ON i.book_id = p.book_id AND i.edition_id = p.edition_id AND i.page_norm = p.page_norm
		WHERE i.book_id = ? AND i.edition_id = ? AND i.page_norm = ?
		ORDER BY i.created_at ASC
	`, bookID, editionID, pageNorm)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []model.PageItem
	for rows.Next() {
		var item model.Item
		var pageLabel sql.NullString
		var createdAt, updatedAt string
		var isFixed int
		var fixedFromEditionID, createdBy, updatedBy, location, correction, note sql.NullString
		var userGithubID, userGithubUsername sql.NullString
		var userGithubName, userGithubAvatarURL sql.NullString

		if err := rows.Scan(&item.ID, &item.BookID, &item.EditionID, &item.PageNorm, &item.ItemType, &item.Body,
			&location, &correction, &note,
			&isFixed, &fixedFromEditionID, &createdBy, &updatedBy, &createdAt, &updatedAt,
			&userGithubID, &userGithubUsername, &userGithubName, &userGithubAvatarURL, &pageLabel); err != nil {
			return nil, err
		}

		item.IsFixed = isFixed == 1
		if location.Valid {
			item.Location = &location.String
		}
		if correction.Valid {
			item.Correction = &correction.String
		}
		if note.Valid {
			item.Note = &note.String
		}
		if fixedFromEditionID.Valid {
			item.FixedFromEditionID = &fixedFromEditionID.String
		}
		if createdBy.Valid {
			item.CreatedBy = &createdBy.String
		}
		if updatedBy.Valid {
			item.UpdatedBy = &updatedBy.String
		}

		item.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		item.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)

		pageItem := model.PageItem{Item: item}

		// Set page label
		if pageLabel.Valid {
			pageItem.PageLabel = pageLabel.String
		} else {
			pageItem.PageLabel = item.PageNorm // Fallback to page_norm if page_label not available
		}

		// Set creator if available
		if userGithubID.Valid && userGithubUsername.Valid {
			creator := &model.User{
				GitHubID:       userGithubID.String,
				GitHubUsername: userGithubUsername.String,
			}
			if userGithubName.Valid {
				creator.GitHubName = &userGithubName.String
			}
			if userGithubAvatarURL.Valid {
				creator.GitHubAvatarURL = &userGithubAvatarURL.String
			}
			pageItem.Creator = creator
		}

		// Get fixed_from edition if applicable
		if item.FixedFromEditionID != nil {
			edition, err := db.GetEdition(item.BookID, *item.FixedFromEditionID)
			if err == nil {
				pageItem.FixedFromEdition = edition
			}
		}

		items = append(items, pageItem)
	}

	return items, rows.Err()
}

// GetOrCreatePageItem gets the single PageItem for a page, creating an empty one if it doesn't exist
func (db *DB) GetOrCreatePageItem(editionID, pageNorm string) (*model.PageItem, error) {
	// Get book_id from edition first
	var bookID string
	err := db.QueryRow("SELECT book_id FROM editions WHERE id = ?", editionID).Scan(&bookID)
	if err != nil {
		return nil, fmt.Errorf("failed to get book_id for edition %s: %w", editionID, err)
	}

	// Try to get existing item
	items, err := db.GetPageItems(bookID, editionID, pageNorm)
	if err != nil {
		return nil, err
	}

	// If item exists, return it
	if len(items) > 0 {
		return &items[0], nil
	}

	// Create empty item
	id := ulid.Make().String()
	now := time.Now().UTC().Format(time.RFC3339)

	_, err = db.Exec(`
		INSERT INTO items (id, book_id, edition_id, page_norm, item_type, body, is_fixed, fixed_from_edition_id, created_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, 'erratum', '', 0, NULL, NULL, ?, ?)
	`, id, bookID, editionID, pageNorm, now, now)

	if err != nil {
		return nil, err
	}

	// Retrieve the newly created item
	items, err = db.GetPageItems(bookID, editionID, pageNorm)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("failed to create page item")
	}

	return &items[0], nil
}

// CreateItem creates a new item
func (db *DB) CreateItem(editionID, pageNorm, itemType, body string, location, correction, note *string, isFixed bool, fixedFromEditionID *string, createdBy *string) (string, error) {
	id := ulid.Make().String()
	now := time.Now().UTC().Format(time.RFC3339)
	isFixedInt := 0
	if isFixed {
		isFixedInt = 1
	}

	// Get book_id from edition
	var bookID string
	err := db.QueryRow("SELECT book_id FROM editions WHERE id = ?", editionID).Scan(&bookID)
	if err != nil {
		return "", fmt.Errorf("failed to get book_id for edition %s: %w", editionID, err)
	}

	_, err = db.Exec(`
		INSERT INTO items (id, book_id, edition_id, page_norm, item_type, body, location, correction, note, is_fixed, fixed_from_edition_id, created_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, id, bookID, editionID, pageNorm, itemType, body, location, correction, note, isFixedInt, fixedFromEditionID, createdBy, now, now)

	return id, err
}

// GetItem retrieves a single item by ID
func (db *DB) GetItem(itemID string) (*model.Item, error) {
	var item model.Item
	var createdAt, updatedAt string
	var isFixed int
	var fixedFromEditionID, createdBy, updatedBy, location, correction, note sql.NullString

	err := db.QueryRow(`
		SELECT id, book_id, edition_id, page_norm, item_type, body, location, correction, note, is_fixed, fixed_from_edition_id, created_by, updated_by, created_at, updated_at
		FROM items
		WHERE id = ?
	`, itemID).Scan(&item.ID, &item.BookID, &item.EditionID, &item.PageNorm, &item.ItemType, &item.Body,
		&location, &correction, &note, &isFixed, &fixedFromEditionID, &createdBy, &updatedBy, &createdAt, &updatedAt)

	if err != nil {
		return nil, err
	}

	item.IsFixed = isFixed == 1
	if location.Valid {
		item.Location = &location.String
	}
	if correction.Valid {
		item.Correction = &correction.String
	}
	if note.Valid {
		item.Note = &note.String
	}
	if fixedFromEditionID.Valid {
		item.FixedFromEditionID = &fixedFromEditionID.String
	}
	if createdBy.Valid {
		item.CreatedBy = &createdBy.String
	}
	if updatedBy.Valid {
		item.UpdatedBy = &updatedBy.String
	}

	item.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	item.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)

	return &item, nil
}

// UpdateItem updates an existing item (admin only)
func (db *DB) UpdateItem(itemID, itemType, body string, location, correction, note *string, isFixed bool, fixedFromEditionID *string, updatedBy *string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	isFixedInt := 0
	if isFixed {
		isFixedInt = 1
	}

	_, err := db.Exec(`
		UPDATE items
		SET item_type = ?, body = ?, location = ?, correction = ?, note = ?, is_fixed = ?, fixed_from_edition_id = ?, updated_by = ?, updated_at = ?
		WHERE id = ?
	`, itemType, body, location, correction, note, isFixedInt, fixedFromEditionID, updatedBy, now, itemID)

	return err
}

// DeleteItem deletes an item and its associated data (reactions, posts, links)
func (db *DB) DeleteItem(itemID string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Delete reactions to this item
	_, err = tx.Exec(`
		DELETE FROM reactions
		WHERE target_type = 'item' AND target_id = ?
	`, itemID)
	if err != nil {
		return err
	}

	// Delete posts on this item
	_, err = tx.Exec(`
		DELETE FROM posts
		WHERE item_id = ?
	`, itemID)
	if err != nil {
		return err
	}

	// Delete links to this item
	_, err = tx.Exec(`
		DELETE FROM links
		WHERE target_type = 'item' AND target_id = ?
	`, itemID)
	if err != nil {
		return err
	}

	// Delete the item itself
	_, err = tx.Exec(`
		DELETE FROM items
		WHERE id = ?
	`, itemID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// GetPage retrieves a page
func (db *DB) GetPage(bookID, editionID, pageNorm string) (*model.Page, error) {
	var p model.Page
	var createdAt, updatedAt string
	var pageSort sql.NullInt64

	err := db.QueryRow(`
		SELECT book_id, edition_id, page_norm, page_label, page_sort, created_at, updated_at
		FROM pages
		WHERE book_id = ? AND edition_id = ? AND page_norm = ?
	`, bookID, editionID, pageNorm).Scan(&p.BookID, &p.EditionID, &p.PageNorm, &p.PageLabel,
		&pageSort, &createdAt, &updatedAt)

	if err != nil {
		return nil, err
	}

	if pageSort.Valid {
		sort := int(pageSort.Int64)
		p.PageSort = &sort
	}

	p.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	p.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)

	return &p, nil
}

// UpsertUser creates or updates a user
func (db *DB) UpsertUser(githubID, githubUsername string, githubName, githubAvatarURL *string) error {
	now := time.Now().UTC().Format(time.RFC3339)

	_, err := db.Exec(`
		INSERT INTO users (github_id, github_username, github_name, github_avatar_url, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(github_id) DO UPDATE SET
			github_username = excluded.github_username,
			github_name = excluded.github_name,
			github_avatar_url = excluded.github_avatar_url,
			updated_at = excluded.updated_at
	`, githubID, githubUsername, githubName, githubAvatarURL, now, now)

	return err
}

// GetUser retrieves a user by GitHub ID
func (db *DB) GetUser(githubID string) (*model.User, error) {
	var user model.User
	var createdAt, updatedAt string
	var githubName, githubAvatarURL sql.NullString

	err := db.QueryRow(`
		SELECT github_id, github_username, github_name, github_avatar_url, created_at, updated_at
		FROM users
		WHERE github_id = ?
	`, githubID).Scan(&user.GitHubID, &user.GitHubUsername, &githubName, &githubAvatarURL, &createdAt, &updatedAt)

	if err != nil {
		return nil, err
	}

	if githubName.Valid {
		user.GitHubName = &githubName.String
	}
	if githubAvatarURL.Valid {
		user.GitHubAvatarURL = &githubAvatarURL.String
	}

	user.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	user.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)

	return &user, nil
}

// AddBookAdmin adds a user as an admin for a book
func (db *DB) AddBookAdmin(bookID, githubID string) error {
	now := time.Now().UTC().Format(time.RFC3339)

	_, err := db.Exec(`
		INSERT INTO book_admins (book_id, github_id, created_at)
		VALUES (?, ?, ?)
		ON CONFLICT(book_id, github_id) DO NOTHING
	`, bookID, githubID, now)

	return err
}

// RemoveBookAdmin removes a user as an admin for a book
func (db *DB) RemoveBookAdmin(bookID, githubID string) error {
	_, err := db.Exec(`
		DELETE FROM book_admins
		WHERE book_id = ? AND github_id = ?
	`, bookID, githubID)

	return err
}

// IsBookAdmin checks if a user is an admin for a specific book
func (db *DB) IsBookAdmin(bookID, githubID string) (bool, error) {
	var count int
	err := db.QueryRow(`
		SELECT COUNT(*)
		FROM book_admins
		WHERE book_id = ? AND github_id = ?
	`, bookID, githubID).Scan(&count)

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// GetBookAdmins retrieves all admins for a book
func (db *DB) GetBookAdmins(bookID string) ([]model.User, error) {
	rows, err := db.Query(`
		SELECT u.github_id, u.github_username, u.github_name, u.github_avatar_url, u.created_at, u.updated_at
		FROM users u
		INNER JOIN book_admins ba ON u.github_id = ba.github_id
		WHERE ba.book_id = ?
		ORDER BY u.github_username ASC
	`, bookID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var user model.User
		var createdAt, updatedAt string
		var githubName, githubAvatarURL sql.NullString

		if err := rows.Scan(&user.GitHubID, &user.GitHubUsername, &githubName, &githubAvatarURL, &createdAt, &updatedAt); err != nil {
			return nil, err
		}

		if githubName.Valid {
			user.GitHubName = &githubName.String
		}
		if githubAvatarURL.Valid {
			user.GitHubAvatarURL = &githubAvatarURL.String
		}

		user.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		user.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)

		users = append(users, user)
	}

	return users, rows.Err()
}

// UpdateItemStatus updates the fix status of an item
func (db *DB) UpdateItemStatus(itemID string, isFixed bool, fixedFromEditionID *string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	isFixedInt := 0
	if isFixed {
		isFixedInt = 1
	}

	_, err := db.Exec(`
		UPDATE items
		SET is_fixed = ?, fixed_from_edition_id = ?, updated_at = ?
		WHERE id = ?
	`, isFixedInt, fixedFromEditionID, now, itemID)

	return err
}

// GetErrataByEdition retrieves all errata for an edition
func (db *DB) GetErrataByEdition(bookID, editionID string) ([]model.PageItem, error) {
	rows, err := db.Query(`
		SELECT i.id, i.book_id, i.edition_id, i.page_norm, i.item_type, i.body,
		       i.location, i.correction, i.note,
		       i.is_fixed, i.fixed_from_edition_id, i.created_by, i.updated_by,
		       i.created_at, i.updated_at,
		       p.page_label, p.page_sort
		FROM items i
		LEFT JOIN pages p ON i.book_id = p.book_id AND i.edition_id = p.edition_id AND i.page_norm = p.page_norm
		WHERE i.book_id = ? AND i.edition_id = ? AND i.item_type = 'erratum'
		ORDER BY COALESCE(p.page_sort, 999999), p.page_label ASC
	`, bookID, editionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []model.PageItem
	for rows.Next() {
		var item model.Item
		var createdAt, updatedAt string
		var isFixed int
		var fixedFromEditionID, createdBy, updatedBy, location, correction, note sql.NullString
		var pageLabel sql.NullString
		var pageSort sql.NullInt64

		if err := rows.Scan(&item.ID, &item.BookID, &item.EditionID, &item.PageNorm, &item.ItemType, &item.Body,
			&location, &correction, &note,
			&isFixed, &fixedFromEditionID, &createdBy, &updatedBy, &createdAt, &updatedAt,
			&pageLabel, &pageSort); err != nil {
			return nil, err
		}

		item.IsFixed = isFixed == 1
		if location.Valid {
			item.Location = &location.String
		}
		if correction.Valid {
			item.Correction = &correction.String
		}
		if note.Valid {
			item.Note = &note.String
		}
		if fixedFromEditionID.Valid {
			item.FixedFromEditionID = &fixedFromEditionID.String
		}
		if createdBy.Valid {
			item.CreatedBy = &createdBy.String
		}
		if updatedBy.Valid {
			item.UpdatedBy = &updatedBy.String
		}

		item.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		item.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)

		pageItem := model.PageItem{Item: item}

		// Set PageLabel from pages table
		if pageLabel.Valid {
			pageItem.PageLabel = pageLabel.String
		} else {
			// Fallback to PageNorm if no page_label
			pageItem.PageLabel = item.PageNorm
		}

		// Get fixed_from edition if applicable
		if item.FixedFromEditionID != nil {
			edition, err := db.GetEdition(item.BookID, *item.FixedFromEditionID)
			if err == nil {
				pageItem.FixedFromEdition = edition
			}
		}

		items = append(items, pageItem)
	}

	return items, rows.Err()
}

// GetReferencesByEdition retrieves all reference items for a specific edition
func (db *DB) GetReferencesByEdition(bookID, editionID string) ([]model.PageItem, error) {
	rows, err := db.Query(`
		SELECT i.id, i.book_id, i.edition_id, i.page_norm, i.item_type, i.body,
		       i.location, i.correction, i.note,
		       i.is_fixed, i.fixed_from_edition_id, i.created_by, i.updated_by,
		       i.created_at, i.updated_at,
		       p.page_label, p.page_sort
		FROM items i
		LEFT JOIN pages p ON i.book_id = p.book_id AND i.edition_id = p.edition_id AND i.page_norm = p.page_norm
		WHERE i.book_id = ? AND i.edition_id = ? AND i.item_type = 'reference'
		ORDER BY COALESCE(p.page_sort, 999999), p.page_label ASC
	`, bookID, editionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []model.PageItem
	for rows.Next() {
		var item model.Item
		var createdAt, updatedAt string
		var isFixed int
		var fixedFromEditionID, createdBy, updatedBy, location, correction, note sql.NullString
		var pageLabel sql.NullString
		var pageSort sql.NullInt64

		if err := rows.Scan(&item.ID, &item.BookID, &item.EditionID, &item.PageNorm, &item.ItemType, &item.Body,
			&location, &correction, &note,
			&isFixed, &fixedFromEditionID, &createdBy, &updatedBy, &createdAt, &updatedAt,
			&pageLabel, &pageSort); err != nil {
			return nil, err
		}

		item.IsFixed = isFixed == 1
		if location.Valid {
			item.Location = &location.String
		}
		if correction.Valid {
			item.Correction = &correction.String
		}
		if note.Valid {
			item.Note = &note.String
		}
		if fixedFromEditionID.Valid {
			item.FixedFromEditionID = &fixedFromEditionID.String
		}
		if createdBy.Valid {
			item.CreatedBy = &createdBy.String
		}
		if updatedBy.Valid {
			item.UpdatedBy = &updatedBy.String
		}

		item.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		item.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)

		pageItem := model.PageItem{Item: item}

		// Set PageLabel from pages table
		if pageLabel.Valid {
			pageItem.PageLabel = pageLabel.String
		} else {
			// Fallback to PageNorm if no page_label
			pageItem.PageLabel = item.PageNorm
		}

		items = append(items, pageItem)
	}

	return items, rows.Err()
}

// CreatePost creates a new post/comment
func (db *DB) CreatePost(editionID, pageNorm string, itemID *string, body, createdBy string) (string, error) {
	id := ulid.Make().String()
	now := time.Now().UTC().Format(time.RFC3339)

	// Get book_id from edition
	var bookID string
	err := db.QueryRow("SELECT book_id FROM editions WHERE id = ?", editionID).Scan(&bookID)
	if err != nil {
		return "", fmt.Errorf("failed to get book_id for edition %s: %w", editionID, err)
	}

	_, err = db.Exec(`
		INSERT INTO posts (id, book_id, edition_id, page_norm, item_id, body, created_by, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, id, bookID, editionID, pageNorm, itemID, body, createdBy, now)

	return id, err
}

// GetPost retrieves a post by ID
func (db *DB) GetPost(postID string) (*model.Post, error) {
	var post model.Post
	var createdAt string
	var itemID, createdBy sql.NullString

	err := db.QueryRow(`
		SELECT id, edition_id, page_norm, item_id, body, created_by, created_at
		FROM posts
		WHERE id = ?
	`, postID).Scan(&post.ID, &post.EditionID, &post.PageNorm, &itemID, &post.Body, &createdBy, &createdAt)

	if err != nil {
		return nil, err
	}

	if itemID.Valid {
		post.ItemID = &itemID.String
	}
	if createdBy.Valid {
		post.CreatedBy = &createdBy.String
	}

	post.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)

	return &post, nil
}

// GetPostsByItem retrieves all posts for a specific item with creator information
func (db *DB) GetPostsByItem(itemID string) ([]model.PagePost, error) {
	rows, err := db.Query(`
		SELECT p.id, p.edition_id, p.page_norm, p.item_id, p.body, p.created_by, p.created_at,
		       u.github_id, u.github_username, u.github_name, u.github_avatar_url
		FROM posts p
		LEFT JOIN users u ON p.created_by = u.github_id
		WHERE p.item_id = ?
		ORDER BY p.created_at ASC
	`, itemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pagePosts []model.PagePost
	for rows.Next() {
		var pagePost model.PagePost
		var createdAt string
		var itemID, createdBy sql.NullString
		var userGitHubID, userGitHubUsername sql.NullString
		var userGitHubName, userGitHubAvatarURL sql.NullString

		if err := rows.Scan(
			&pagePost.ID, &pagePost.EditionID, &pagePost.PageNorm, &itemID, &pagePost.Body, &createdBy, &createdAt,
			&userGitHubID, &userGitHubUsername, &userGitHubName, &userGitHubAvatarURL,
		); err != nil {
			return nil, err
		}

		if itemID.Valid {
			pagePost.ItemID = &itemID.String
		}
		if createdBy.Valid {
			pagePost.CreatedBy = &createdBy.String
		}
		pagePost.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)

		// Populate creator if user data is available
		if userGitHubID.Valid {
			pagePost.Creator = &model.User{
				GitHubID:       userGitHubID.String,
				GitHubUsername: userGitHubUsername.String,
			}
			if userGitHubName.Valid {
				pagePost.Creator.GitHubName = &userGitHubName.String
			}
			if userGitHubAvatarURL.Valid {
				pagePost.Creator.GitHubAvatarURL = &userGitHubAvatarURL.String
			}
		}

		pagePosts = append(pagePosts, pagePost)
	}

	return pagePosts, rows.Err()
}

// GetPostsByPage retrieves all posts for a specific page with creator information
func (db *DB) GetPostsByPage(bookID, editionID, pageNorm string) ([]model.PagePost, error) {
	rows, err := db.Query(`
		SELECT p.id, p.book_id, p.edition_id, p.page_norm, p.item_id, p.body, p.created_by, p.created_at,
		       u.github_id, u.github_username, u.github_name, u.github_avatar_url
		FROM posts p
		LEFT JOIN users u ON p.created_by = u.github_id
		WHERE p.book_id = ? AND p.edition_id = ? AND p.page_norm = ?
		ORDER BY p.created_at ASC
	`, bookID, editionID, pageNorm)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pagePosts []model.PagePost
	for rows.Next() {
		var pagePost model.PagePost
		var createdAt string
		var itemID, createdBy sql.NullString
		var userGitHubID, userGitHubUsername sql.NullString
		var userGitHubName, userGitHubAvatarURL sql.NullString

		if err := rows.Scan(
			&pagePost.ID, &pagePost.BookID, &pagePost.EditionID, &pagePost.PageNorm, &itemID, &pagePost.Body, &createdBy, &createdAt,
			&userGitHubID, &userGitHubUsername, &userGitHubName, &userGitHubAvatarURL,
		); err != nil {
			return nil, err
		}

		if itemID.Valid {
			pagePost.ItemID = &itemID.String
		}
		if createdBy.Valid {
			pagePost.CreatedBy = &createdBy.String
		}
		pagePost.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)

		// Populate creator if user data is available
		if userGitHubID.Valid {
			pagePost.Creator = &model.User{
				GitHubID:       userGitHubID.String,
				GitHubUsername: userGitHubUsername.String,
			}
			if userGitHubName.Valid {
				pagePost.Creator.GitHubName = &userGitHubName.String
			}
			if userGitHubAvatarURL.Valid {
				pagePost.Creator.GitHubAvatarURL = &userGitHubAvatarURL.String
			}
		}

		pagePosts = append(pagePosts, pagePost)
	}

	return pagePosts, rows.Err()
}

// CreateLink creates a new link
func (db *DB) CreateLink(targetType, targetID, url string, label *string, createdBy *string) (string, error) {
	id := ulid.Make().String()
	now := time.Now().UTC().Format(time.RFC3339)

	_, err := db.Exec(`
		INSERT INTO links (id, target_type, target_id, url, label, created_by, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, id, targetType, targetID, url, label, createdBy, now)

	return id, err
}

// GetLinksByItem retrieves all links for a specific item
func (db *DB) GetLinksByItem(itemID string) ([]model.Link, error) {
	rows, err := db.Query(`
		SELECT id, target_type, target_id, url, label, created_by, created_at
		FROM links
		WHERE target_type = 'item' AND target_id = ?
		ORDER BY created_at ASC
	`, itemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var links []model.Link
	for rows.Next() {
		var link model.Link
		var createdAt string
		var label, createdBy sql.NullString

		if err := rows.Scan(&link.ID, &link.TargetType, &link.TargetID, &link.URL, &label, &createdBy, &createdAt); err != nil {
			return nil, err
		}

		if label.Valid {
			link.Label = &label.String
		}
		if createdBy.Valid {
			link.CreatedBy = &createdBy.String
		}
		link.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)

		links = append(links, link)
	}

	return links, rows.Err()
}

// UpdateBookCoverImage updates the cover image path for a book
func (db *DB) UpdateBookCoverImage(bookID, coverImagePath string) error {
	now := time.Now().UTC().Format(time.RFC3339)

	_, err := db.Exec(`
		UPDATE books
		SET cover_image_path = ?, updated_at = ?
		WHERE id = ?
	`, coverImagePath, now, bookID)

	return err
}

// UpdateBook updates book metadata
func (db *DB) UpdateBook(bookID, title string, author, publisherURL, isbn, description, slackWebhookURL *string) error {
	now := time.Now().UTC().Format(time.RFC3339)

	_, err := db.Exec(`
		UPDATE books
		SET title = ?, author = ?, publisher_url = ?, isbn = ?, description = ?, slack_webhook_url = ?, updated_at = ?
		WHERE id = ?
	`, title, author, publisherURL, isbn, description, slackWebhookURL, now, bookID)

	return err
}

// DeleteBook deletes a book and all associated data (editions, items, posts, etc.)
func (db *DB) DeleteBook(bookID string) error {
	// SQLite will cascade delete associated records if foreign keys are set up correctly
	// But we'll delete explicitly to be safe
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Delete posts for all items in all editions of this book
	_, err = tx.Exec(`
		DELETE FROM posts
		WHERE edition_id IN (SELECT id FROM editions WHERE book_id = ?)
	`, bookID)
	if err != nil {
		return err
	}

	// Delete items in all editions of this book
	_, err = tx.Exec(`
		DELETE FROM items
		WHERE edition_id IN (SELECT id FROM editions WHERE book_id = ?)
	`, bookID)
	if err != nil {
		return err
	}

	// Delete pages in all editions of this book
	_, err = tx.Exec(`
		DELETE FROM pages
		WHERE edition_id IN (SELECT id FROM editions WHERE book_id = ?)
	`, bookID)
	if err != nil {
		return err
	}

	// Delete links for this book
	_, err = tx.Exec(`
		DELETE FROM links
		WHERE target_type = 'book' AND target_id = ?
	`, bookID)
	if err != nil {
		return err
	}

	// Delete book admins
	_, err = tx.Exec(`
		DELETE FROM book_admins
		WHERE book_id = ?
	`, bookID)
	if err != nil {
		return err
	}

	// Delete editions
	_, err = tx.Exec(`
		DELETE FROM editions
		WHERE book_id = ?
	`, bookID)
	if err != nil {
		return err
	}

	// Finally delete the book itself
	_, err = tx.Exec(`
		DELETE FROM books
		WHERE id = ?
	`, bookID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// DeleteEdition deletes an edition and all associated data
func (db *DB) DeleteEdition(bookID, editionID string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Delete posts for all items in this edition
	_, err = tx.Exec(`
		DELETE FROM posts
		WHERE book_id = ? AND edition_id = ?
	`, bookID, editionID)
	if err != nil {
		return err
	}

	// Delete items in this edition
	_, err = tx.Exec(`
		DELETE FROM items
		WHERE book_id = ? AND edition_id = ?
	`, bookID, editionID)
	if err != nil {
		return err
	}

	// Delete pages in this edition
	_, err = tx.Exec(`
		DELETE FROM pages
		WHERE book_id = ? AND edition_id = ?
	`, bookID, editionID)
	if err != nil {
		return err
	}

	// Delete links for this edition
	_, err = tx.Exec(`
		DELETE FROM links
		WHERE target_type = 'edition' AND target_id = ?
	`, editionID)
	if err != nil {
		return err
	}

	// Finally delete the edition itself
	_, err = tx.Exec(`
		DELETE FROM editions
		WHERE book_id = ? AND id = ?
	`, bookID, editionID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// DeletePage deletes a specific page and all associated items and posts
func (db *DB) DeletePage(bookID, editionID, pageNorm string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Delete posts for all items on this page
	_, err = tx.Exec(`
		DELETE FROM posts
		WHERE book_id = ? AND edition_id = ? AND page_norm = ?
	`, bookID, editionID, pageNorm)
	if err != nil {
		return err
	}

	// Delete items on this page
	_, err = tx.Exec(`
		DELETE FROM items
		WHERE book_id = ? AND edition_id = ? AND page_norm = ?
	`, bookID, editionID, pageNorm)
	if err != nil {
		return err
	}

	// Delete the page itself
	_, err = tx.Exec(`
		DELETE FROM pages
		WHERE book_id = ? AND edition_id = ? AND page_norm = ?
	`, bookID, editionID, pageNorm)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// GetPagesForBook retrieves all pages for all editions of a book
func (db *DB) GetPagesForBook(bookID string) ([]struct {
	EditionID    string
	EditionLabel string
	PageNorm     string
	PageLabel    string
}, error) {
	rows, err := db.Query(`
		SELECT p.edition_id, e.label, p.page_norm, p.page_label
		FROM pages p
		JOIN editions e ON p.book_id = e.book_id AND p.edition_id = e.id
		WHERE p.book_id = ?
		ORDER BY e.edition_order, p.page_sort, p.page_label
	`, bookID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pages []struct {
		EditionID    string
		EditionLabel string
		PageNorm     string
		PageLabel    string
	}

	for rows.Next() {
		var page struct {
			EditionID    string
			EditionLabel string
			PageNorm     string
			PageLabel    string
		}
		if err := rows.Scan(&page.EditionID, &page.EditionLabel, &page.PageNorm, &page.PageLabel); err != nil {
			return nil, err
		}
		pages = append(pages, page)
	}

	return pages, rows.Err()
}

// IsSystemAdminDB checks if a user is a system admin in the database
func (db *DB) IsSystemAdminDB(githubID string) (bool, error) {
	var count int
	err := db.QueryRow(`
		SELECT COUNT(*) FROM system_admins WHERE github_id = ?
	`, githubID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// AddSystemAdmin adds a user as a system admin
func (db *DB) AddSystemAdmin(githubID string) error {
	_, err := db.Exec(`
		INSERT INTO system_admins (github_id) VALUES (?)
	`, githubID)
	return err
}

// RemoveSystemAdmin removes a user from system admins
func (db *DB) RemoveSystemAdmin(githubID string) error {
	_, err := db.Exec(`
		DELETE FROM system_admins WHERE github_id = ?
	`, githubID)
	return err
}

// GetAllSystemAdmins retrieves all system administrators
func (db *DB) GetAllSystemAdmins() ([]model.User, error) {
	rows, err := db.Query(`
		SELECT u.github_id, u.github_username, u.github_name, u.created_at
		FROM users u
		JOIN system_admins sa ON u.github_id = sa.github_id
		ORDER BY u.github_username
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var admins []model.User
	for rows.Next() {
		var user model.User
		var githubName sql.NullString
		var createdAt string

		if err := rows.Scan(&user.GitHubID, &user.GitHubUsername, &githubName, &createdAt); err != nil {
			return nil, err
		}

		if githubName.Valid {
			user.GitHubName = &githubName.String
		}

		user.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		admins = append(admins, user)
	}

	return admins, rows.Err()
}

// GetPagesSummaryByEdition retrieves a summary of all pages with errata or posts for a given edition
// filterType: "" (all), "erratum" (only pages with errata), "post" (only pages with posts/comments)
func (db *DB) GetPagesSummaryByEdition(bookID, editionID string, filterType string) ([]model.PageSummary, error) {
	query := `
		SELECT
			COALESCE(page_label, page_norm) as page_label,
			COALESCE(page_sort, 999999) as page_sort,
			page_norm,
			has_erratum,
			has_post,
			erratum_location,
			erratum_count,
			post_count,
			latest_created_at
		FROM (
			SELECT
				p.page_label,
				p.page_sort,
				COALESCE(i.page_norm, posts.page_norm) as page_norm,
				COALESCE(MAX(CASE WHEN i.item_type = 'erratum' AND i.location IS NOT NULL AND i.location != '' THEN 1 ELSE 0 END), 0) as has_erratum,
				CASE WHEN COUNT(DISTINCT posts.id) > 0 THEN 1 ELSE 0 END as has_post,
				(SELECT location FROM items WHERE book_id = ? AND edition_id = ? AND page_norm = COALESCE(i.page_norm, posts.page_norm) AND item_type = 'erratum' AND location IS NOT NULL AND location != '' ORDER BY created_at ASC LIMIT 1) as erratum_location,
				COALESCE(SUM(CASE WHEN i.item_type = 'erratum' AND i.location IS NOT NULL AND i.location != '' THEN 1 ELSE 0 END), 0) as erratum_count,
				COUNT(DISTINCT posts.id) as post_count,
				MAX(COALESCE(i.created_at, posts.created_at)) as latest_created_at
			FROM (
				SELECT DISTINCT book_id, edition_id, page_norm FROM items WHERE book_id = ? AND edition_id = ?
				UNION
				SELECT DISTINCT book_id, edition_id, page_norm FROM posts WHERE book_id = ? AND edition_id = ?
			) all_pages
			LEFT JOIN items i ON all_pages.book_id = i.book_id AND all_pages.edition_id = i.edition_id AND all_pages.page_norm = i.page_norm AND i.item_type = 'erratum'
			LEFT JOIN posts ON all_pages.book_id = posts.book_id AND all_pages.edition_id = posts.edition_id AND all_pages.page_norm = posts.page_norm
			LEFT JOIN pages p ON all_pages.book_id = p.book_id AND all_pages.edition_id = p.edition_id AND all_pages.page_norm = p.page_norm
			GROUP BY all_pages.page_norm
		) summary
	`

	var args []interface{}
	args = append(args, bookID, editionID, bookID, editionID, bookID, editionID)

	// Add filter if specified
	if filterType == "post" {
		query += ` WHERE has_post = 1 AND has_erratum = 0`
	} else {
		// Default ("all") shows only pages with errata
		query += ` WHERE has_erratum = 1`
	}

	query += ` ORDER BY page_sort, page_label`

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var summaries []model.PageSummary
	for rows.Next() {
		var summary model.PageSummary
		var hasErratum, hasPost int
		var erratumLocation sql.NullString
		var createdAt string

		if err := rows.Scan(&summary.PageLabel, &summary.PageSort, &summary.PageNorm,
			&hasErratum, &hasPost, &erratumLocation, &summary.ErratumCount, &summary.PostCount,
			&createdAt); err != nil {
			return nil, err
		}

		summary.EditionID = editionID
		summary.HasErratum = hasErratum == 1
		summary.HasPost = hasPost == 1
		if erratumLocation.Valid {
			summary.ErratumLocation = erratumLocation.String
		}
		summary.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)

		summaries = append(summaries, summary)
	}

	return summaries, rows.Err()
}

// Reaction functions

// AddReaction adds or updates a user's reaction to an item or post
func (db *DB) AddReaction(targetType, targetID, userGitHubID, reactionType string) error {
	id := ulid.Make().String()
	now := time.Now().UTC().Format(time.RFC3339)

	_, err := db.Exec(`
		INSERT INTO reactions (id, target_type, target_id, user_github_id, reaction_type, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(target_type, target_id, user_github_id)
		DO UPDATE SET reaction_type = ?, updated_at = ?
	`, id, targetType, targetID, userGitHubID, reactionType, now, now, reactionType, now)

	return err
}

// RemoveReaction removes a user's reaction from an item or post
func (db *DB) RemoveReaction(targetType, targetID, userGitHubID string) error {
	_, err := db.Exec(`
		DELETE FROM reactions WHERE target_type = ? AND target_id = ? AND user_github_id = ?
	`, targetType, targetID, userGitHubID)
	return err
}

// GetReactionsByTarget retrieves all reactions for a specific target (item or post)
func (db *DB) GetReactionsByTarget(targetType, targetID string) ([]model.ReactionWithUser, error) {
	rows, err := db.Query(`
		SELECT r.id, r.target_type, r.target_id, r.user_github_id, r.reaction_type, r.created_at, r.updated_at,
		       u.github_username, u.github_name, u.github_avatar_url
		FROM reactions r
		JOIN users u ON r.user_github_id = u.github_id
		WHERE r.target_type = ? AND r.target_id = ?
		ORDER BY r.created_at ASC
	`, targetType, targetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reactions []model.ReactionWithUser
	for rows.Next() {
		var r model.ReactionWithUser
		var createdAt, updatedAt string
		var githubName, githubAvatarURL sql.NullString
		var githubUsername string

		if err := rows.Scan(&r.ID, &r.TargetType, &r.TargetID, &r.UserGitHubID, &r.ReactionType, &createdAt, &updatedAt,
			&githubUsername, &githubName, &githubAvatarURL); err != nil {
			return nil, err
		}

		r.User = &model.User{
			GitHubID:       r.UserGitHubID,
			GitHubUsername: githubUsername,
		}

		if githubName.Valid {
			r.User.GitHubName = &githubName.String
		}
		if githubAvatarURL.Valid {
			r.User.GitHubAvatarURL = &githubAvatarURL.String
		}

		r.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		r.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)

		reactions = append(reactions, r)
	}

	return reactions, rows.Err()
}

// GetReactionsByItem retrieves all reactions for a specific item (for backward compatibility)
func (db *DB) GetReactionsByItem(itemID string) ([]model.ReactionWithUser, error) {
	return db.GetReactionsByTarget("item", itemID)
}

// GetUserReactionForTarget gets a specific user's reaction to a target, if any
func (db *DB) GetUserReactionForTarget(targetType, targetID, userGitHubID string) (*model.Reaction, error) {
	var r model.Reaction
	var createdAt, updatedAt string

	err := db.QueryRow(`
		SELECT id, target_type, target_id, user_github_id, reaction_type, created_at, updated_at
		FROM reactions
		WHERE target_type = ? AND target_id = ? AND user_github_id = ?
	`, targetType, targetID, userGitHubID).Scan(&r.ID, &r.TargetType, &r.TargetID, &r.UserGitHubID, &r.ReactionType, &createdAt, &updatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	r.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	r.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)

	return &r, nil
}

// GetUserReactionForItem gets a specific user's reaction to an item, if any (for backward compatibility)
func (db *DB) GetUserReactionForItem(itemID, userGitHubID string) (*model.Reaction, error) {
	return db.GetUserReactionForTarget("item", itemID, userGitHubID)
}
