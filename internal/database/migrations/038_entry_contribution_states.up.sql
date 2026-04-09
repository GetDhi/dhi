CREATE TABLE IF NOT EXISTS entry_contribution_states (
  entry_id TEXT PRIMARY KEY REFERENCES entries(id) ON DELETE CASCADE,
  space_id TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
  collection_id TEXT NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
  status TEXT NOT NULL,
  submitted_by TEXT REFERENCES users(id) ON DELETE SET NULL,
  submitted_at TIMESTAMPTZ,
  decided_by TEXT REFERENCES users(id) ON DELETE SET NULL,
  decided_at TIMESTAMPTZ,
  decision_note TEXT,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT entry_contribution_states_status_check CHECK (status IN ('proposed', 'accepted', 'rejected'))
);

CREATE INDEX IF NOT EXISTS entry_contribution_states_space_status_idx
  ON entry_contribution_states (space_id, status, updated_at DESC);

CREATE INDEX IF NOT EXISTS entry_contribution_states_collection_status_idx
  ON entry_contribution_states (collection_id, status, updated_at DESC);
