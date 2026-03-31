package seed

import (
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"dhi/internal/auth"
	"dhi/internal/permissions"
	"dhi/internal/schema"
)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

func (s *Service) SeedDemo(ctx context.Context) error {
	now := time.Now().UTC()
	userID, err := s.upsertOwnerUser(ctx, now)
	if err != nil {
		return err
	}

	spaceID, err := s.upsertJohnsKitchenSpace(ctx, userID, now)
	if err != nil {
		return err
	}
	if err := s.seedCollaborators(ctx, spaceID, now); err != nil {
		return err
	}
	if err := s.upsertCustomRoles(ctx, spaceID, now); err != nil {
		return err
	}

	postCollectionID, err := s.upsertCollection(ctx, userID, spaceID, now, "posts", "Posts", schema.CollectionSchema{
		Fields: []schema.FieldDefinition{
			{Name: "title", Label: "Title", Type: "text", Required: true},
			{Name: "slug", Label: "Slug", Type: "text"},
			{Name: "excerpt", Label: "Excerpt", Type: "text"},
			{Name: "body", Label: "Body", Type: "blocks", Required: true, AllowedBlocks: []string{"heading", "paragraph", "quote", "code"}},
			{Name: "internal_notes", Label: "Internal Notes", Type: "text", ReadRoles: []string{"owner", "admin", "editor"}, WriteRoles: []string{"owner", "admin", "editor"}},
		},
	})
	if err != nil {
		return err
	}

	pageCollectionID, err := s.upsertCollection(ctx, userID, spaceID, now, "pages", "Pages", schema.CollectionSchema{
		Fields: []schema.FieldDefinition{
			{Name: "title", Label: "Title", Type: "text", Required: true},
			{Name: "slug", Label: "Slug", Type: "text"},
			{Name: "body", Label: "Body", Type: "blocks", Required: true, AllowedBlocks: []string{"heading", "paragraph", "quote", "code"}},
		},
	})
	if err != nil {
		return err
	}

	linkCollectionID, err := s.upsertCollection(ctx, userID, spaceID, now, "links", "Links", schema.CollectionSchema{
		Fields: []schema.FieldDefinition{
			{Name: "title", Label: "Title", Type: "text", Required: true},
			{Name: "url", Label: "URL", Type: "text", Required: true},
			{Name: "excerpt", Label: "Excerpt", Type: "text"},
		},
	})
	if err != nil {
		return err
	}

	if err := s.upsertSiteSettings(ctx, spaceID, now); err != nil {
		return err
	}
	if err := s.upsertDemoAPIKey(ctx, userID, spaceID, now); err != nil {
		return err
	}

	if err := s.upsertEntry(ctx, userID, spaceID, postCollectionID, now, "weeknight-pasta", map[string]any{
		"title":          "Weeknight lemon pasta",
		"slug":           "weeknight-pasta",
		"excerpt":        "A bright, quick pasta dinner for nights when the kitchen needs to feel easy again.",
		"internal_notes": "Feature this in the homepage hero when we eventually add one.",
		"body": []any{
			map[string]any{"type": "heading", "data": map[string]any{"text": "A pantry-first dinner", "level": 2}},
			map[string]any{"type": "paragraph", "data": map[string]any{"text": "This pasta comes together with olive oil, garlic, lemon zest, and a little parmesan. It is the kind of dinner you can make half distracted and still feel proud of."}},
			map[string]any{"type": "quote", "data": map[string]any{"text": "If the sauce feels too tight, add one more splash of pasta water.", "citation": "John's kitchen notebook"}},
		},
	}); err != nil {
		return err
	}

	if err := s.upsertEntry(ctx, userID, spaceID, postCollectionID, now, "cast-iron-flatbread", map[string]any{
		"title":          "Cast-iron flatbread on a rainy day",
		"slug":           "cast-iron-flatbread",
		"excerpt":        "Soft flatbread, a hot pan, and a good excuse to stay in.",
		"internal_notes": "Editor note: pair this post with a butter photography asset later.",
		"body": []any{
			map[string]any{"type": "paragraph", "data": map[string]any{"text": "A bowl, flour, yogurt, and a little baking powder are enough to get dough on the table quickly."}},
			map[string]any{"type": "code", "data": map[string]any{"language": "text", "code": "2 cups flour\n1 cup yogurt\n1 tsp baking powder\n1 tsp salt"}},
			map[string]any{"type": "paragraph", "data": map[string]any{"text": "Roll each piece thin, cook it in a dry cast-iron skillet, and brush with melted butter while still warm."}},
		},
	}); err != nil {
		return err
	}

	if err := s.upsertEntry(ctx, userID, spaceID, pageCollectionID, now, "about", map[string]any{
		"title": "About John's Kitchen",
		"slug":  "about",
		"body": []any{
			map[string]any{"type": "paragraph", "data": map[string]any{"text": "John's Kitchen is a small cooking journal for practical home meals, pantry experiments, and recipes worth repeating."}},
			map[string]any{"type": "paragraph", "data": map[string]any{"text": "This seed space exists so Dhi always has something public to render after a fresh database reset."}},
		},
	}); err != nil {
		return err
	}

	if err := s.upsertEntry(ctx, userID, spaceID, pageCollectionID, now, "contact", map[string]any{
		"title": "Contact",
		"slug":  "contact",
		"body": []any{
			map[string]any{"type": "paragraph", "data": map[string]any{"text": "For now this is placeholder contact copy. Later phases can turn this into a real form-backed page."}},
		},
	}); err != nil {
		return err
	}

	links := []map[string]any{
		{"title": "Seasonal pantry list", "slug": "seasonal-pantry-list", "url": "https://example.com/pantry", "excerpt": "Staples John keeps around for quick dinners."},
		{"title": "Knife skills playlist", "slug": "knife-skills-playlist", "url": "https://example.com/knife-skills", "excerpt": "Short videos worth watching before a weekend prep session."},
		{"title": "Favorite olive oil shop", "slug": "favorite-olive-oil-shop", "url": "https://example.com/olive-oil", "excerpt": "A pretend link for seed-data testing."},
	}
	for _, link := range links {
		if err := s.upsertEntry(ctx, userID, spaceID, linkCollectionID, now, fmt.Sprint(link["slug"]), link); err != nil {
			return err
		}
	}

	if err := s.seedCommunications(ctx, spaceID, postCollectionID, now); err != nil {
		return err
	}
	if err := s.seedAutomation(ctx, spaceID, now); err != nil {
		return err
	}

	return nil
}

