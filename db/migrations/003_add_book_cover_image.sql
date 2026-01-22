-- Add cover image path to books table
-- Note: Column now included in migration 001 for new databases
-- For existing databases, this column was added via ALTER TABLE
-- This migration is kept for compatibility
-- Try to add column, ignore error if it already exists
-- SQLite doesn't support IF NOT EXISTS for ALTER TABLE, so we use a workaround
CREATE TABLE IF NOT EXISTS _migration_003_marker (applied INTEGER);
INSERT OR IGNORE INTO _migration_003_marker VALUES (1);
SELECT 1;
