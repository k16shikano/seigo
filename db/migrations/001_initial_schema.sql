-- books table
CREATE TABLE IF NOT EXISTS books (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    author TEXT,
    publisher_url TEXT,
    isbn TEXT,
    description TEXT,
    cover_image_path TEXT,
    slack_webhook_url TEXT,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);

-- editions table
CREATE TABLE IF NOT EXISTS editions (
    id TEXT PRIMARY KEY,
    book_id TEXT NOT NULL,
    label TEXT NOT NULL,
    edition_order INTEGER NOT NULL,
    page_count_hint INTEGER,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now')),
    FOREIGN KEY (book_id) REFERENCES books(id)
);

CREATE INDEX IF NOT EXISTS idx_editions_book_id ON editions(book_id);

-- pages table
CREATE TABLE IF NOT EXISTS pages (
    edition_id TEXT NOT NULL,
    page_norm TEXT NOT NULL,
    page_label TEXT NOT NULL,
    page_sort INTEGER,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now')),
    PRIMARY KEY (edition_id, page_norm),
    FOREIGN KEY (edition_id) REFERENCES editions(id)
);

-- items table
CREATE TABLE IF NOT EXISTS items (
    id TEXT PRIMARY KEY,
    edition_id TEXT NOT NULL,
    page_norm TEXT NOT NULL,
    item_type TEXT NOT NULL CHECK(item_type IN ('erratum', 'reference')),
    body TEXT NOT NULL,
    is_fixed INTEGER NOT NULL DEFAULT 0,
    fixed_from_edition_id TEXT,
    created_by TEXT,
    updated_by TEXT,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now')),
    FOREIGN KEY (edition_id) REFERENCES editions(id),
    FOREIGN KEY (fixed_from_edition_id) REFERENCES editions(id)
);

CREATE INDEX IF NOT EXISTS idx_items_edition_page ON items(edition_id, page_norm);
CREATE INDEX IF NOT EXISTS idx_items_type ON items(item_type);

-- posts table
CREATE TABLE IF NOT EXISTS posts (
    id TEXT PRIMARY KEY,
    edition_id TEXT NOT NULL,
    page_norm TEXT NOT NULL,
    item_id TEXT,
    body TEXT NOT NULL,
    created_by TEXT,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    FOREIGN KEY (edition_id) REFERENCES editions(id),
    FOREIGN KEY (item_id) REFERENCES items(id)
);

CREATE INDEX IF NOT EXISTS idx_posts_edition_page ON posts(edition_id, page_norm);
CREATE INDEX IF NOT EXISTS idx_posts_item ON posts(item_id);

-- links table
CREATE TABLE IF NOT EXISTS links (
    id TEXT PRIMARY KEY,
    target_type TEXT NOT NULL CHECK(target_type IN ('item', 'page')),
    target_id TEXT NOT NULL,
    url TEXT NOT NULL,
    label TEXT,
    created_by TEXT,
    created_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX IF NOT EXISTS idx_links_target ON links(target_type, target_id);
