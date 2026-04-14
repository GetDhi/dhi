CREATE TABLE IF NOT EXISTS document_collab_checkpoints (
  space_id TEXT NOT NULL,
  collection_name TEXT NOT NULL,
  entry_id TEXT NOT NULL,
  field_name TEXT NOT NULL,
  locale TEXT NOT NULL DEFAULT '',
  session_key TEXT NOT NULL,
  snapshot BYTEA NOT NULL,
  last_seq BIGINT NOT NULL DEFAULT 0,
  updated_by TEXT,
  updated_by_name TEXT NOT NULL DEFAULT '',
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (space_id, collection_name, entry_id, field_name, locale)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_document_collab_checkpoints_session_key
  ON document_collab_checkpoints (session_key);

CREATE INDEX IF NOT EXISTS idx_document_collab_checkpoints_entry
  ON document_collab_checkpoints (space_id, collection_name, entry_id);

CREATE TABLE IF NOT EXISTS document_collab_updates (
  id BIGSERIAL PRIMARY KEY,
  space_id TEXT NOT NULL,
  collection_name TEXT NOT NULL,
  entry_id TEXT NOT NULL,
  field_name TEXT NOT NULL,
  locale TEXT NOT NULL DEFAULT '',
  session_key TEXT NOT NULL,
  client_id BIGINT NOT NULL DEFAULT 0,
  user_id TEXT NOT NULL DEFAULT '',
  user_name TEXT NOT NULL DEFAULT '',
  update_data BYTEA NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_document_collab_updates_session_seq
  ON document_collab_updates (session_key, id);

CREATE INDEX IF NOT EXISTS idx_document_collab_updates_entry
  ON document_collab_updates (space_id, collection_name, entry_id);
