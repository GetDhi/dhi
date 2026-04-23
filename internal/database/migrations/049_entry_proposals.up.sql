DROP TABLE IF EXISTS entry_contribution_decisions;
DROP TABLE IF EXISTS entry_contribution_states;

CREATE TABLE IF NOT EXISTS entry_proposals (
  id TEXT PRIMARY KEY,
  space_id TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
  collection_id TEXT NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
  entry_id TEXT NOT NULL REFERENCES entries(id) ON DELETE CASCADE,
  title TEXT NOT NULL,
  note TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'not_submitted',
  data JSONB NOT NULL DEFAULT '{}'::jsonb,
  base_entry_version INTEGER NOT NULL,
  base_entry_updated_at TIMESTAMPTZ NOT NULL,
  created_by TEXT REFERENCES users(id) ON DELETE SET NULL,
  submitted_by TEXT REFERENCES users(id) ON DELETE SET NULL,
  submitted_at TIMESTAMPTZ,
  decided_by TEXT REFERENCES users(id) ON DELETE SET NULL,
  decided_at TIMESTAMPTZ,
  rejection_reason TEXT NOT NULL DEFAULT '',
  merged_entry_version INTEGER,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT entry_proposals_status_check CHECK (status IN ('not_submitted', 'submitted', 'merged', 'rejected'))
);

CREATE INDEX IF NOT EXISTS entry_proposals_space_status_idx
  ON entry_proposals (space_id, status, updated_at DESC);

CREATE INDEX IF NOT EXISTS entry_proposals_collection_status_idx
  ON entry_proposals (collection_id, status, updated_at DESC);

CREATE INDEX IF NOT EXISTS entry_proposals_entry_updated_idx
  ON entry_proposals (entry_id, updated_at DESC);

CREATE TABLE IF NOT EXISTS entry_proposal_events (
  id TEXT PRIMARY KEY,
  proposal_id TEXT NOT NULL REFERENCES entry_proposals(id) ON DELETE CASCADE,
  entry_id TEXT NOT NULL REFERENCES entries(id) ON DELETE CASCADE,
  space_id TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
  collection_id TEXT NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
  actor_user_id TEXT REFERENCES users(id) ON DELETE SET NULL,
  from_status TEXT,
  to_status TEXT NOT NULL CHECK (to_status IN ('not_submitted', 'submitted', 'merged', 'rejected')),
  note TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS entry_proposal_events_proposal_created_idx
  ON entry_proposal_events (proposal_id, created_at DESC);
