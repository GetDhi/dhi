DROP INDEX IF EXISTS review_threads_anchor_idx;

ALTER TABLE review_threads
  DROP COLUMN IF EXISTS anchor_json;
