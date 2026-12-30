package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"dhi/internal/permissions"
	"dhi/internal/schema"
)

type OrganizationTemplate struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Slug          string    `json:"slug"`
	Description   string    `json:"description"`
	SpaceCount    int       `json:"space_count"`
	ProviderCount int       `json:"provider_count"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type CreateOrganizationTemplateInput struct {
	Name             string `json:"name"`
	Slug             string `json:"slug"`
	Description      string `json:"description"`
	IncludeSpaces    bool   `json:"include_spaces"`
	IncludeProviders bool   `json:"include_providers"`
}

type DuplicateOrganizationInput struct {
	Password         string `json:"password"`
	Name             string `json:"name"`
	Slug             string `json:"slug"`
	Description      string `json:"description"`
	IncludeSpaces    bool   `json:"include_spaces"`
	IncludeMembers   bool   `json:"include_members"`
	IncludeProviders bool   `json:"include_providers"`
}

type CreateOrganizationFromTemplateInput struct {
	Password    string `json:"password"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
}

type organizationTemplatePayload struct {
	Policy    SecurityPolicy                 `json:"policy"`
	Providers []organizationTemplateProvider `json:"providers"`
	Spaces    []organizationTemplateSpace    `json:"spaces"`
}

type organizationTemplateProvider struct {
	Provider     string `json:"provider"`
	Label        string `json:"label"`
	ClientID     string `json:"client_id"`
	IssuerURL    string `json:"issuer_url,omitempty"`
	DiscoveryURL string `json:"discovery_url,omitempty"`
	SupportsOIDC bool   `json:"supports_oidc"`
}

type organizationTemplateSpace struct {
	Name            string                               `json:"name"`
	Slug            string                               `json:"slug"`
	Description     string                               `json:"description"`
	Import          schema.ImportSpaceInput              `json:"import"`
	Roles           []permissions.RoleDefinition         `json:"roles"`
	MFAPolicy       permissions.MFAPolicy                `json:"mfa_policy"`
	Members         []organizationSnapshotSpaceMember    `json:"members,omitempty"`
	MemberOverrides []organizationSnapshotMemberOverride `json:"member_overrides,omitempty"`
}

type organizationSnapshot struct {
	Template organizationTemplatePayload `json:"template"`
	Users    []organizationSnapshotUser  `json:"users,omitempty"`
}

type organizationSnapshotUser struct {
	SourceUserID  string `json:"source_user_id"`
	Email         string `json:"email"`
	Name          string `json:"name"`
	IsOwner       bool   `json:"is_owner"`
	EmailVerified bool   `json:"email_verified"`
}

type organizationSnapshotSpaceMember struct {
	SourceUserID string    `json:"source_user_id"`
	Email        string    `json:"email"`
	Role         string    `json:"role"`
	JoinedAt     time.Time `json:"joined_at"`
}

type organizationSnapshotMemberOverride struct {
	Email    string `json:"email"`
	Override string `json:"override"`
}

type organizationBuildOptions struct {
	includeSpaces    bool
	includeMembers   bool
	includeProviders bool
}

type organizationOwnerSeed struct {
	Email         string
	Name          string
	PasswordHash  string
	PasswordAlgo  string
	EmailVerified bool
}

