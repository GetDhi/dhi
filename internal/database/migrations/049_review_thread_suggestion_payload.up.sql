ALTER TABLE review_threads
ADD COLUMN IF NOT EXISTS suggestion_payload_json JSONB;
