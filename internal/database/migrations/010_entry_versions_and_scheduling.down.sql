DROP TABLE IF EXISTS entry_versions;

DROP INDEX IF EXISTS entries_scheduled_at_idx;

ALTER TABLE entries
DROP COLUMN IF EXISTS current_version,
DROP COLUMN IF EXISTS scheduled_at;
