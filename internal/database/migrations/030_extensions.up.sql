CREATE TABLE space_extensions (
  space_id TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
  extension_key TEXT NOT NULL,
  enabled BOOLEAN NOT NULL DEFAULT TRUE,
  installed_version TEXT NOT NULL,
  settings JSONB NOT NULL DEFAULT '{}'::jsonb,
  installed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (space_id, extension_key)
);

CREATE INDEX space_extensions_space_enabled_idx
  ON space_extensions (space_id, enabled);
