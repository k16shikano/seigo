-- Migration 007: Change edition ID scope from global to per-book
-- This allows different books to use the same edition IDs (e.g., "1st", "2nd")

-- Disable foreign key constraints during migration
PRAGMA foreign_keys = OFF;

-- Note: book_id columns should have been added in migration 006
-- Step 1: Populate book_id for existing data (idempotent - safe to run multiple times)
UPDATE pages SET book_id = (
    SELECT book_id FROM editions WHERE editions.id = pages.edition_id
);
UPDATE items SET book_id = (
    SELECT book_id FROM editions WHERE editions.id = items.edition_id
);
UPDATE posts SET book_id = (
    SELECT book_id FROM editions WHERE editions.id = posts.edition_id
);

-- Step 3: Recreate editions table with composite primary key
-- First, clean up any partial migration artifacts
DROP TABLE IF EXISTS editions_new;
DROP TABLE IF EXISTS pages_new;
DROP TABLE IF EXISTS items_new;
DROP TABLE IF EXISTS posts_new;

CREATE TABLE editions_new (
    book_id TEXT NOT NULL,
    id TEXT NOT NULL,
    label TEXT NOT NULL,
    edition_order INTEGER NOT NULL,
    page_count_hint INTEGER,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now')),
    PRIMARY KEY (book_id, id),
    FOREIGN KEY (book_id) REFERENCES books(id)
);

INSERT INTO editions_new (book_id, id, label, edition_order, page_count_hint, created_at, updated_at)
SELECT book_id, id, label, edition_order, page_count_hint, created_at, updated_at
FROM editions;

DROP TABLE editions;
ALTER TABLE editions_new RENAME TO editions;

CREATE INDEX idx_editions_book_id ON editions(book_id);

-- Step 4: Recreate pages table with composite foreign key
CREATE TABLE pages_new (
    book_id TEXT NOT NULL,
    edition_id TEXT NOT NULL,
    page_norm TEXT NOT NULL,
    page_label TEXT NOT NULL,
    page_sort INTEGER,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now')),
    PRIMARY KEY (book_id, edition_id, page_norm),
    FOREIGN KEY (book_id, edition_id) REFERENCES editions(book_id, id)
);

INSERT INTO pages_new (book_id, edition_id, page_norm, page_label, page_sort, created_at, updated_at)
SELECT book_id, edition_id, page_norm, page_label, page_sort, created_at, updated_at
FROM pages;

DROP TABLE pages;
ALTER TABLE pages_new RENAME TO pages;

-- Step 5: Recreate items table with composite foreign keys
CREATE TABLE items_new (
    id TEXT PRIMARY KEY,
    book_id TEXT NOT NULL,
    edition_id TEXT NOT NULL,
    page_norm TEXT NOT NULL,
    item_type TEXT NOT NULL CHECK(item_type IN ('erratum', 'reference')),
    body TEXT NOT NULL,
    location TEXT,
    correction TEXT,
    note TEXT,
    is_fixed INTEGER NOT NULL DEFAULT 0,
    fixed_from_edition_id TEXT,
    created_by TEXT,
    updated_by TEXT,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now')),
    FOREIGN KEY (book_id, edition_id) REFERENCES editions(book_id, id),
    FOREIGN KEY (book_id, fixed_from_edition_id) REFERENCES editions(book_id, id)
);

INSERT INTO items_new (id, book_id, edition_id, page_norm, item_type, body, location, correction, note, is_fixed, fixed_from_edition_id, created_by, updated_by, created_at, updated_at)
SELECT id, book_id, edition_id, page_norm, item_type, body, NULL, NULL, NULL, is_fixed, fixed_from_edition_id, created_by, updated_by, created_at, updated_at
FROM items;

DROP TABLE items;
ALTER TABLE items_new RENAME TO items;

CREATE INDEX idx_items_edition_page ON items(book_id, edition_id, page_norm);
CREATE INDEX idx_items_type ON items(item_type);

-- Step 6: Recreate posts table with composite foreign key
CREATE TABLE posts_new (
    id TEXT PRIMARY KEY,
    book_id TEXT NOT NULL,
    edition_id TEXT NOT NULL,
    page_norm TEXT NOT NULL,
    item_id TEXT,
    body TEXT NOT NULL,
    created_by TEXT,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    FOREIGN KEY (book_id, edition_id) REFERENCES editions(book_id, id),
    FOREIGN KEY (item_id) REFERENCES items(id)
);

INSERT INTO posts_new (id, book_id, edition_id, page_norm, item_id, body, created_by, created_at)
SELECT id, book_id, edition_id, page_norm, item_id, body, created_by, created_at
FROM posts;

DROP TABLE posts;
ALTER TABLE posts_new RENAME TO posts;

CREATE INDEX idx_posts_edition_page ON posts(book_id, edition_id, page_norm);
CREATE INDEX idx_posts_item ON posts(item_id);

-- Re-enable foreign key constraints
PRAGMA foreign_keys = ON;
