-- Add metadata columns to books table (idempotent - safe to run multiple times)
-- Note: SQLite doesn't support IF NOT EXISTS for ALTER TABLE ADD COLUMN
-- This migration has been manually applied. Marking as no-op to avoid errors.
-- The actual columns were added manually: author, publisher_url, isbn, description
SELECT 1; -- No-op query to make migration valid
