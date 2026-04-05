ALTER TABLE domains
    DROP COLUMN IF EXISTS verification_host,
    DROP COLUMN IF EXISTS verification_value,
    DROP COLUMN IF EXISTS health_status,
    DROP COLUMN IF EXISTS health_message,
    DROP COLUMN IF EXISTS last_checked_at;
