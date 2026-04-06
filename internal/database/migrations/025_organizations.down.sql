DROP TABLE IF EXISTS organization_templates;

DROP INDEX IF EXISTS oauth_states_organization_id_idx;
ALTER TABLE oauth_states DROP COLUMN IF EXISTS organization_id;

DROP INDEX IF EXISTS oauth_accounts_user_provider_idx;
ALTER TABLE oauth_accounts DROP CONSTRAINT IF EXISTS oauth_accounts_pkey;
ALTER TABLE oauth_accounts ADD PRIMARY KEY (provider, provider_user_id);
CREATE UNIQUE INDEX IF NOT EXISTS oauth_accounts_user_provider_idx ON oauth_accounts(user_id, provider);
ALTER TABLE oauth_accounts DROP COLUMN IF EXISTS organization_id;

ALTER TABLE oauth_providers DROP CONSTRAINT IF EXISTS oauth_providers_pkey;
ALTER TABLE oauth_providers ADD PRIMARY KEY (provider);
ALTER TABLE oauth_providers DROP COLUMN IF EXISTS organization_id;

DROP INDEX IF EXISTS auth_settings_organization_id_idx;
ALTER TABLE auth_settings DROP COLUMN IF EXISTS organization_id;

DROP INDEX IF EXISTS spaces_organization_slug_idx;
DROP INDEX IF EXISTS spaces_slug_global_idx;
ALTER TABLE spaces DROP COLUMN IF EXISTS organization_id;

DROP INDEX IF EXISTS sessions_organization_id_idx;
ALTER TABLE sessions DROP COLUMN IF EXISTS organization_id;

DROP INDEX IF EXISTS users_organization_email_idx;
ALTER TABLE users DROP COLUMN IF EXISTS organization_id;

DROP TABLE IF EXISTS organizations;
