ALTER TABLE entries
ADD COLUMN IF NOT EXISTS comment_mode TEXT NOT NULL DEFAULT 'inherit';

ALTER TABLE entry_versions
ADD COLUMN IF NOT EXISTS comment_mode TEXT NOT NULL DEFAULT 'inherit';

CREATE INDEX IF NOT EXISTS entries_comment_mode_idx ON entries(space_id, collection_id, comment_mode);
