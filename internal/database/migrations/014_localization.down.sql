DROP INDEX IF EXISTS entry_versions_translation_key_idx;
DROP INDEX IF EXISTS entries_translation_key_idx;
DROP INDEX IF EXISTS entries_space_collection_translation_locale_key;

ALTER TABLE entry_versions
DROP COLUMN IF EXISTS translation_key;

ALTER TABLE entries
DROP COLUMN IF EXISTS translation_key;

CREATE UNIQUE INDEX IF NOT EXISTS entries_space_collection_slug_locale_key ON entries(space_id, collection_id, slug, locale);
