-- users table for GitHub OAuth
CREATE TABLE IF NOT EXISTS users (
    github_id TEXT PRIMARY KEY,
    github_username TEXT NOT NULL,
    github_name TEXT,
    github_avatar_url TEXT,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);

-- book_admins table for per-book administrators
CREATE TABLE IF NOT EXISTS book_admins (
    book_id TEXT NOT NULL,
    github_id TEXT NOT NULL,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    PRIMARY KEY (book_id, github_id),
    FOREIGN KEY (book_id) REFERENCES books(id),
    FOREIGN KEY (github_id) REFERENCES users(github_id)
);

CREATE INDEX IF NOT EXISTS idx_book_admins_book ON book_admins(book_id);
CREATE INDEX IF NOT EXISTS idx_book_admins_user ON book_admins(github_id);
