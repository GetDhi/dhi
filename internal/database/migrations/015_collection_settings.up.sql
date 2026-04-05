ALTER TABLE collections
ADD COLUMN IF NOT EXISTS settings JSONB NOT NULL DEFAULT '{"versioning":{"mode":"full"},"additional_statuses":[]}'::jsonb;
