CREATE TABLE media_folders (
    id TEXT PRIMARY KEY,
    space_id TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
    path TEXT NOT NULL CHECK (path <> '' AND octet_length(path) <= 1024),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (space_id, path)
);

-- Retain all existing folder locations, including their ancestors.
INSERT INTO media_folders (id, space_id, path)
SELECT 'fld_' || replace(gen_random_uuid()::text, '-', ''), space_id, path
FROM (
    SELECT DISTINCT a.space_id, array_to_string((string_to_array(a.folder_path, '/'))[1:n], '/') AS path
    FROM assets a CROSS JOIN LATERAL generate_series(1, array_length(string_to_array(a.folder_path, '/'), 1)) n
    WHERE COALESCE(a.folder_path, '') <> ''
) folders WHERE path <> '';

-- Imports, duplication, uploads and asset moves all preserve the same folder tree.
CREATE FUNCTION ensure_asset_folder_tree() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE parts TEXT[]; folder TEXT; i INTEGER;
BEGIN
    PERFORM pg_advisory_xact_lock(hashtextextended('media-folders:' || NEW.space_id, 0));
    IF COALESCE(NEW.folder_path, '') <> '' THEN
        parts := string_to_array(NEW.folder_path, '/');
        FOR i IN 1..array_length(parts, 1) LOOP
            folder := array_to_string(parts[1:i], '/');
            INSERT INTO media_folders (id, space_id, path)
            VALUES ('fld_' || replace(gen_random_uuid()::text, '-', ''), NEW.space_id, folder)
            ON CONFLICT (space_id, path) DO NOTHING;
        END LOOP;
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER assets_ensure_folder_tree BEFORE INSERT OR UPDATE OF folder_path ON assets
FOR EACH ROW EXECUTE FUNCTION ensure_asset_folder_tree();
