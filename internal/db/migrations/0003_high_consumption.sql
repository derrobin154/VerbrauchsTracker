-- Warn when consumption is this many percent above usual, or 0 for never.
ALTER TABLE meters ADD COLUMN warn_pct integer NOT NULL DEFAULT 50 CHECK (warn_pct BETWEEN 0 AND 1000);
