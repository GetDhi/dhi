CREATE TABLE IF NOT EXISTS role_scopes (
    id TEXT PRIMARY KEY,
    space_id TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
    role_name TEXT NOT NULL,
    collection_name TEXT NOT NULL,
    permissions JSONB NOT NULL DEFAULT '{}'::jsonb,
    field_access JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (space_id, role_name, collection_name)
);

CREATE INDEX IF NOT EXISTS role_scopes_space_role_idx ON role_scopes(space_id, role_name);
