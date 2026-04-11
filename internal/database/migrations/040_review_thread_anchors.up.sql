ALTER TABLE review_threads
  ADD COLUMN IF NOT EXISTS anchor_json JSONB;

CREATE INDEX IF NOT EXISTS review_threads_anchor_idx
  ON review_threads (entry_id)
  WHERE anchor_json IS NOT NULL;
