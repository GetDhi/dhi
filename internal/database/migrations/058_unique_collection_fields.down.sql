DROP TRIGGER IF EXISTS collections_unique_fields ON collections;
DROP TRIGGER IF EXISTS entries_unique_fields ON entries;
DROP FUNCTION IF EXISTS validate_collection_unique_fields();
DROP FUNCTION IF EXISTS enforce_entry_unique_fields();
DROP FUNCTION IF EXISTS entry_unique_value(JSONB);
