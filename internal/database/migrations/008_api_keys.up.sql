CREATE TABLE IF NOT EXISTS api_keys (
    id TEXT PRIMARY KEY,
    space_id TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    token_hash TEXT NOT NULL UNIQUE,
    role TEXT NOT NULL,
    read_only BOOLEAN NOT NULL DEFAULT FALSE,
    allowed_collections JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_by TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    last_used_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS api_keys_space_id_idx ON api_keys(space_id);
CREATE INDEX IF NOT EXISTS api_keys_expires_at_idx ON api_keys(expires_at);
