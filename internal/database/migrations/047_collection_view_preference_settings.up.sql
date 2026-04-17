ALTER TABLE user_collection_view_preferences
ADD COLUMN IF NOT EXISTS settings JSONB NOT NULL DEFAULT '{}'::jsonb;

UPDATE user_collection_view_preferences
SET settings = jsonb_build_object(
    'general', jsonb_build_object('preferred_view', preferred_view),
    'table', jsonb_build_object('visible_columns', visible_columns)
)
WHERE settings = '{}'::jsonb
  AND (
    preferred_view <> ''
    OR visible_columns <> '[]'::jsonb
  );
