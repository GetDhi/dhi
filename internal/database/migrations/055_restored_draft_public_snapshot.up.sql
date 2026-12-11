-- A restored working draft can retain its existing live snapshot. Public readers
-- consume this projection, while admin readers continue to see the working entry.
CREATE VIEW published_entries AS
SELECT e.id, e.space_id, e.collection_id,
       CASE WHEN v.id IS NOT NULL THEN v.translation_key ELSE e.translation_key END AS translation_key,
       CASE WHEN v.id IS NOT NULL THEN v.data ELSE e.data END AS data,
       'published'::text AS status,
       CASE WHEN v.id IS NOT NULL THEN v.locale ELSE e.locale END AS locale,
       CASE WHEN v.id IS NOT NULL THEN v.slug ELSE e.slug END AS slug,
       e.created_by,
       CASE WHEN v.id IS NOT NULL THEN v.created_by ELSE e.updated_by END AS updated_by,
       CASE WHEN v.id IS NOT NULL THEN v.published_at ELSE e.published_at END AS published_at,
       e.created_at,
       CASE WHEN v.id IS NOT NULL THEN v.created_at ELSE e.updated_at END AS updated_at,
       CASE WHEN v.id IS NOT NULL THEN v.version ELSE e.current_version END AS current_version,
       NULL::timestamptz AS scheduled_at,
       CASE WHEN v.id IS NOT NULL THEN v.comment_mode ELSE e.comment_mode END AS comment_mode
FROM entries e
LEFT JOIN LATERAL (
    SELECT id, translation_key, data, locale, slug, created_by, published_at,
           created_at, version, comment_mode
    FROM entry_versions
    WHERE entry_id = e.id AND status = 'published'
    ORDER BY version DESC
    LIMIT 1
) v ON e.status IN ('draft', 'scheduled') AND e.published_at IS NOT NULL
WHERE e.status = 'published' OR v.id IS NOT NULL;
