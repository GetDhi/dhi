CREATE TABLE static_builds (
    id TEXT PRIMARY KEY,
    space_id TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
    status TEXT NOT NULL CHECK (status IN ('building','success','error')),
    options JSONB NOT NULL,
    pages INTEGER NOT NULL DEFAULT 0,
    assets INTEGER NOT NULL DEFAULT 0,
    size BIGINT NOT NULL DEFAULT 0,
    duration_ms BIGINT NOT NULL DEFAULT 0,
    error TEXT NOT NULL DEFAULT '',
    archive BYTEA,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at TIMESTAMPTZ
);
CREATE INDEX static_builds_space ON static_builds(space_id, created_at DESC);
CREATE UNIQUE INDEX static_builds_running ON static_builds(space_id) WHERE status='building';

CREATE TABLE static_deploy_targets (
    id TEXT PRIMARY KEY,
    space_id TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    provider TEXT NOT NULL CHECK (provider IN ('cloudflare','netlify','vercel')),
    project TEXT NOT NULL,
    account TEXT NOT NULL DEFAULT '',
    site_url TEXT NOT NULL,
    token_ciphertext TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE static_deployments (
    id TEXT PRIMARY KEY,
    space_id TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
    build_id TEXT NOT NULL REFERENCES static_builds(id) ON DELETE CASCADE,
    target_id TEXT REFERENCES static_deploy_targets(id) ON DELETE SET NULL,
    target_name TEXT NOT NULL,
    provider TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('deploying','success','error')),
    provider_id TEXT NOT NULL DEFAULT '',
    url TEXT NOT NULL DEFAULT '',
    error TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at TIMESTAMPTZ
);
CREATE INDEX static_deployments_space ON static_deployments(space_id, created_at DESC);
CREATE UNIQUE INDEX static_deployments_running ON static_deployments(target_id) WHERE status='deploying';
