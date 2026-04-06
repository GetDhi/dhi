ALTER TABLE organization_templates
    ADD COLUMN IF NOT EXISTS organization_id TEXT REFERENCES organizations(id) ON DELETE CASCADE;

UPDATE organization_templates
SET organization_id = sub.id
FROM (
    SELECT id
    FROM organizations
    ORDER BY created_at ASC
    LIMIT 1
) AS sub
WHERE organization_templates.organization_id IS NULL;

ALTER TABLE organization_templates
    ALTER COLUMN organization_id SET NOT NULL;

ALTER TABLE organization_templates
    DROP CONSTRAINT IF EXISTS organization_templates_slug_key;

CREATE UNIQUE INDEX IF NOT EXISTS organization_templates_organization_slug_idx
    ON organization_templates (organization_id, slug);
