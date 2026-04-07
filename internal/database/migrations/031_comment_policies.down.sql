DROP INDEX IF EXISTS comments_space_entry_author_email_idx;
DROP INDEX IF EXISTS comments_space_entry_author_ip_idx;
DROP INDEX IF EXISTS comments_space_entry_author_user_idx;

ALTER TABLE comments
DROP COLUMN IF EXISTS user_agent,
DROP COLUMN IF EXISTS author_ip_hash,
DROP COLUMN IF EXISTS author_user_id;
