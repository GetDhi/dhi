ALTER TABLE entries
ADD COLUMN IF NOT EXISTS translation_key TEXT;

UPDATE entries
SET translation_key = id
WHERE translation_key IS NULL OR translation_key = '';

ALTER TABLE entries
ALTER COLUMN translation_key SET NOT NULL;

ALTER TABLE entry_versions
ADD COLUMN IF NOT EXISTS translation_key TEXT;

UPDATE entry_versions ev
SET translation_key = e.translation_key
FROM entries e
WHERE e.id = ev.entry_id
  AND (ev.translation_key IS NULL OR ev.translation_key = '');

ALTER TABLE entry_versions
ALTER COLUMN translation_key SET NOT NULL;

DROP INDEX IF EXISTS entries_space_collection_slug_locale_key;
CREATE UNIQUE INDEX IF NOT EXISTS entries_space_collection_slug_locale_key ON entries(space_id, collection_id, slug, locale);
CREATE UNIQUE INDEX IF NOT EXISTS entries_space_collection_translation_locale_key ON entries(space_id, collection_id, translation_key, locale);
CREATE INDEX IF NOT EXISTS entries_translation_key_idx ON entries(space_id, collection_id, translation_key);
CREATE INDEX IF NOT EXISTS entry_versions_translation_key_idx ON entry_versions(entry_id, translation_key, version DESC);
