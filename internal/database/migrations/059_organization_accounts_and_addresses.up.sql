ALTER TABLE organizations ADD COLUMN admin_url TEXT NOT NULL DEFAULT '';
ALTER TABLE organizations ADD COLUMN admin_host TEXT;
ALTER TABLE organizations ADD COLUMN pending_admin_url TEXT NOT NULL DEFAULT '';
ALTER TABLE organizations ADD COLUMN admin_verification_token TEXT NOT NULL DEFAULT '';
CREATE UNIQUE INDEX organizations_admin_host_idx ON organizations(admin_host) WHERE admin_host IS NOT NULL;
ALTER TABLE users ADD COLUMN invitation_pending BOOLEAN NOT NULL DEFAULT FALSE;
CREATE TABLE organization_invitations (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    consumed_at TIMESTAMPTZ
);
CREATE INDEX organization_invitations_user_idx ON organization_invitations(user_id);
ALTER TABLE oauth_states ADD COLUMN callback_origin TEXT NOT NULL DEFAULT '';

-- A hostname must never serve the website of one organization and the CMS of another.
CREATE FUNCTION check_organization_hostname() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE hostname TEXT; organization TEXT;
BEGIN
    IF TG_TABLE_NAME = 'organizations' THEN
        IF NEW.admin_host IS NULL THEN RETURN NEW; END IF;
        hostname := regexp_replace(lower(NEW.admin_host), ':[0-9]+$', '');
        organization := NEW.id;
    ELSE
        hostname := lower(NEW.domain);
        SELECT organization_id INTO organization FROM spaces WHERE id=NEW.space_id;
    END IF;
    PERFORM pg_advisory_xact_lock(hashtextextended(hostname, 0));
    IF EXISTS(SELECT 1 FROM organizations WHERE regexp_replace(lower(admin_host), ':[0-9]+$', '')=hostname AND id<>organization)
       OR EXISTS(SELECT 1 FROM domains d JOIN spaces sp ON sp.id=d.space_id WHERE lower(d.domain)=hostname AND sp.organization_id<>organization) THEN
        RAISE EXCEPTION 'Hostname belongs to another organization' USING ERRCODE='23505';
    END IF;
    RETURN NEW;
END $$;
CREATE TRIGGER organization_admin_hostname BEFORE INSERT OR UPDATE OF admin_host ON organizations FOR EACH ROW EXECUTE FUNCTION check_organization_hostname();
CREATE TRIGGER website_organization_hostname BEFORE INSERT OR UPDATE OF domain,space_id ON domains FOR EACH ROW EXECUTE FUNCTION check_organization_hostname();
CREATE FUNCTION check_space_hostname_transfer() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE hostname TEXT;
BEGIN
    IF NEW.organization_id = OLD.organization_id THEN RETURN NEW; END IF;
    FOR hostname IN SELECT lower(domain) FROM domains WHERE space_id=NEW.id LOOP
        PERFORM pg_advisory_xact_lock(hashtextextended(hostname, 0));
        IF EXISTS(SELECT 1 FROM organizations WHERE regexp_replace(lower(admin_host), ':[0-9]+$', '')=hostname AND id<>NEW.organization_id) THEN
            RAISE EXCEPTION 'Remove the organization CMS address before transferring this website domain' USING ERRCODE='23505';
        END IF;
    END LOOP;
    RETURN NEW;
END $$;
CREATE TRIGGER space_hostname_transfer BEFORE UPDATE OF organization_id ON spaces FOR EACH ROW EXECUTE FUNCTION check_space_hostname_transfer();
CREATE FUNCTION check_root_cms_hostname() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE hostname TEXT;
BEGIN
    IF TG_TABLE_NAME = 'organizations' THEN
        IF NEW.admin_host IS NOT NULL AND NEW.admin_url ~ '^https?://[^/]+/$' THEN
            hostname := regexp_replace(lower(NEW.admin_host), ':[0-9]+$', '');
            IF EXISTS(SELECT 1 FROM domains WHERE lower(domain)=hostname) THEN
                RAISE EXCEPTION 'Use a CMS path or a dedicated hostname; this hostname publishes a website' USING ERRCODE='23505';
            END IF;
        END IF;
    ELSE
        IF EXISTS(SELECT 1 FROM organizations WHERE regexp_replace(lower(admin_host), ':[0-9]+$', '')=lower(NEW.domain) AND admin_url ~ '^https?://[^/]+/$') THEN
            RAISE EXCEPTION 'This hostname serves the CMS at its root' USING ERRCODE='23505';
        END IF;
    END IF;
    RETURN NEW;
END $$;
CREATE TRIGGER root_cms_hostname BEFORE INSERT OR UPDATE OF admin_host,admin_url ON organizations FOR EACH ROW EXECUTE FUNCTION check_root_cms_hostname();
CREATE TRIGGER website_root_cms_hostname BEFORE INSERT OR UPDATE OF domain ON domains FOR EACH ROW EXECUTE FUNCTION check_root_cms_hostname();
