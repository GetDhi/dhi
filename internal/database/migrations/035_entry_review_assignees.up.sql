CREATE TABLE IF NOT EXISTS entry_review_assignees (
  entry_id TEXT NOT NULL REFERENCES entries(id) ON DELETE CASCADE,
  space_id TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
  collection_id TEXT NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
  user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  assigned_by TEXT REFERENCES users(id) ON DELETE SET NULL,
  assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (entry_id, user_id)
);

CREATE INDEX IF NOT EXISTS entry_review_assignees_space_user_idx
  ON entry_review_assignees (space_id, user_id, assigned_at DESC);

CREATE INDEX IF NOT EXISTS entry_review_assignees_collection_user_idx
  ON entry_review_assignees (collection_id, user_id, assigned_at DESC);
