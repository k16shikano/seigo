-- Add metadata columns to books table
-- Also add book_id columns to pages, items, and posts tables (needed for migration 007)

-- Add book_id column to pages table (needed for migration 007)
ALTER TABLE pages ADD COLUMN book_id TEXT;

-- Add book_id column to items table (needed for migration 007)
ALTER TABLE items ADD COLUMN book_id TEXT;

-- Add book_id column to posts table (needed for migration 007)
ALTER TABLE posts ADD COLUMN book_id TEXT;

-- Note: Other metadata columns (author, publisher_url, isbn, description, cover_image_path, slack_webhook_url)
-- are now included in migration 001 for new databases
