CREATE INDEX IF NOT EXISTS entries_search_document_idx
    ON entries
    USING GIN ((
        setweight(to_tsvector('simple', COALESCE(slug, '')), 'A') ||
        setweight(jsonb_to_tsvector('simple', COALESCE(data, '{}'::jsonb), '["string"]'::jsonb), 'B')
    ));

CREATE TABLE IF NOT EXISTS analytics_page_views (
    id TEXT PRIMARY KEY,
    space_id TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
    entry_id TEXT REFERENCES entries(id) ON DELETE SET NULL,
    path TEXT NOT NULL,
    locale TEXT NOT NULL DEFAULT '',
    referrer_host TEXT NOT NULL DEFAULT '',
    device_type TEXT NOT NULL DEFAULT 'desktop',
    browser_name TEXT NOT NULL DEFAULT 'unknown',
    visitor_hash TEXT NOT NULL,
    viewed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS analytics_page_views_space_viewed_at_idx
    ON analytics_page_views (space_id, viewed_at DESC);

CREATE INDEX IF NOT EXISTS analytics_page_views_space_path_idx
    ON analytics_page_views (space_id, path);

CREATE INDEX IF NOT EXISTS analytics_page_views_space_referrer_idx
    ON analytics_page_views (space_id, referrer_host);

CREATE INDEX IF NOT EXISTS analytics_page_views_space_device_idx
    ON analytics_page_views (space_id, device_type);

CREATE INDEX IF NOT EXISTS analytics_page_views_space_browser_idx
    ON analytics_page_views (space_id, browser_name);

CREATE INDEX IF NOT EXISTS analytics_page_views_entry_viewed_at_idx
    ON analytics_page_views (entry_id, viewed_at DESC);