func (s *Service) ListOrganizationTemplates(ctx context.Context, token string) ([]OrganizationTemplate, error) {
	user, err := s.CurrentUser(ctx, token)
	if err != nil {
		return nil, err
	}
	if !user.IsOwner {
		return nil, ErrUnauthorized
	}

	rows, err := s.db.QueryContext(ctx, `
SELECT id, name, slug, description, settings, created_at, updated_at
FROM organization_templates
WHERE organization_id = $1
ORDER BY created_at ASC;
`, user.Organization.ID)
	if err != nil {
		return nil, fmt.Errorf("list organization templates: %w", err)
	}
	defer rows.Close()

	templates := []OrganizationTemplate{}
	for rows.Next() {
		var item OrganizationTemplate
		var settingsJSON []byte
		if err := rows.Scan(&item.ID, &item.Name, &item.Slug, &item.Description, &settingsJSON, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan organization template: %w", err)
		}
		var payload organizationTemplatePayload
		if len(settingsJSON) > 0 {
			if err := json.Unmarshal(settingsJSON, &payload); err != nil {
				return nil, fmt.Errorf("decode organization template: %w", err)
			}
		}
		item.SpaceCount = len(payload.Spaces)
		item.ProviderCount = len(payload.Providers)
		templates = append(templates, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate organization templates: %w", err)
	}
	return templates, nil
}

func (s *Service) CreateOrganizationTemplate(ctx context.Context, token string, input CreateOrganizationTemplateInput) (OrganizationTemplate, error) {
	user, err := s.CurrentUser(ctx, token)
	if err != nil {
		return OrganizationTemplate{}, err
	}
	if !user.IsOwner {
		return OrganizationTemplate{}, ErrUnauthorized
	}

	name, slug, description, err := normalizeOrganizationDraft(input.Name, input.Slug, input.Description)
	if err != nil {
		return OrganizationTemplate{}, err
	}

	snapshot, err := s.buildOrganizationSnapshot(ctx, user.Organization.ID, organizationBuildOptions{
		includeSpaces:    input.IncludeSpaces,
		includeProviders: input.IncludeProviders,
	})
	if err != nil {
		return OrganizationTemplate{}, err
	}
	settingsJSON, err := json.Marshal(snapshot.Template)
	if err != nil {
		return OrganizationTemplate{}, fmt.Errorf("marshal organization template: %w", err)
	}

	templateID, err := randomID("orgt")
	if err != nil {
		return OrganizationTemplate{}, err
	}
	now := time.Now().UTC()
	_, err = s.db.ExecContext(ctx, `
INSERT INTO organization_templates (id, organization_id, name, slug, description, settings, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $7);
`, templateID, user.Organization.ID, name, slug, description, settingsJSON, now)
	if err != nil {
		return OrganizationTemplate{}, fmt.Errorf("insert organization template: %w", err)
	}

	return OrganizationTemplate{
		ID:            templateID,
		Name:          name,
		Slug:          slug,
		Description:   description,
		SpaceCount:    len(snapshot.Template.Spaces),
		ProviderCount: len(snapshot.Template.Providers),
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}

func (s *Service) CreateOrganizationFromTemplate(ctx context.Context, token, templateID string, input CreateOrganizationFromTemplateInput, r *http.Request) (User, string, error) {
	if !AddressFromContext(ctx).Shared {
		return User{}, "", errors.New("use the shared CMS address to create organizations")
	}
	currentUser, err := s.CurrentUser(ctx, token)
	if err != nil {
		return User{}, "", err
	}
	if !currentUser.IsOwner {
		return User{}, "", ErrUnauthorized
	}

	name, slug, description, err := normalizeOrganizationDraft(input.Name, input.Slug, input.Description)
	if err != nil {
		return User{}, "", err
	}

	payload, err := s.loadOrganizationTemplatePayload(ctx, currentUser.Organization.ID, templateID)
	if err != nil {
		return User{}, "", err
	}
	seed, err := s.newOwnerSeed(currentUser, input.Password, payload.Policy)
	if err != nil {
		return User{}, "", err
	}

	user, sessionToken, cleanup, err := s.createOrganizationShell(ctx, createOrganizationShellInput{
		Name:        name,
		Slug:        slug,
		Description: description,
		Seed:        seed,
		Policy:      payload.Policy,
		Request:     r,
	})
	if err != nil {
		return User{}, "", err
	}

	if err := s.applyOrganizationSnapshot(ctx, payload, nil, user.Organization.ID, user.ID, ""); err != nil {
		cleanup()
		return User{}, "", err
	}
	return user, sessionToken, nil
}

func (s *Service) DuplicateOrganization(ctx context.Context, token string, input DuplicateOrganizationInput, r *http.Request) (User, string, error) {
	if !AddressFromContext(ctx).Shared {
		return User{}, "", errors.New("use the shared CMS address to create organizations")
	}
	currentUser, err := s.CurrentUser(ctx, token)
	if err != nil {
		return User{}, "", err
	}
	if !currentUser.IsOwner {
		return User{}, "", ErrUnauthorized
	}

	name, slug, description, err := normalizeOrganizationDraft(input.Name, input.Slug, input.Description)
	if err != nil {
		return User{}, "", err
	}

	snapshot, err := s.buildOrganizationSnapshot(ctx, currentUser.Organization.ID, organizationBuildOptions{
		includeSpaces:    input.IncludeSpaces,
		includeMembers:   input.IncludeMembers,
		includeProviders: input.IncludeProviders,
	})
	if err != nil {
		return User{}, "", err
	}
	seed, err := s.newOwnerSeed(currentUser, input.Password, snapshot.Template.Policy)
	if err != nil {
		return User{}, "", err
	}

	user, sessionToken, cleanup, err := s.createOrganizationShell(ctx, createOrganizationShellInput{
		Name:        name,
		Slug:        slug,
		Description: description,
		Seed:        seed,
		Policy:      snapshot.Template.Policy,
		Request:     r,
	})
	if err != nil {
		return User{}, "", err
	}

	if err := s.applyOrganizationSnapshot(ctx, snapshot.Template, snapshot.Users, user.Organization.ID, user.ID, currentUser.ID); err != nil {
		cleanup()
		return User{}, "", err
	}
	return user, sessionToken, nil
}

func (s *Service) loadOrganizationTemplatePayload(ctx context.Context, organizationID, templateID string) (organizationTemplatePayload, error) {
	var settingsJSON []byte
	err := s.db.QueryRowContext(ctx, `
SELECT settings
FROM organization_templates
WHERE id = $1
  AND organization_id = $2;
`, strings.TrimSpace(templateID), strings.TrimSpace(organizationID)).Scan(&settingsJSON)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return organizationTemplatePayload{}, ErrUnauthorized
		}
		return organizationTemplatePayload{}, fmt.Errorf("load organization template: %w", err)
	}

	var payload organizationTemplatePayload
	if len(settingsJSON) > 0 {
		if err := json.Unmarshal(settingsJSON, &payload); err != nil {
			return organizationTemplatePayload{}, fmt.Errorf("decode organization template: %w", err)
		}
	}
	if payload.Policy.SessionTTLHours < 1 {
		payload.Policy = s.defaultSecurityPolicy()
	}
	return payload, nil
}

