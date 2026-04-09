CREATE TABLE IF NOT EXISTS review_threads (
  id TEXT PRIMARY KEY,
  space_id TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
  collection_id TEXT NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
  entry_id TEXT NOT NULL REFERENCES entries(id) ON DELETE CASCADE,
  field_name TEXT NOT NULL DEFAULT '',
  locale TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'open',
  created_by TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  resolved_by TEXT REFERENCES users(id) ON DELETE SET NULL,
  resolved_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT review_threads_status_check CHECK (status IN ('open', 'resolved'))
);

CREATE INDEX IF NOT EXISTS review_threads_entry_idx
  ON review_threads (entry_id, created_at DESC);

CREATE INDEX IF NOT EXISTS review_threads_space_status_idx
  ON review_threads (space_id, status, updated_at DESC);

CREATE TABLE IF NOT EXISTS review_thread_messages (
  id TEXT PRIMARY KEY,
  thread_id TEXT NOT NULL REFERENCES review_threads(id) ON DELETE CASCADE,
  user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  body TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS review_thread_messages_thread_idx
  ON review_thread_messages (thread_id, created_at ASC);
