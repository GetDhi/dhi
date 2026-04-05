ALTER TABLE users
    ADD COLUMN IF NOT EXISTS mfa_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS mfa_secret_ciphertext TEXT,
    ADD COLUMN IF NOT EXISTS mfa_backup_code_hashes JSONB NOT NULL DEFAULT '[]'::jsonb;

CREATE TABLE IF NOT EXISTS mfa_setup_tokens (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    secret_ciphertext TEXT NOT NULL,
    backup_code_hashes JSONB NOT NULL DEFAULT '[]'::jsonb,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    consumed_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS mfa_setup_tokens_user_id_idx ON mfa_setup_tokens(user_id);
CREATE INDEX IF NOT EXISTS mfa_setup_tokens_expires_at_idx ON mfa_setup_tokens(expires_at);

CREATE TABLE IF NOT EXISTS mfa_login_challenges (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    consumed_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS mfa_login_challenges_user_id_idx ON mfa_login_challenges(user_id);
CREATE INDEX IF NOT EXISTS mfa_login_challenges_expires_at_idx ON mfa_login_challenges(expires_at);
