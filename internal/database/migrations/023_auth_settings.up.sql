CREATE TABLE IF NOT EXISTS auth_settings (
    id TEXT PRIMARY KEY,
    session_ttl_hours INTEGER NOT NULL,
    password_min_length INTEGER NOT NULL,
    require_uppercase BOOLEAN NOT NULL DEFAULT FALSE,
    require_numbers BOOLEAN NOT NULL DEFAULT FALSE,
    require_special BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO auth_settings (
    id,
    session_ttl_hours,
    password_min_length,
    require_uppercase,
    require_numbers,
    require_special,
    updated_at
)
VALUES ('default', 720, 10, FALSE, FALSE, FALSE, NOW())
ON CONFLICT (id) DO NOTHING;