func (s *Service) buildOrganizationSnapshot(ctx context.Context, organizationID string, options organizationBuildOptions) (organizationSnapshot, error) {
	policy, err := s.GetSecurityPolicyForOrganization(ctx, organizationID)
	if err != nil {
		return organizationSnapshot{}, err
	}

	snapshot := organizationSnapshot{
		Template: organizationTemplatePayload{
			Policy:    policy,
			Providers: []organizationTemplateProvider{},
			Spaces:    []organizationTemplateSpace{},
		},
	}

	if options.includeProviders {
		providers, err := s.organizationTemplateProviders(ctx, organizationID)
		if err != nil {
			return organizationSnapshot{}, err
		}
		snapshot.Template.Providers = providers
	}

	if options.includeMembers {
		users, err := s.organizationSnapshotUsers(ctx, organizationID)
		if err != nil {
			return organizationSnapshot{}, err
		}
		snapshot.Users = users
	}

	if options.includeSpaces {
		spaces, err := s.organizationTemplateSpaces(ctx, organizationID, options.includeMembers)
		if err != nil {
			return organizationSnapshot{}, err
		}
		snapshot.Template.Spaces = spaces
	}

	return snapshot, nil
}

func (s *Service) organizationTemplateProviders(ctx context.Context, organizationID string) ([]organizationTemplateProvider, error) {
	baseURL := ""
	configs, err := s.ListOAuthProviders(ctx, organizationID, baseURL)
	if err != nil {
		return nil, err
	}
	out := make([]organizationTemplateProvider, 0, len(configs))
	for _, config := range configs {
		if strings.TrimSpace(config.ClientID) == "" && strings.TrimSpace(config.IssuerURL) == "" && strings.TrimSpace(config.DiscoveryURL) == "" {
			continue
		}
		out = append(out, organizationTemplateProvider{
			Provider:     config.Provider,
			Label:        config.Label,
			ClientID:     config.ClientID,
			IssuerURL:    config.IssuerURL,
			DiscoveryURL: config.DiscoveryURL,
			SupportsOIDC: config.SupportsOIDC,
		})
	}
	return out, nil
}

func (s *Service) organizationSnapshotUsers(ctx context.Context, organizationID string) ([]organizationSnapshotUser, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, email, name, is_owner, email_verified
FROM users
WHERE organization_id = $1
ORDER BY created_at ASC;
`, organizationID)
	if err != nil {
		return nil, fmt.Errorf("list organization users for snapshot: %w", err)
	}
	defer rows.Close()

	users := []organizationSnapshotUser{}
	for rows.Next() {
		var user organizationSnapshotUser
		if err := rows.Scan(&user.SourceUserID, &user.Email, &user.Name, &user.IsOwner, &user.EmailVerified); err != nil {
			return nil, fmt.Errorf("scan organization user snapshot: %w", err)
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate organization users for snapshot: %w", err)
	}
	return users, nil
}

func (s *Service) organizationTemplateSpaces(ctx context.Context, organizationID string, includeMembers bool) ([]organizationTemplateSpace, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, name, slug, description
FROM spaces
WHERE organization_id = $1
ORDER BY created_at ASC;
`, organizationID)
	if err != nil {
		return nil, fmt.Errorf("list organization spaces for snapshot: %w", err)
	}
	defer rows.Close()

	permissionsService := permissions.NewService(s.db)
	spaces := []organizationTemplateSpace{}
	for rows.Next() {
		var item organizationTemplateSpace
		var spaceID string
		if err := rows.Scan(&spaceID, &item.Name, &item.Slug, &item.Description); err != nil {
			return nil, fmt.Errorf("scan organization space snapshot: %w", err)
		}
		exported, err := s.exportSpaceByID(ctx, spaceID)
		if err != nil {
			return nil, err
		}
		item.Import = schema.ImportSpaceInput(exported)
		roles, err := permissionsService.ListRoles(ctx, spaceID)
		if err != nil {
			return nil, err
		}
		item.Roles = roles
		policy, err := permissionsService.GetMFAPolicy(ctx, spaceID)
		if err != nil {
			return nil, err
		}
		item.MFAPolicy = policy
		if includeMembers {
			members, err := s.organizationSnapshotSpaceMembers(ctx, spaceID)
			if err != nil {
				return nil, err
			}
			item.Members = members
			overrides, err := s.organizationSnapshotMemberOverrides(ctx, spaceID)
			if err != nil {
				return nil, err
			}
			item.MemberOverrides = overrides
		}
		spaces = append(spaces, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate organization spaces for snapshot: %w", err)
	}
	return spaces, nil
}