func (s *Service) seedCollaborators(ctx context.Context, spaceID string, now time.Time) error {
	type collaborator struct {
		email string
		name  string
		role  string
	}
	collaborators := []collaborator{
		{email: "alice.editor@example.com", name: "Alice Editor", role: permissions.RoleEditor},
		{email: "marco.author@example.com", name: "Marco Author", role: permissions.RoleAuthor},
		{email: "violet.viewer@example.com", name: "Violet Viewer", role: permissions.RoleViewer},
		{email: "piper.photo@example.com", name: "Piper Photo", role: "photographer"},
	}
	for _, collaborator := range collaborators {
		userID, err := s.upsertUser(ctx, collaborator.email, collaborator.name, false, now)
		if err != nil {
			return err
		}
		if _, err := s.db.ExecContext(ctx, `
INSERT INTO space_members (user_id, space_id, role, joined_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (user_id, space_id) DO UPDATE SET role = EXCLUDED.role;
`, userID, spaceID, collaborator.role, now); err != nil {
			return fmt.Errorf("upsert collaborator membership %s: %w", collaborator.email, err)
		}
	}
	return nil
}

func (s *Service) upsertCustomRoles(ctx context.Context, spaceID string, now time.Time) error {
	capabilitiesJSON, err := json.Marshal(permissions.Capabilities{
		ManageAssets: true,
		ReadAdmin:    true,
	})
	if err != nil {
		return fmt.Errorf("marshal custom role capabilities: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `
INSERT INTO roles (id, space_id, name, label, description, capabilities, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $7)
ON CONFLICT (space_id, name) DO UPDATE
SET label = EXCLUDED.label,
    description = EXCLUDED.description,
    capabilities = EXCLUDED.capabilities,
    updated_at = EXCLUDED.updated_at;
`, seedID("rol", "johns-kitchen:photographer"), spaceID, "photographer", "Photographer", "Can access the admin and manage assets without broader content permissions.", capabilitiesJSON, now)
	if err != nil {
		return fmt.Errorf("upsert custom photographer role: %w", err)
	}
	return nil
}

func (s *Service) upsertOwnerUser(ctx context.Context, now time.Time) (string, error) {
	return s.upsertUser(ctx, "john@example.com", "John Cook", true, now)
}

func (s *Service) upsertUser(ctx context.Context, email, name string, isOwner bool, now time.Time) (string, error) {
	passwordHash, passwordAlgo, err := auth.NewPasswordHasher().Hash("devpassword123")
	if err != nil {
		return "", fmt.Errorf("hash seed password: %w", err)
	}

	var userID string
	err = s.db.QueryRowContext(ctx, `
INSERT INTO users (id, email, password_hash, password_algo, name, is_owner, email_verified, created_at, updated_at, last_login_at)
VALUES ($1, $2, $3, $4, $5, $6, TRUE, $7, $7, $7)
ON CONFLICT (email) DO UPDATE
SET password_hash = EXCLUDED.password_hash,
    password_algo = EXCLUDED.password_algo,
    name = EXCLUDED.name,
    is_owner = EXCLUDED.is_owner,
    email_verified = TRUE,
    updated_at = EXCLUDED.updated_at
RETURNING id;
`, seedID("usr", email), email, passwordHash, passwordAlgo, name, isOwner, now).Scan(&userID)
	if err != nil {
		return "", fmt.Errorf("upsert seed user %s: %w", email, err)
	}
	return userID, nil
}

func (s *Service) upsertJohnsKitchenSpace(ctx context.Context, userID string, now time.Time) (string, error) {
	siteJSON, err := json.Marshal(schema.DefaultSiteSettings("John's Kitchen"))
	if err != nil {
		return "", fmt.Errorf("marshal default site settings: %w", err)
	}

	var spaceID string
	err = s.db.QueryRowContext(ctx, `
INSERT INTO spaces (id, name, slug, description, created_by, created_at, updated_at, site_settings)
VALUES ($1, $2, $3, $4, $5, $6, $6, $7)
ON CONFLICT (slug) DO UPDATE
SET name = EXCLUDED.name,
    description = EXCLUDED.description,
    updated_at = EXCLUDED.updated_at
RETURNING id;
`, seedID("spc", "johns-kitchen"), "John's Kitchen", "johns-kitchen", "A seeded demo space for Phase 6 public-site testing.", userID, now, siteJSON).Scan(&spaceID)
	if err != nil {
		return "", fmt.Errorf("upsert seed space: %w", err)
	}

	if _, err := s.db.ExecContext(ctx, `
INSERT INTO space_members (user_id, space_id, role, joined_at)
VALUES ($1, $2, 'owner', $3)
ON CONFLICT (user_id, space_id) DO UPDATE SET role = EXCLUDED.role;
`, userID, spaceID, now); err != nil {
		return "", fmt.Errorf("upsert seed space membership: %w", err)
	}

	return spaceID, nil
}

func (s *Service) upsertCollection(ctx context.Context, userID, spaceID string, now time.Time, name, label string, schemaDef schema.CollectionSchema) (string, error) {
	schemaJSON, err := json.Marshal(schemaDef)
	if err != nil {
		return "", fmt.Errorf("marshal seed collection schema %s: %w", name, err)
	}

	var collectionID string
	err = s.db.QueryRowContext(ctx, `
INSERT INTO collections (id, space_id, name, label, schema, created_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $7)
ON CONFLICT (space_id, name) DO UPDATE
SET label = EXCLUDED.label,
    schema = EXCLUDED.schema,
    updated_at = EXCLUDED.updated_at
RETURNING id;
`, seedID("col", "johns-kitchen:"+name), spaceID, name, label, schemaJSON, userID, now).Scan(&collectionID)
	if err != nil {
		return "", fmt.Errorf("upsert seed collection %s: %w", name, err)
	}
	return collectionID, nil
}

func (s *Service) upsertSiteSettings(ctx context.Context, spaceID string, now time.Time) error {
	settings, err := schema.ValidateSiteSettings(schema.SiteSettings{
		SiteName:     "John's Kitchen",
		Tagline:      "Small recipes, warm pans, and weeknight cooking notes.",
		PostsPerPage: 6,
		Collections: schema.SiteCollections{
			Posts: "posts",
			Pages: "pages",
			Links: "links",
		},
		Navigation: []schema.NavigationItem{
			{Label: "Home", URL: "/"},
			{Label: "Blog", URL: "/blog"},
			{Label: "About", URL: "/about"},
			{Label: "Links", URL: "/links"},
		},
		SEO: schema.SiteSEO{
			TitleSuffix: "John's Kitchen",
			Description: "A seeded Dhi demo site for recipes, notes, and useful links.",
		},
		Theme: schema.SiteTheme{
			Key: "default",
			Settings: map[string]any{
				"accent_color": "#8c4b2f",
				"show_sidebar": true,
				"footer_text":  "Seeded by Dhi for local development.",
			},
		},
	}, schema.DefaultSiteSettings("John's Kitchen"))
	if err != nil {
		return fmt.Errorf("validate seed site settings: %w", err)
	}

	siteJSON, err := json.Marshal(settings)
	if err != nil {
		return fmt.Errorf("marshal seed site settings: %w", err)
	}

	if _, err := s.db.ExecContext(ctx, `
UPDATE spaces
SET site_settings = $2, updated_at = $3
WHERE id = $1;
`, spaceID, siteJSON, now); err != nil {
		return fmt.Errorf("update seed site settings: %w", err)
	}
	return nil
}

func (s *Service) upsertDemoAPIKey(ctx context.Context, userID, spaceID string, now time.Time) error {
	collectionsJSON, err := json.Marshal([]string{"posts", "pages", "links"})
	if err != nil {
		return fmt.Errorf("marshal seed api key collections: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `
INSERT INTO api_keys (id, space_id, name, token_hash, role, read_only, allowed_collections, created_by, last_used_at, expires_at, revoked_at, created_at)
VALUES ($1, $2, $3, $4, $5, TRUE, $6, $7, NULL, NULL, NULL, $8)
ON CONFLICT (token_hash) DO UPDATE
SET name = EXCLUDED.name,
    role = EXCLUDED.role,
    read_only = EXCLUDED.read_only,
    allowed_collections = EXCLUDED.allowed_collections,
    created_by = EXCLUDED.created_by,
    revoked_at = NULL;
`, seedID("key", "johns-kitchen:demo-api-key"), spaceID, "Seed read-only key", hashSeedToken("sk_dhi_johns_kitchen_demo_readonly"), permissions.RoleViewer, collectionsJSON, userID, now)
	if err != nil {
		return fmt.Errorf("upsert seed api key: %w", err)
	}
	return nil
}

func (s *Service) upsertEntry(ctx context.Context, userID, spaceID, collectionID string, now time.Time, slug string, data map[string]any) error {
	dataJSON, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("marshal seed entry %s: %w", slug, err)
	}

	publishedAt := now
	entryID := seedID("ent", fmt.Sprintf("%s:%s", collectionID, slug))
	_, err = s.db.ExecContext(ctx, `
INSERT INTO entries (id, space_id, collection_id, translation_key, data, status, locale, slug, created_by, updated_by, scheduled_at, published_at, current_version, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, 'published', 'en', $6, $7, $7, NULL, $8, 1, $9, $9)
ON CONFLICT (space_id, collection_id, slug, locale) DO UPDATE
SET data = EXCLUDED.data,
    translation_key = EXCLUDED.translation_key,
    status = EXCLUDED.status,
    updated_by = EXCLUDED.updated_by,
    published_at = EXCLUDED.published_at,
    current_version = EXCLUDED.current_version,
    scheduled_at = NULL,
    updated_at = EXCLUDED.updated_at;
`, entryID, spaceID, collectionID, entryID, dataJSON, slug, userID, publishedAt, now)
	if err != nil {
		return fmt.Errorf("upsert seed entry %s: %w", slug, err)
	}

	versionDataJSON, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("marshal seed entry version %s: %w", slug, err)
	}
	_, err = s.db.ExecContext(ctx, `
INSERT INTO entry_versions (id, entry_id, space_id, collection_id, version, translation_key, data, status, locale, slug, scheduled_at, published_at, created_by, created_at)
VALUES ($1, $2, $3, $4, 1, $5, $6, 'published', 'en', $7, NULL, $8, $9, $10)
ON CONFLICT (entry_id, version) DO UPDATE
SET data = EXCLUDED.data,
    translation_key = EXCLUDED.translation_key,
    status = EXCLUDED.status,
    slug = EXCLUDED.slug,
    published_at = EXCLUDED.published_at,
    created_by = EXCLUDED.created_by,
    created_at = EXCLUDED.created_at;
`, seedID("ver", entryID+":1"), entryID, spaceID, collectionID, entryID, versionDataJSON, slug, publishedAt, userID, now)
	if err != nil {
		return fmt.Errorf("upsert seed entry version %s: %w", slug, err)
	}
	return nil
}

func (s *Service) seedCommunications(ctx context.Context, spaceID, postCollectionID string, now time.Time) error {
	postEntryID := seedID("ent", fmt.Sprintf("%s:%s", postCollectionID, "weeknight-pasta"))

	subscribers := []struct {
		email string
		name  string
	}{
		{email: "mina.reader@example.com", name: "Mina Reader"},
		{email: "sam.weeknight@example.com", name: "Sam Weeknight"},
	}
	for _, subscriber := range subscribers {
		_, err := s.db.ExecContext(ctx, `
INSERT INTO subscribers (id, space_id, email, name, status, unsubscribe_token, metadata, subscribed_at, unsubscribed_at, created_at, updated_at)
VALUES ($1, $2, $3, $4, 'active', $5, '{}'::jsonb, $6, NULL, $6, $6)
ON CONFLICT (space_id, email) DO UPDATE
SET name = EXCLUDED.name,
    status = 'active',
    unsubscribe_token = EXCLUDED.unsubscribe_token,
    unsubscribed_at = NULL,
    updated_at = EXCLUDED.updated_at;
`, seedID("sub", "johns-kitchen:"+subscriber.email), spaceID, subscriber.email, subscriber.name, seedID("unt", subscriber.email), now)
		if err != nil {
			return fmt.Errorf("upsert seed subscriber %s: %w", subscriber.email, err)
		}
	}

	comments := []struct {
		key    string
		name   string
		email  string
		body   string
		status string
	}{
		{key: "comment-1", name: "Rhea", email: "rhea@example.com", body: "Made this tonight and the lemon really carried it.", status: "approved"},
		{key: "comment-2", name: "Omar", email: "omar@example.com", body: "Could you share a gluten-free version later?", status: "pending"},
	}
	for _, comment := range comments {
		approvedAt := any(nil)
		if comment.status == "approved" {
			approvedAt = now
		}
		_, err := s.db.ExecContext(ctx, `
INSERT INTO comments (id, space_id, entry_id, parent_id, author_name, author_email, body, status, approved_at, created_at, updated_at)
VALUES ($1, $2, $3, NULL, $4, $5, $6, $7, $8, $9, $9)
ON CONFLICT (id) DO UPDATE
SET body = EXCLUDED.body,
    status = EXCLUDED.status,
    approved_at = EXCLUDED.approved_at,
    updated_at = EXCLUDED.updated_at;
`, seedID("cmt", "johns-kitchen:"+comment.key), spaceID, postEntryID, comment.name, comment.email, comment.body, comment.status, approvedAt, now)
		if err != nil {
			return fmt.Errorf("upsert seed comment %s: %w", comment.key, err)
		}
	}
	return nil
}

func (s *Service) seedAutomation(ctx context.Context, spaceID string, now time.Time) error {
	webhookEventsJSON, _ := json.Marshal([]string{"entry.published", "comment.approved"})
	webhookHeadersJSON, _ := json.Marshal(map[string]any{"X-Dhi-Demo": "true"})
	_, err := s.db.ExecContext(ctx, `
INSERT INTO webhooks (id, space_id, name, url, events, secret, headers, enabled, retry_count, last_triggered, last_status, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, TRUE, 3, NULL, '', $8, $8)
ON CONFLICT (id) DO UPDATE
SET name = EXCLUDED.name,
    url = EXCLUDED.url,
    events = EXCLUDED.events,
    secret = EXCLUDED.secret,
    headers = EXCLUDED.headers,
    enabled = EXCLUDED.enabled,
    retry_count = EXCLUDED.retry_count,
    updated_at = EXCLUDED.updated_at;
`, seedID("whk", "johns-kitchen:demo-webhook"), spaceID, "Demo webhook", "https://example.com/dhi-webhook", webhookEventsJSON, "demo-secret", webhookHeadersJSON, now)
	if err != nil {
		return fmt.Errorf("upsert seed webhook: %w", err)
	}

	eventTriggerJSON, _ := json.Marshal(map[string]any{"event": "entry.published"})
	eventStepsJSON, _ := json.Marshal([]map[string]any{
		{"type": "log", "label": "Log publish event", "config": map[string]any{"message": "Published {{entry.slug}}"}},
	})
	_, err = s.db.ExecContext(ctx, `
INSERT INTO flows (id, space_id, name, trigger_type, trigger_config, steps, enabled, last_run, run_count, next_run_at, created_at, updated_at)
VALUES ($1, $2, $3, 'event', $4, $5, TRUE, NULL, 0, NULL, $6, $6)
ON CONFLICT (id) DO UPDATE
SET name = EXCLUDED.name,
    trigger_config = EXCLUDED.trigger_config,
    steps = EXCLUDED.steps,
    enabled = EXCLUDED.enabled,
    updated_at = EXCLUDED.updated_at;
`, seedID("flw", "johns-kitchen:publish-flow"), spaceID, "On publish log", eventTriggerJSON, eventStepsJSON, now)
	if err != nil {
		return fmt.Errorf("upsert seed event flow: %w", err)
	}

	scheduleTriggerJSON, _ := json.Marshal(map[string]any{"cron": "*/30 * * * *"})
	scheduleStepsJSON, _ := json.Marshal([]map[string]any{
		{"type": "log", "label": "Scheduled heartbeat", "config": map[string]any{"message": "Heartbeat"}},
	})
	nextRun := now.Add(30 * time.Minute).Truncate(time.Minute)
	_, err = s.db.ExecContext(ctx, `
INSERT INTO flows (id, space_id, name, trigger_type, trigger_config, steps, enabled, last_run, run_count, next_run_at, created_at, updated_at)
VALUES ($1, $2, $3, 'schedule', $4, $5, TRUE, NULL, 0, $6, $7, $7)
ON CONFLICT (id) DO UPDATE
SET name = EXCLUDED.name,
    trigger_config = EXCLUDED.trigger_config,
    steps = EXCLUDED.steps,
    enabled = EXCLUDED.enabled,
    next_run_at = EXCLUDED.next_run_at,
    updated_at = EXCLUDED.updated_at;
`, seedID("flw", "johns-kitchen:schedule-flow"), spaceID, "Half-hour heartbeat", scheduleTriggerJSON, scheduleStepsJSON, nextRun, now)
	if err != nil {
		return fmt.Errorf("upsert seed schedule flow: %w", err)
	}
	return nil
}

func seedID(prefix, key string) string {
	sum := sha1.Sum([]byte(key))
	return prefix + "_" + hex.EncodeToString(sum[:12])
}

func hashSeedToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
