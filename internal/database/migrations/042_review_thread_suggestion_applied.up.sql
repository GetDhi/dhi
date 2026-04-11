ALTER TABLE review_threads
ADD COLUMN IF NOT EXISTS suggestion_applied_by TEXT REFERENCES users(id) ON DELETE SET NULL,
ADD COLUMN IF NOT EXISTS suggestion_applied_at TIMESTAMPTZ;