func (s *Service) exportSpaceByID(ctx context.Context, spaceID string) (schema.SpaceExport, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT name, slug, description, site_settings
FROM spaces
WHERE id = $1;
`, spaceID)

	var name, slug, description string
	var siteJSON []byte
	if err := row.Scan(&name, &slug, &description, &siteJSON); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return schema.SpaceExport{}, ErrUnauthorized
		}
		return schema.SpaceExport{}, fmt.Errorf("load space for export: %w", err)
	}

	var site schema.SiteSettings
	if len(siteJSON) > 0 {
		if err := json.Unmarshal(siteJSON, &site); err != nil {
			return schema.SpaceExport{}, fmt.Errorf("decode space site settings: %w", err)
		}
	}

	extensionRows, err := s.db.QueryContext(ctx, `
SELECT extension_key, enabled, installed_version, settings
FROM space_extensions
WHERE space_id = $1
ORDER BY extension_key ASC;
`, spaceID)
	if err != nil {
		return schema.SpaceExport{}, fmt.Errorf("list export extensions: %w", err)
	}
	defer extensionRows.Close()

	extensions := []schema.SpaceExtensionInstall{}
	for extensionRows.Next() {
		var item schema.SpaceExtensionInstall
		var settingsJSON []byte
		if err := extensionRows.Scan(&item.Key, &item.Enabled, &item.InstalledVersion, &settingsJSON); err != nil {
			return schema.SpaceExport{}, fmt.Errorf("scan export extension: %w", err)
		}
		if len(settingsJSON) > 0 {
			if err := json.Unmarshal(settingsJSON, &item.Settings); err != nil {
				return schema.SpaceExport{}, fmt.Errorf("decode export extension settings: %w", err)
			}
		}
		extensions = append(extensions, item)
	}
	if err := extensionRows.Err(); err != nil {
		return schema.SpaceExport{}, fmt.Errorf("iterate export extensions: %w", err)
	}

	collectionsRows, err := s.db.QueryContext(ctx, `
SELECT id, name, label, schema, settings, created_at, updated_at
FROM collections
WHERE space_id = $1
ORDER BY created_at ASC;
`, spaceID)
	if err != nil {
		return schema.SpaceExport{}, fmt.Errorf("list export collections: %w", err)
	}
	defer collectionsRows.Close()

	collections := []schema.Collection{}
	for collectionsRows.Next() {
		var collection schema.Collection
		var schemaJSON []byte
		var settingsJSON []byte
		if err := collectionsRows.Scan(&collection.ID, &collection.Name, &collection.Label, &schemaJSON, &settingsJSON, &collection.CreatedAt, &collection.UpdatedAt); err != nil {
			return schema.SpaceExport{}, fmt.Errorf("scan export collection: %w", err)
		}
		if err := json.Unmarshal(schemaJSON, &collection.Schema); err != nil {
			return schema.SpaceExport{}, fmt.Errorf("decode export collection schema: %w", err)
		}
		if err := json.Unmarshal(settingsJSON, &collection.Settings); err != nil {
			return schema.SpaceExport{}, fmt.Errorf("decode export collection settings: %w", err)
		}
		collections = append(collections, collection)
	}
	if err := collectionsRows.Err(); err != nil {
		return schema.SpaceExport{}, fmt.Errorf("iterate export collections: %w", err)
	}

	entryRows, err := s.db.QueryContext(ctx, `
SELECT c.name, e.data, e.status, e.locale, e.translation_key, COALESCE(e.slug, '')
FROM entries e
JOIN collections c ON c.id = e.collection_id
WHERE e.space_id = $1
ORDER BY c.name ASC, e.created_at ASC;
`, spaceID)
	if err != nil {
		return schema.SpaceExport{}, fmt.Errorf("export entries: %w", err)
	}
	defer entryRows.Close()

	entries := []schema.ExportEntry{}
	for entryRows.Next() {
		var entry schema.ExportEntry
		var dataJSON []byte
		if err := entryRows.Scan(&entry.Collection, &dataJSON, &entry.Status, &entry.Locale, &entry.TranslationKey, &entry.Slug); err != nil {
			return schema.SpaceExport{}, fmt.Errorf("scan export entry: %w", err)
		}
		if err := json.Unmarshal(dataJSON, &entry.Data); err != nil {
			return schema.SpaceExport{}, fmt.Errorf("decode export entry data: %w", err)
		}
		entries = append(entries, entry)
	}
	if err := entryRows.Err(); err != nil {
		return schema.SpaceExport{}, fmt.Errorf("iterate export entries: %w", err)
	}

	return schema.SpaceExport{
		Meta: schema.SpaceTransferMeta{
			SchemaVersion: 1,
			ExportedAt:    time.Now().UTC(),
			SourceSpace:   slug,
		},
		Space: schema.CreateSpaceInput{
			Name:        name,
			Slug:        slug,
			Description: description,
		},
		SiteSettings: site,
		Extensions:   extensions,
		Collections:  collections,
		Entries:      entries,
	}, nil
}

func (s *Service) organizationSnapshotSpaceMembers(ctx context.Context, spaceID string) ([]organizationSnapshotSpaceMember, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT u.id, u.email, sm.role, sm.joined_at
FROM space_members sm
JOIN users u ON u.id = sm.user_id
WHERE sm.space_id = $1
ORDER BY sm.joined_at ASC;
`, spaceID)
	if err != nil {
		return nil, fmt.Errorf("list snapshot space members: %w", err)
	}
	defer rows.Close()

	members := []organizationSnapshotSpaceMember{}
	for rows.Next() {
		var item organizationSnapshotSpaceMember
		if err := rows.Scan(&item.SourceUserID, &item.Email, &item.Role, &item.JoinedAt); err != nil {
			return nil, fmt.Errorf("scan snapshot space member: %w", err)
		}
		members = append(members, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate snapshot space members: %w", err)
	}
	return members, nil
}

