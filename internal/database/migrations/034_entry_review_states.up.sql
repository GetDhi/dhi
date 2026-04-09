CREATE TABLE IF NOT EXISTS entry_review_states (
  entry_id TEXT PRIMARY KEY REFERENCES entries(id) ON DELETE CASCADE,
  space_id TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
  collection_id TEXT NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
  status TEXT NOT NULL DEFAULT 'drafting',
  requested_by TEXT REFERENCES users(id) ON DELETE SET NULL,
  requested_at TIMESTAMPTZ,
  approved_by TEXT REFERENCES users(id) ON DELETE SET NULL,
  approved_at TIMESTAMPTZ,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT entry_review_states_status_check CHECK (status IN ('drafting', 'in_review', 'approved', 'changes_requested'))
);

CREATE INDEX IF NOT EXISTS entry_review_states_space_status_idx
  ON entry_review_states (space_id, status, updated_at DESC);

CREATE INDEX IF NOT EXISTS entry_review_states_collection_status_idx
  ON entry_review_states (collection_id, status, updated_at DESC);
