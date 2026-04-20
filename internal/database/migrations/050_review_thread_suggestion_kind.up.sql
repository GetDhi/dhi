ALTER TABLE review_threads
ADD COLUMN IF NOT EXISTS suggestion_kind TEXT;

UPDATE review_threads
SET suggestion_kind = CASE
  WHEN suggestion_payload_json IS NOT NULL THEN 'format'
  WHEN anchor_json IS NOT NULL AND COALESCE(suggested_text, '') = '' THEN 'delete'
  WHEN anchor_json IS NOT NULL AND COALESCE((anchor_json->>'from')::int, 0) = COALESCE((anchor_json->>'to')::int, 0) THEN 'insert'
  WHEN anchor_json IS NOT NULL AND COALESCE(suggested_text, '') <> '' THEN 'replace'
  ELSE NULL
END
WHERE suggestion_kind IS NULL
  AND (suggestion_payload_json IS NOT NULL OR anchor_json IS NOT NULL);