func (s *Service) organizationSnapshotMemberOverrides(ctx context.Context, spaceID string) ([]organizationSnapshotMemberOverride, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT u.email, ovr.mfa_override
FROM space_member_auth_overrides ovr
JOIN users u ON u.id = ovr.user_id
WHERE ovr.space_id = $1
ORDER BY u.email ASC;
`, spaceID)
	if err != nil {
		return nil, fmt.Errorf("list snapshot member overrides: %w", err)
	}
	defer rows.Close()

	overrides := []organizationSnapshotMemberOverride{}
	for rows.Next() {
		var item organizationSnapshotMemberOverride
		if err := rows.Scan(&item.Email, &item.Override); err != nil {
			return nil, fmt.Errorf("scan snapshot member override: %w", err)
		}
		overrides = append(overrides, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate snapshot member overrides: %w", err)
	}
	return overrides, nil
}

type createOrganizationShellInput struct {
	Name        string
	Slug        string
	Description string
	Seed        organizationOwnerSeed
	Policy      SecurityPolicy
	Request     *http.Request
}

func (s *Service) createOrganizationShell(ctx context.Context, input createOrganizationShellInput) (User, string, func(), error) {
	now := time.Now().UTC()
	orgID, err := randomID("org")
	if err != nil {
		return User{}, "", nil, err
	}
	userID, err := randomID("usr")
	if err != nil {
		return User{}, "", nil, err
	}
	sessionID, err := randomID("ses")
	if err != nil {
		return User{}, "", nil, err
	}
	sessionToken, err := randomToken()
	if err != nil {
		return User{}, "", nil, err
	}
	policy := input.Policy
	if policy.SessionTTLHours < 1 {
		policy = s.defaultSecurityPolicy()
	}
	expiresAt := now.Add(time.Duration(policy.SessionTTLHours) * time.Hour)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, "", nil, fmt.Errorf("begin organization create transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
INSERT INTO organizations (id, slug, name, description, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $5);
`, orgID, input.Slug, input.Name, input.Description, now)
	if err != nil {
		return User{}, "", nil, fmt.Errorf("insert organization: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO users (id, organization_id, email, password_hash, password_algo, name, is_owner, email_verified, mfa_enabled, created_at, updated_at, last_login_at)
VALUES ($1, $2, $3, $4, $5, $6, TRUE, $7, FALSE, $8, $8, $8);
`, userID, orgID, input.Seed.Email, input.Seed.PasswordHash, input.Seed.PasswordAlgo, input.Seed.Name, input.Seed.EmailVerified, now)
	if err != nil {
		return User{}, "", nil, fmt.Errorf("insert organization owner: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO auth_settings (id, organization_id, session_ttl_hours, password_min_length, require_uppercase, require_numbers, require_special, updated_at)
VALUES ($1, $1, $2, $3, $4, $5, $6, $7);
`, orgID, policy.SessionTTLHours, policy.PasswordMinLength, policy.RequireUppercase, policy.RequireNumbers, policy.RequireSpecial, now)
	if err != nil {
		return User{}, "", nil, fmt.Errorf("insert organization auth settings: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO sessions (id, organization_id, user_id, token_hash, ip, user_agent, expires_at, created_at, last_used_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8);
`, sessionID, orgID, userID, hashToken(sessionToken), clientIP(input.Request), truncate(input.Request.UserAgent(), 512), expiresAt, now)
	if err != nil {
		return User{}, "", nil, fmt.Errorf("insert organization owner session: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return User{}, "", nil, fmt.Errorf("commit organization create transaction: %w", err)
	}

	user := User{
		ID:            userID,
		Email:         input.Seed.Email,
		Name:          input.Seed.Name,
		IsOwner:       true,
		Organization:  OrganizationSummary{ID: orgID, Slug: input.Slug, Name: input.Name, Description: input.Description, CreatedAt: now, UpdatedAt: now},
		EmailVerified: input.Seed.EmailVerified,
		MFAEnabled:    false,
		CreatedAt:     now,
		LastLoginAt:   &now,
	}
	cleanup := func() {
		_, _ = s.db.ExecContext(context.Background(), `DELETE FROM organizations WHERE id = $1;`, orgID)
	}
	return user, sessionToken, cleanup, nil
}

func (s *Service) applyOrganizationSnapshot(ctx context.Context, payload organizationTemplatePayload, users []organizationSnapshotUser, targetOrganizationID, targetOwnerUserID, sourceCurrentUserID string) error {
	if err := s.applyOrganizationSecurityPolicy(ctx, targetOrganizationID, payload.Policy); err != nil {
		return err
	}
	if err := s.applyOrganizationProviders(ctx, targetOrganizationID, payload.Providers); err != nil {
		return err
	}

	userBySourceID := map[string]string{}
	userByEmail := map[string]string{}
	if sourceCurrentUserID != "" {
		userBySourceID[sourceCurrentUserID] = targetOwnerUserID
	}
	if email, err := s.organizationUserEmail(ctx, targetOwnerUserID); err == nil {
		userByEmail[normalizeEmail(email)] = targetOwnerUserID
	}
	if len(users) > 0 {
		if err := s.cloneOrganizationUsers(ctx, targetOrganizationID, targetOwnerUserID, sourceCurrentUserID, users, userBySourceID, userByEmail); err != nil {
			return err
		}
	}

	schemaService := schema.NewService(s.db)
	for _, space := range payload.Spaces {
		// Space URLs are globally unique, even across organizations. Keep the
		// source name while giving every copied space its own URL.
		space.Import.Space.Slug = space.Import.Space.Slug + "-" + strings.TrimPrefix(targetOrganizationID, "org_")
		imported, err := schemaService.ImportSpace(ctx, targetOwnerUserID, space.Import)
		if err != nil {
			return fmt.Errorf("import organization space %q: %w", space.Name, err)
		}
		if err := s.applySpaceRoles(ctx, imported.ID, space.Roles); err != nil {
			return err
		}
		if err := s.applySpaceMFAPolicy(ctx, imported.ID, space.MFAPolicy); err != nil {
			return err
		}
		if len(space.Members) > 0 {
			if err := s.applySpaceMembers(ctx, imported.ID, targetOwnerUserID, space.Members, space.MemberOverrides, userBySourceID, userByEmail); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) applyOrganizationSecurityPolicy(ctx context.Context, organizationID string, policy SecurityPolicy) error {
	if policy.SessionTTLHours < 1 {
		policy = s.defaultSecurityPolicy()
	}
	_, err := s.db.ExecContext(ctx, `
UPDATE auth_settings
SET session_ttl_hours = $1,
    password_min_length = $2,
    require_uppercase = $3,
    require_numbers = $4,
    require_special = $5,
    updated_at = NOW()
WHERE organization_id = $6;
`, policy.SessionTTLHours, policy.PasswordMinLength, policy.RequireUppercase, policy.RequireNumbers, policy.RequireSpecial, organizationID)
	if err != nil {
		return fmt.Errorf("apply organization policy: %w", err)
	}
	return nil
}

func (s *Service) applyOrganizationProviders(ctx context.Context, organizationID string, providers []organizationTemplateProvider) error {
	for _, provider := range providers {
		_, err := s.db.ExecContext(ctx, `
INSERT INTO oauth_providers (organization_id, provider, enabled, client_id, client_secret_ciphertext, issuer_url, discovery_url, updated_at)
VALUES ($1, $2, FALSE, $3, '', $4, $5, NOW())
ON CONFLICT (organization_id, provider) DO UPDATE
SET enabled = FALSE,
    client_id = EXCLUDED.client_id,
    client_secret_ciphertext = '',
    issuer_url = EXCLUDED.issuer_url,
    discovery_url = EXCLUDED.discovery_url,
    updated_at = NOW();
`, organizationID, provider.Provider, provider.ClientID, provider.IssuerURL, provider.DiscoveryURL)
		if err != nil {
			return fmt.Errorf("apply organization provider %s: %w", provider.Provider, err)
		}
	}
	return nil
}

func (s *Service) cloneOrganizationUsers(ctx context.Context, targetOrganizationID, targetOwnerUserID, sourceCurrentUserID string, users []organizationSnapshotUser, userBySourceID, userByEmail map[string]string) error {
	now := time.Now().UTC()
	for _, user := range users {
		if user.SourceUserID == sourceCurrentUserID {
			userBySourceID[user.SourceUserID] = targetOwnerUserID
			userByEmail[normalizeEmail(user.Email)] = targetOwnerUserID
			continue
		}
		userID, err := randomID("usr")
		if err != nil {
			return err
		}
		_, err = s.db.ExecContext(ctx, `
INSERT INTO users (id, organization_id, email, password_hash, password_algo, name, is_owner, email_verified, mfa_enabled, created_at, updated_at, last_login_at, invitation_pending)
VALUES ($1, $2, $3, '', '', $4, $5, FALSE, FALSE, $6, $6, NULL, TRUE);
`, userID, targetOrganizationID, user.Email, user.Name, user.IsOwner, now)
		if err != nil {
			return fmt.Errorf("clone organization user %s: %w", user.Email, err)
		}
		userBySourceID[user.SourceUserID] = userID
		userByEmail[normalizeEmail(user.Email)] = userID
	}
	return nil
}

func (s *Service) applySpaceRoles(ctx context.Context, spaceID string, roles []permissions.RoleDefinition) error {
	now := time.Now().UTC()
	for _, role := range roles {
		if role.IsSystem {
			continue
		}
		roleID, err := randomID("rol")
		if err != nil {
			return err
		}
		capabilitiesJSON, err := json.Marshal(role.Capabilities)
		if err != nil {
			return fmt.Errorf("marshal role capabilities: %w", err)
		}
		_, err = s.db.ExecContext(ctx, `
INSERT INTO roles (id, space_id, name, label, description, capabilities, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $7)
ON CONFLICT (space_id, name) DO UPDATE
SET label = EXCLUDED.label,
    description = EXCLUDED.description,
    capabilities = EXCLUDED.capabilities,
    updated_at = EXCLUDED.updated_at;
`, roleID, spaceID, role.Name, role.Label, role.Description, capabilitiesJSON, now)
		if err != nil {
			return fmt.Errorf("apply role %s: %w", role.Name, err)
		}
		if _, err := s.db.ExecContext(ctx, `DELETE FROM role_scopes WHERE space_id = $1 AND role_name = $2;`, spaceID, role.Name); err != nil {
			return fmt.Errorf("clear role scopes for %s: %w", role.Name, err)
		}
		for _, scope := range role.CollectionScopes {
			scopeID, err := randomID("rsc")
			if err != nil {
				return err
			}
			permissionsJSON, err := json.Marshal(scope.Permissions)
			if err != nil {
				return fmt.Errorf("marshal role scope permissions: %w", err)
			}
			fieldAccessJSON, err := json.Marshal(scope.FieldAccess)
			if err != nil {
				return fmt.Errorf("marshal role scope field access: %w", err)
			}
			_, err = s.db.ExecContext(ctx, `
INSERT INTO role_scopes (id, space_id, role_name, collection_name, permissions, field_access, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $7);
`, scopeID, spaceID, role.Name, scope.Collection, permissionsJSON, fieldAccessJSON, now)
			if err != nil {
				return fmt.Errorf("insert role scope for %s: %w", role.Name, err)
			}
		}
	}
	return nil
}

func (s *Service) applySpaceMFAPolicy(ctx context.Context, spaceID string, policy permissions.MFAPolicy) error {
	requiredRolesJSON, err := json.Marshal(policy.RequiredRoles)
	if err != nil {
		return fmt.Errorf("marshal mfa required roles: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `
INSERT INTO space_auth_policies (space_id, mfa_mode, required_roles, updated_at)
VALUES ($1, $2, $3, NOW())
ON CONFLICT (space_id) DO UPDATE
SET mfa_mode = EXCLUDED.mfa_mode,
    required_roles = EXCLUDED.required_roles,
    updated_at = NOW();
`, spaceID, normalizeOrganizationMFAMode(policy.Mode), requiredRolesJSON)
	if err != nil {
		return fmt.Errorf("apply space mfa policy: %w", err)
	}
	return nil
}

func (s *Service) applySpaceMembers(ctx context.Context, spaceID, targetOwnerUserID string, members []organizationSnapshotSpaceMember, overrides []organizationSnapshotMemberOverride, userBySourceID, userByEmail map[string]string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin apply space members transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM space_member_auth_overrides WHERE space_id = $1;`, spaceID); err != nil {
		return fmt.Errorf("clear target space member overrides: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM space_members WHERE space_id = $1;`, spaceID); err != nil {
		return fmt.Errorf("clear target space members: %w", err)
	}

	ownerPresent := false
	for _, member := range members {
		targetUserID := userBySourceID[member.SourceUserID]
		if targetUserID == "" {
			targetUserID = userByEmail[normalizeEmail(member.Email)]
		}
		if targetUserID == "" {
			continue
		}
		role := strings.TrimSpace(member.Role)
		if role == "" {
			role = permissions.RoleEditor
		}
		if targetUserID == targetOwnerUserID {
			role = permissions.RoleOwner
			ownerPresent = true
		}
		if _, err := tx.ExecContext(ctx, `
INSERT INTO space_members (user_id, space_id, role, joined_at)
VALUES ($1, $2, $3, $4);
`, targetUserID, spaceID, role, member.JoinedAt); err != nil {
			return fmt.Errorf("insert target space member %s: %w", member.Email, err)
		}
	}

	if !ownerPresent {
		if _, err := tx.ExecContext(ctx, `
INSERT INTO space_members (user_id, space_id, role, joined_at)
VALUES ($1, $2, $3, NOW())
ON CONFLICT (user_id, space_id) DO UPDATE
SET role = EXCLUDED.role;
`, targetOwnerUserID, spaceID, permissions.RoleOwner); err != nil {
			return fmt.Errorf("ensure target owner membership: %w", err)
		}
	}

	for _, override := range overrides {
		targetUserID := userByEmail[normalizeEmail(override.Email)]
		if targetUserID == "" {
			continue
		}
		if targetUserID == targetOwnerUserID && strings.TrimSpace(override.Override) == "not_required" {
			continue
		}
		if _, err := tx.ExecContext(ctx, `
INSERT INTO space_member_auth_overrides (space_id, user_id, mfa_override, updated_at)
VALUES ($1, $2, $3, NOW())
ON CONFLICT (space_id, user_id) DO UPDATE
SET mfa_override = EXCLUDED.mfa_override,
    updated_at = NOW();
`, spaceID, targetUserID, override.Override); err != nil {
			return fmt.Errorf("apply target member override for %s: %w", override.Email, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit apply space members transaction: %w", err)
	}
	return nil
}

func (s *Service) organizationUserEmail(ctx context.Context, userID string) (string, error) {
	var email string
	if err := s.db.QueryRowContext(ctx, `SELECT email FROM users WHERE id = $1;`, userID).Scan(&email); err != nil {
		return "", err
	}
	return email, nil
}

func (s *Service) newOwnerSeed(user User, password string, policy SecurityPolicy) (organizationOwnerSeed, error) {
	if err := validatePasswordPolicy(policy, password); err != nil {
		return organizationOwnerSeed{}, err
	}
	hash, algo, err := s.hasher.Hash(password)
	if err != nil {
		return organizationOwnerSeed{}, err
	}
	return organizationOwnerSeed{Email: user.Email, Name: user.Name, PasswordHash: hash, PasswordAlgo: algo, EmailVerified: user.EmailVerified}, nil
}

func normalizeOrganizationDraft(name, slug, description string) (string, string, string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", "", "", errors.New("organization name is required")
	}
	slug = normalizeOrganizationSlug(slug)
	if slug == "" {
		slug = normalizeOrganizationSlug(name)
	}
	if slug == "" {
		return "", "", "", errors.New("organization slug is required")
	}
	return name, slug, strings.TrimSpace(description), nil
}

func normalizeOrganizationMFAMode(mode string) string {
	mode = strings.TrimSpace(strings.ToLower(mode))
	switch mode {
	case "admins_and_above", "selected_roles", "all_members":
		return mode
	default:
		return "optional"
	}
}
