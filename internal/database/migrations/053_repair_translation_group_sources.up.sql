WITH first_entries AS (
    SELECT DISTINCT ON (space_id, collection_id, translation_key)
        space_id,
        collection_id,
        translation_key,
        id,
        locale,
        created_at
    FROM entries
    WHERE COALESCE(translation_key, '') <> ''
    ORDER BY space_id, collection_id, translation_key, created_at ASC, id ASC
),
groups_with_entries AS (
    SELECT
        g.space_id,
        g.collection_id,
        g.translation_key,
        COALESCE(created_entry.id, first_entries.id) AS source_entry_id,
        COALESCE(created_entry.locale, first_entries.locale, g.source_locale) AS source_locale
    FROM entry_translation_groups g
    LEFT JOIN entries created_entry ON created_entry.id = g.created_entry_id
    LEFT JOIN first_entries ON first_entries.space_id = g.space_id
        AND first_entries.collection_id = g.collection_id
        AND first_entries.translation_key = g.translation_key
)
UPDATE entry_translation_groups g
SET source_locale = groups_with_entries.source_locale,
    created_entry_id = COALESCE(g.created_entry_id, groups_with_entries.source_entry_id),
    updated_at = NOW()
FROM groups_with_entries
WHERE g.space_id = groups_with_entries.space_id
    AND g.collection_id = groups_with_entries.collection_id
    AND g.translation_key = groups_with_entries.translation_key
    AND (
        g.source_locale <> groups_with_entries.source_locale
        OR (g.created_entry_id IS NULL AND groups_with_entries.source_entry_id IS NOT NULL)
    );
