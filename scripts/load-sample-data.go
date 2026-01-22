package main

import (
	"database/sql"
	"flag"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	dbPath := flag.String("db", "./test.db", "Path to database file")
	flag.Parse()

	db, err := sql.Open("sqlite3", *dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	log.Printf("Loading sample data into %s", *dbPath)

	// Insert test book
	_, err = db.Exec(`
		INSERT INTO books (id, title, author, publisher_url, isbn, description, created_at, updated_at)
		VALUES ('test-book', 'Go言語プログラミング', '山田太郎', 'https://example.com/books/go', '978-4-1234-5678-9', 'Go言語の入門書', ?, ?)
	`, time.Now(), time.Now())
	if err != nil {
		log.Printf("Warning: Failed to insert book (may already exist): %v", err)
	}

	// Insert test user
	_, err = db.Exec(`
		INSERT INTO users (github_id, github_username, github_name, github_avatar_url, created_at, updated_at)
		VALUES ('12345678', 'testuser', 'Test User', 'https://avatars.githubusercontent.com/u/12345678', ?, ?)
	`, time.Now(), time.Now())
	if err != nil {
		log.Printf("Warning: Failed to insert user (may already exist): %v", err)
	}

	// Make test user a book admin
	_, err = db.Exec(`
		INSERT INTO book_admins (book_id, github_id, created_at)
		VALUES ('test-book', '12345678', ?)
	`, time.Now())
	if err != nil {
		log.Printf("Warning: Failed to insert book admin (may already exist): %v", err)
	}

	// Insert editions
	_, err = db.Exec(`
		INSERT INTO editions (id, book_id, label, edition_order, page_count_hint, created_at, updated_at)
		VALUES
			('1st-1', 'test-book', '第1版第1刷', 1, 300, ?, ?),
			('1st-2', 'test-book', '第1版第2刷', 2, 300, ?, ?)
	`, time.Now(), time.Now(), time.Now(), time.Now())
	if err != nil {
		log.Printf("Warning: Failed to insert editions (may already exist): %v", err)
	}

	// Insert pages
	_, err = db.Exec(`
		INSERT INTO pages (book_id, edition_id, page_norm, page_label, page_sort, created_at, updated_at)
		VALUES
			('test-book', '1st-1', '10', '10', 10, ?, ?),
			('test-book', '1st-1', '25', '25', 25, ?, ?),
			('test-book', '1st-1', 'viii', 'viii', -8, ?, ?)
	`, time.Now(), time.Now(), time.Now(), time.Now(), time.Now(), time.Now())
	if err != nil {
		log.Printf("Warning: Failed to insert pages (may already exist): %v", err)
	}

	// Insert erratum items
	_, err = db.Exec(`
		INSERT INTO items (id, book_id, edition_id, page_norm, item_type, body, location, correction, note, is_fixed, fixed_from_edition_id, created_by, updated_by, created_at, updated_at)
		VALUES
			('01SAMPLE001', 'test-book', '1st-1', '10', 'erratum', '', '3行目「helo」', '誤: helo
↓
正: hello', 'タイポです', 0, NULL, '12345678', NULL, ?, ?),
			('01SAMPLE002', 'test-book', '1st-1', '25', 'erratum', '', 'コード例の5行目', NULL, 'セミコロンが抜けています', 1, '1st-2', '12345678', NULL, ?, ?)
	`, time.Now(), time.Now(), time.Now(), time.Now())
	if err != nil {
		log.Printf("Warning: Failed to insert erratum items (may already exist): %v", err)
	}

	// Insert reference item
	_, err = db.Exec(`
		INSERT INTO items (id, book_id, edition_id, page_norm, item_type, body, location, correction, note, is_fixed, fixed_from_edition_id, created_by, updated_by, created_at, updated_at)
		VALUES
			('01SAMPLE003', 'test-book', '1st-1', 'viii', 'reference', 'この章で紹介されているライブラリの最新バージョンは v2.0 がリリースされています。', NULL, NULL, NULL, 0, NULL, '12345678', NULL, ?, ?)
	`, time.Now(), time.Now())
	if err != nil {
		log.Printf("Warning: Failed to insert reference item (may already exist): %v", err)
	}

	// Insert posts
	_, err = db.Exec(`
		INSERT INTO posts (id, book_id, edition_id, page_norm, item_id, body, created_by, created_at)
		VALUES
			('01SAMPLEPOST01', 'test-book', '1st-1', '10', '01SAMPLE001', 'ありがとうございます！修正します。', '12345678', ?)
	`, time.Now())
	if err != nil {
		log.Printf("Warning: Failed to insert post (may already exist): %v", err)
	}

	log.Println("Sample data loaded successfully!")
	log.Printf("\nYou can now run the application with:")
	log.Printf("  ./seigo -db %s", *dbPath)
	log.Printf("\nTest user credentials:")
	log.Printf("  GitHub ID: 12345678")
	log.Printf("  Username: testuser")
}
