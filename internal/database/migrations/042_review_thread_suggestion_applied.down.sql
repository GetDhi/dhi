ALTER TABLE review_threads
DROP COLUMN IF EXISTS suggestion_applied_at,
DROP COLUMN IF EXISTS suggestion_applied_by;
