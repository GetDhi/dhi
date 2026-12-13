-- Empty optional values do not reserve a unique value. JSONB equality makes
-- numeric and structured values independent of object key ordering.
CREATE FUNCTION entry_unique_value(value JSONB) RETURNS JSONB
LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE AS $$
    SELECT CASE
        WHEN value IN ('null'::jsonb, '[]'::jsonb, '{}'::jsonb) THEN NULL
        WHEN jsonb_typeof(value) = 'string' THEN to_jsonb(NULLIF(btrim(value #>> '{}'), ''))
        ELSE value
    END;
$$;

CREATE FUNCTION enforce_entry_unique_fields() RETURNS trigger
LANGUAGE plpgsql VOLATILE AS $$
DECLARE
    definition JSONB;
    field JSONB;
    candidate JSONB;
    localized BOOLEAN;
BEGIN
    -- Keep the field rules stable while saving, without serializing unrelated values.
    SELECT schema INTO definition FROM collections WHERE id = NEW.collection_id FOR SHARE;
    FOR field IN SELECT item FROM jsonb_array_elements(COALESCE(definition->'fields', '[]'::jsonb)) item
                 WHERE item->>'unique' = 'true'
    LOOP
        candidate := entry_unique_value(NEW.data->(field->>'name'));
        IF candidate IS NULL THEN CONTINUE; END IF;
        localized := COALESCE(definition->>'localized', 'false') = 'true'
                     AND COALESCE(field->>'localized', 'false') = 'true';
        -- Equal JSONB values (including 1 and 1.0) take the same transaction lock.
        -- Volatile trigger queries receive fresh snapshots after a concurrent save commits.
        PERFORM pg_advisory_xact_lock(hashtextextended(
            NEW.collection_id || ':' || (field->>'name') || ':' ||
            CASE WHEN localized THEN NEW.locale ELSE '' END,
            jsonb_hash_extended(candidate, 0)));
        IF EXISTS (
            SELECT 1 FROM entries e
            WHERE e.collection_id = NEW.collection_id AND e.id <> NEW.id
              AND entry_unique_value(e.data->(field->>'name')) = candidate
              AND CASE WHEN localized THEN e.locale = NEW.locale
                       ELSE e.translation_key <> NEW.translation_key END
        ) THEN
            RAISE EXCEPTION USING ERRCODE = '23505', CONSTRAINT = 'entries_unique_field',
                COLUMN = field->>'name',
                MESSAGE = format('“%s” must be unique%s. This value is already in use.',
                    COALESCE(NULLIF(field->>'label', ''), field->>'name'),
                    CASE WHEN localized THEN ' in this language' ELSE '' END);
        END IF;
    END LOOP;
    RETURN NEW;
END;
$$;

CREATE TRIGGER entries_unique_fields
BEFORE INSERT OR UPDATE OF data, locale, translation_key, collection_id ON entries
FOR EACH ROW EXECUTE FUNCTION enforce_entry_unique_fields();

CREATE FUNCTION validate_collection_unique_fields() RETURNS trigger
LANGUAGE plpgsql VOLATILE AS $$
DECLARE
    field JSONB;
    localized BOOLEAN;
BEGIN
    FOR field IN SELECT item FROM jsonb_array_elements(COALESCE(NEW.schema->'fields', '[]'::jsonb)) item
                 WHERE item->>'unique' = 'true'
    LOOP
        localized := COALESCE(NEW.schema->>'localized', 'false') = 'true'
                     AND COALESCE(field->>'localized', 'false') = 'true';
        IF EXISTS (
            SELECT 1 FROM entries e
            WHERE e.collection_id = NEW.id
              AND entry_unique_value(e.data->(field->>'name')) IS NOT NULL
            GROUP BY CASE WHEN localized THEN e.locale ELSE '' END,
                     entry_unique_value(e.data->(field->>'name'))
            HAVING count(DISTINCT CASE WHEN localized THEN e.id ELSE e.translation_key END) > 1
        ) THEN
            RAISE EXCEPTION USING ERRCODE = '23505', CONSTRAINT = 'entries_unique_field',
                COLUMN = field->>'name',
                MESSAGE = format('“%s” has duplicate values%s. Resolve them before enabling uniqueness.',
                    COALESCE(NULLIF(field->>'label', ''), field->>'name'),
                    CASE WHEN localized THEN ' in the same language' ELSE '' END);
        END IF;
    END LOOP;
    RETURN NEW;
END;
$$;

CREATE TRIGGER collections_unique_fields
BEFORE UPDATE OF schema ON collections
FOR EACH ROW EXECUTE FUNCTION validate_collection_unique_fields();
