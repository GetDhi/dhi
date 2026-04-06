CREATE TABLE IF NOT EXISTS form_submissions (
    entry_id TEXT PRIMARY KEY REFERENCES entries(id) ON DELETE CASCADE,
    space_id TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
    collection_id TEXT NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    submitted_ip TEXT NOT NULL DEFAULT '',
    submitted_user_agent TEXT NOT NULL DEFAULT '',
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS form_submissions_space_submitted_at_idx
    ON form_submissions (space_id, submitted_at DESC);

CREATE INDEX IF NOT EXISTS form_submissions_collection_submitted_at_idx
    ON form_submissions (collection_id, submitted_at DESC);
