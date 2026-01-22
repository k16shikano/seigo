-- Migration 008: Add multi-field support for erratum items
-- Note: Columns now included in migration 007 for new databases
-- For existing databases, these columns were added via ALTER TABLE
-- This migration is kept for compatibility
CREATE TABLE IF NOT EXISTS _migration_008_marker (applied INTEGER);
INSERT OR IGNORE INTO _migration_008_marker VALUES (1);
SELECT 1;
