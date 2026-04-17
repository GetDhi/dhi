CREATE TABLE IF NOT EXISTS user_collection_view_preferences (
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    collection_id TEXT NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    visible_columns JSONB NOT NULL DEFAULT '[]'::jsonb,
    preferred_view TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, collection_id)
);

CREATE INDEX IF NOT EXISTS user_collection_view_preferences_collection_idx
ON user_collection_view_preferences(collection_id, updated_at DESC);
