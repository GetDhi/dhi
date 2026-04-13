CREATE TABLE IF NOT EXISTS document_collaboration_sessions (
  space_id TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
  collection_name TEXT NOT NULL,
  entry_id TEXT NOT NULL REFERENCES entries(id) ON DELETE CASCADE,
  field_name TEXT NOT NULL,
  locale TEXT NOT NULL DEFAULT '',
  session_key TEXT NOT NULL,
  document JSONB NOT NULL DEFAULT '{}'::jsonb,
  version INTEGER NOT NULL DEFAULT 1,
  updated_by TEXT REFERENCES users(id) ON DELETE SET NULL,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (space_id, collection_name, entry_id, field_name, locale)
);

CREATE INDEX IF NOT EXISTS idx_document_collaboration_sessions_entry
  ON document_collaboration_sessions (space_id, collection_name, entry_id);

CREATE INDEX IF NOT EXISTS idx_document_collaboration_sessions_session_key
  ON document_collaboration_sessions (session_key);
