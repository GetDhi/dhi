CREATE TABLE IF NOT EXISTS organizations (
    id TEXT PRIMARY KEY,
    slug TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO organizations (id, slug, name, description, created_at, updated_at)
SELECT 'org_default', 'default', 'Default Organization', '', NOW(), NOW()
WHERE EXISTS (SELECT 1 FROM users)
  AND NOT EXISTS (SELECT 1 FROM organizations);

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS organization_id TEXT REFERENCES organizations(id) ON DELETE CASCADE;

UPDATE users
SET organization_id = 'org_default'
WHERE organization_id IS NULL;

ALTER TABLE users
    ALTER COLUMN organization_id SET NOT NULL;

ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_email_key;

CREATE UNIQUE INDEX IF NOT EXISTS users_organization_email_idx
    ON users (organization_id, email);

ALTER TABLE sessions
    ADD COLUMN IF NOT EXISTS organization_id TEXT REFERENCES organizations(id) ON DELETE CASCADE;

UPDATE sessions s
SET organization_id = u.organization_id
FROM users u
WHERE s.user_id = u.id
  AND s.organization_id IS NULL;

ALTER TABLE sessions
    ALTER COLUMN organization_id SET NOT NULL;

CREATE INDEX IF NOT EXISTS sessions_organization_id_idx ON sessions(organization_id);

ALTER TABLE spaces
    ADD COLUMN IF NOT EXISTS organization_id TEXT REFERENCES organizations(id) ON DELETE CASCADE;

UPDATE spaces
SET organization_id = 'org_default'
WHERE organization_id IS NULL;

ALTER TABLE spaces
    ALTER COLUMN organization_id SET NOT NULL;

ALTER TABLE spaces
    DROP CONSTRAINT IF EXISTS spaces_slug_key;

CREATE UNIQUE INDEX IF NOT EXISTS spaces_organization_slug_idx
    ON spaces (organization_id, slug);

CREATE UNIQUE INDEX IF NOT EXISTS spaces_slug_global_idx
    ON spaces (slug);

ALTER TABLE auth_settings
    ADD COLUMN IF NOT EXISTS organization_id TEXT REFERENCES organizations(id) ON DELETE CASCADE;

UPDATE auth_settings
SET organization_id = 'org_default'
WHERE organization_id IS NULL;

ALTER TABLE auth_settings
    ALTER COLUMN organization_id SET NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS auth_settings_organization_id_idx
    ON auth_settings (organization_id);

ALTER TABLE oauth_providers
    ADD COLUMN IF NOT EXISTS organization_id TEXT REFERENCES organizations(id) ON DELETE CASCADE;

UPDATE oauth_providers
SET organization_id = 'org_default'
WHERE organization_id IS NULL;

ALTER TABLE oauth_providers
    ALTER COLUMN organization_id SET NOT NULL;

ALTER TABLE oauth_providers
    DROP CONSTRAINT IF EXISTS oauth_providers_pkey;

ALTER TABLE oauth_providers
    ADD PRIMARY KEY (organization_id, provider);

ALTER TABLE oauth_accounts
    ADD COLUMN IF NOT EXISTS organization_id TEXT REFERENCES organizations(id) ON DELETE CASCADE;

UPDATE oauth_accounts oa
SET organization_id = u.organization_id
FROM users u
WHERE oa.user_id = u.id
  AND oa.organization_id IS NULL;

ALTER TABLE oauth_accounts
    ALTER COLUMN organization_id SET NOT NULL;

ALTER TABLE oauth_accounts
    DROP CONSTRAINT IF EXISTS oauth_accounts_pkey;

ALTER TABLE oauth_accounts
    ADD PRIMARY KEY (organization_id, provider, provider_user_id);

DROP INDEX IF EXISTS oauth_accounts_user_provider_idx;

CREATE UNIQUE INDEX IF NOT EXISTS oauth_accounts_user_provider_idx
    ON oauth_accounts (user_id, provider);

ALTER TABLE oauth_states
    ADD COLUMN IF NOT EXISTS organization_id TEXT REFERENCES organizations(id) ON DELETE CASCADE;

UPDATE oauth_states
SET organization_id = 'org_default'
WHERE organization_id IS NULL;

ALTER TABLE oauth_states
    ALTER COLUMN organization_id SET NOT NULL;

CREATE INDEX IF NOT EXISTS oauth_states_organization_id_idx ON oauth_states(organization_id);

CREATE TABLE IF NOT EXISTS organization_templates (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    settings JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
