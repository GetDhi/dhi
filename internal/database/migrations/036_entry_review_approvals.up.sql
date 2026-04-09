CREATE TABLE IF NOT EXISTS entry_review_approvals (
  entry_id TEXT NOT NULL REFERENCES entries(id) ON DELETE CASCADE,
  space_id TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
  collection_id TEXT NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
  user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  approved_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (entry_id, user_id)
);

CREATE INDEX IF NOT EXISTS entry_review_approvals_space_entry_idx
  ON entry_review_approvals (space_id, entry_id, approved_at DESC);

CREATE INDEX IF NOT EXISTS entry_review_approvals_user_idx
  ON entry_review_approvals (user_id, approved_at DESC);
