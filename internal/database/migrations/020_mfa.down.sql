DROP TABLE IF EXISTS mfa_login_challenges;
DROP TABLE IF EXISTS mfa_setup_tokens;

ALTER TABLE users
    DROP COLUMN IF EXISTS mfa_backup_code_hashes,
    DROP COLUMN IF EXISTS mfa_secret_ciphertext,
    DROP COLUMN IF EXISTS mfa_enabled;
