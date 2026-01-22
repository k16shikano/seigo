-- Sample data for testing
-- Run after setup-test-db.sh

-- Insert a test book
INSERT INTO books (id, title, author, publisher_url, isbn, description, created_at, updated_at)
VALUES ('test-book', 'Go言語プログラミング', '山田太郎', 'https://example.com/books/go', '978-4-1234-5678-9', 'Go言語の入門書', datetime('now'), datetime('now'));

-- Insert test user (GitHub user)
INSERT INTO users (github_id, github_username, github_name, github_avatar_url, created_at, updated_at)
VALUES ('12345678', 'testuser', 'Test User', 'https://avatars.githubusercontent.com/u/12345678', datetime('now'), datetime('now'));

-- Make test user a book admin
INSERT INTO book_admins (book_id, github_id, created_at)
VALUES ('test-book', '12345678', datetime('now'));

-- Insert editions
INSERT INTO editions (id, book_id, label, edition_order, page_count_hint, created_at, updated_at)
VALUES
    ('1st-1', 'test-book', '第1版第1刷', 1, 300, datetime('now'), datetime('now')),
    ('1st-2', 'test-book', '第1版第2刷', 2, 300, datetime('now'), datetime('now'));

-- Insert pages
INSERT INTO pages (book_id, edition_id, page_norm, page_label, page_sort, created_at, updated_at)
VALUES
    ('test-book', '1st-1', '10', '10', 10, datetime('now'), datetime('now')),
    ('test-book', '1st-1', '25', '25', 25, datetime('now'), datetime('now')),
    ('test-book', '1st-1', 'viii', 'viii', -8, datetime('now'), datetime('now'));

-- Insert erratum items
INSERT INTO items (id, book_id, edition_id, page_norm, item_type, body, location, correction, note, is_fixed, fixed_from_edition_id, created_by, updated_by, created_at, updated_at)
VALUES
    ('01SAMPLE001', 'test-book', '1st-1', '10', 'erratum', '', '3行目「helo」', '誤: helo
↓
正: hello', 'タイポです', 0, NULL, '12345678', NULL, datetime('now'), datetime('now')),
    ('01SAMPLE002', 'test-book', '1st-1', '25', 'erratum', '', 'コード例の5行目', NULL, 'セミコロンが抜けています', 1, '1st-2', '12345678', NULL, datetime('now'), datetime('now'));

-- Insert reference item
INSERT INTO items (id, book_id, edition_id, page_norm, item_type, body, location, correction, note, is_fixed, fixed_from_edition_id, created_by, updated_by, created_at, updated_at)
VALUES
    ('01SAMPLE003', 'test-book', '1st-1', 'viii', 'reference', 'この章で紹介されているライブラリの最新バージョンは v2.0 がリリースされています。', NULL, NULL, NULL, 0, NULL, '12345678', NULL, datetime('now'), datetime('now'));

-- Insert posts
INSERT INTO posts (id, book_id, edition_id, page_norm, item_id, body, created_by, created_at)
VALUES
    ('01SAMPLEPOST01', 'test-book', '1st-1', '10', '01SAMPLE001', 'ありがとうございます！修正します。', '12345678', datetime('now'));
