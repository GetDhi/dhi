CREATE TABLE IF NOT EXISTS entry_translation_groups (
    space_id TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
    collection_id TEXT NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    translation_key TEXT NOT NULL,
    source_locale TEXT NOT NULL,
    created_entry_id TEXT REFERENCES entries(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (space_id, collection_id, translation_key)
);

CREATE INDEX IF NOT EXISTS idx_entry_translation_groups_created_entry
    ON entry_translation_groups(created_entry_id);

INSERT INTO entry_translation_groups (
    space_id,
    collection_id,
    translation_key,
    source_locale,
    created_entry_id,
    created_at,
    updated_at
)
SELECT DISTINCT ON (space_id, collection_id, translation_key)
    space_id,
    collection_id,
    translation_key,
    locale,
    id,
    created_at,
    created_at
FROM entries
WHERE COALESCE(translation_key, '') <> ''
ORDER BY space_id, collection_id, translation_key, created_at ASC, id ASC
ON CONFLICT (space_id, collection_id, translation_key) DO NOTHING;
