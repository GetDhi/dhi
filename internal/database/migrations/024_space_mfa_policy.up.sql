CREATE TABLE IF NOT EXISTS space_auth_policies (
    space_id TEXT PRIMARY KEY REFERENCES spaces(id) ON DELETE CASCADE,
    mfa_mode TEXT NOT NULL DEFAULT 'optional',
    required_roles JSONB NOT NULL DEFAULT '[]'::jsonb,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT space_auth_policies_mfa_mode_check
        CHECK (mfa_mode IN ('optional', 'admins_and_above', 'selected_roles', 'all_members'))
);

CREATE TABLE IF NOT EXISTS space_member_auth_overrides (
    space_id TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    mfa_override TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (space_id, user_id),
    CONSTRAINT space_member_auth_overrides_mode_check
        CHECK (mfa_override IN ('inherit', 'required', 'not_required'))
);

CREATE TABLE IF NOT EXISTS mfa_enrollment_tokens (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    redirect_path TEXT NOT NULL DEFAULT '/admin/',
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    consumed_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS space_member_auth_overrides_user_idx
    ON space_member_auth_overrides(user_id);

CREATE INDEX IF NOT EXISTS mfa_enrollment_tokens_user_idx
    ON mfa_enrollment_tokens(user_id);
