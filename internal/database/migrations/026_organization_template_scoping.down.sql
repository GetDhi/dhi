DROP INDEX IF EXISTS organization_templates_organization_slug_idx;

ALTER TABLE organization_templates
    DROP COLUMN IF EXISTS organization_id;

ALTER TABLE organization_templates
    ADD CONSTRAINT organization_templates_slug_key UNIQUE (slug);
