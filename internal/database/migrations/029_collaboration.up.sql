CREATE TABLE entry_leases (
  space_id TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
  collection_name TEXT NOT NULL,
  entry_id TEXT NOT NULL REFERENCES entries(id) ON DELETE CASCADE,
  user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  acquired_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  renewed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  expires_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (space_id, entry_id)
);

CREATE INDEX entry_leases_space_expires_idx
  ON entry_leases (space_id, expires_at DESC);

CREATE INDEX entry_leases_session_idx
  ON entry_leases (session_id);
