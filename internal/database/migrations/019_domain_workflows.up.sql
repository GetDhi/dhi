ALTER TABLE domains
    ADD COLUMN IF NOT EXISTS verification_host TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS verification_value TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS health_status TEXT NOT NULL DEFAULT 'pending',
    ADD COLUMN IF NOT EXISTS health_message TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS last_checked_at TIMESTAMPTZ;

UPDATE domains
SET verification_host = CASE
        WHEN verification_host = '' THEN '_dhi-verify.' || domain
        ELSE verification_host
    END,
    verification_value = CASE
        WHEN verification_value = '' THEN 'dhi-domain-verification=legacy'
        ELSE verification_value
    END,
    health_status = CASE
        WHEN verified_at IS NOT NULL THEN 'healthy'
        ELSE 'pending'
    END,
    health_message = CASE
        WHEN verified_at IS NOT NULL THEN 'Domain was verified before workflow tracking was added.'
        ELSE 'Add the verification TXT record, then run verification.'
    END
WHERE TRUE;
