ALTER TABLE comments
ADD COLUMN IF NOT EXISTS author_user_id TEXT REFERENCES users(id) ON DELETE SET NULL,
ADD COLUMN IF NOT EXISTS author_ip_hash TEXT NOT NULL DEFAULT '',
ADD COLUMN IF NOT EXISTS user_agent TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS comments_space_entry_author_user_idx
  ON comments(space_id, entry_id, author_user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS comments_space_entry_author_ip_idx
  ON comments(space_id, entry_id, author_ip_hash, created_at DESC);

CREATE INDEX IF NOT EXISTS comments_space_entry_author_email_idx
  ON comments(space_id, entry_id, author_email, created_at DESC);
