DROP INDEX IF EXISTS entries_comment_mode_idx;

ALTER TABLE entry_versions
DROP COLUMN IF EXISTS comment_mode;

ALTER TABLE entries
DROP COLUMN IF EXISTS comment_mode;
