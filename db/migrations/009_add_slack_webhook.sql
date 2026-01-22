-- Add Slack webhook URL for book notifications
-- Note: Column now included in migration 001 for new databases
-- For existing databases, this column was added via ALTER TABLE
-- This migration is kept for compatibility
CREATE TABLE IF NOT EXISTS _migration_009_marker (applied INTEGER);
INSERT OR IGNORE INTO _migration_009_marker VALUES (1);
SELECT 1;
