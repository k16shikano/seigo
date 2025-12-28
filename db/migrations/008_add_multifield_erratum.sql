-- Migration 008: Add multi-field support for erratum items
-- This migration adds location, correction, and note fields to support
-- checkbox-based splitting of erratum items.

-- Add new columns for erratum multi-field structure
-- All fields are nullable for backward compatibility
ALTER TABLE items ADD COLUMN location TEXT;
ALTER TABLE items ADD COLUMN correction TEXT;
ALTER TABLE items ADD COLUMN note TEXT;

-- Note: The body field is retained for reference items and backward compatibility
-- For erratum items created after migration, location/correction/note will be used
-- For reference items, body will continue to be used
