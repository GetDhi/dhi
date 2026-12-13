package schema

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"dhi/internal/database"
	"dhi/internal/extensionspec"
	"dhi/internal/permissions"
)

var ErrNotFound = errors.New("not found")
var ErrForbidden = errors.New("forbidden")
var ErrConflict = errors.New("conflict")

type Service struct {
	db         *sql.DB
	extensions ExtensionProvider
}

var defaultExtensionProvider ExtensionProvider

type ExtensionProvider interface {
	EnabledFieldTypes(ctx context.Context, spaceSlug string) ([]extensionspec.FieldType, error)
	EnabledNodeTypes(ctx context.Context, spaceSlug string) ([]extensionspec.BlockType, error)
	ListInstalledExtensions(ctx context.Context, spaceSlug string, includeSecrets bool) ([]SpaceExtensionInstall, error)
	ApplyInstalledExtensions(ctx context.Context, spaceSlug string, items []SpaceExtensionInstall) error
}

func NewService(db *sql.DB, providers ...ExtensionProvider) *Service {
	provider := defaultExtensionProvider
	if len(providers) > 0 {
		provider = providers[0]
	}
	return &Service{db: db, extensions: provider}
}

func SetDefaultExtensionProvider(provider ExtensionProvider) {
	defaultExtensionProvider = provider
}

func (s *Service) availableExtensions(ctx context.Context, spaceSlug string) (AvailableExtensions, error) {
	if s.extensions == nil {
		return AvailableExtensions{}, nil
	}
	fieldTypes, err := s.extensions.EnabledFieldTypes(ctx, spaceSlug)
	if err != nil {
		return AvailableExtensions{}, err
	}
	nodeTypes, err := s.extensions.EnabledNodeTypes(ctx, spaceSlug)
	if err != nil {
		return AvailableExtensions{}, err
	}
	return AvailableExtensions{FieldTypes: fieldTypes, NodeTypes: nodeTypes}, nil
}

func (s *Service) CreateSpace(ctx context.Context, userID string, input CreateSpaceInput) (Space, error) {
	if userID == "" {
		return Space{}, ErrForbidden
	}

	validated, err := ValidateSpaceInput(input)
	if err != nil {
		return Space{}, err
	}

	spaceID, err := randomID("spc")
	if err != nil {
		return Space{}, err
	}
	now := time.Now().UTC()
	site := DefaultSiteSettings(validated.Name)
	if def, ok := FindBuiltinTemplate(strings.TrimSpace(input.Template)); ok {
		site.SiteName = firstNonEmpty(def.SiteName, validated.Name)
		site.Navigation = def.Navigation
		site.Theme.Settings = def.ThemeSettings
		switch def.Key {
		case "blog":
			site.Collections.Posts = "posts"
			site.Collections.Pages = "pages"
		case "links":
			site.Collections.Links = "links"
			site.Collections.Pages = "pages"
		case "docs":
			site.Collections.Pages = "pages"
		}
	}
	siteSettings, err := json.Marshal(site)
	if err != nil {
		return Space{}, fmt.Errorf("marshal default site settings: %w", err)
	}

	var organizationID string
	if err := s.db.QueryRowContext(ctx, `
SELECT organization_id
FROM users
WHERE id = $1;
`, userID).Scan(&organizationID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Space{}, ErrForbidden
		}
		return Space{}, fmt.Errorf("load creator organization: %w", err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Space{}, fmt.Errorf("begin create space transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
INSERT INTO spaces (id, organization_id, name, slug, description, created_by, created_at, updated_at, site_settings)
VALUES ($1, $2, $3, $4, $5, $6, $7, $7, $8);
`, spaceID, organizationID, validated.Name, validated.Slug, validated.Description, userID, now, siteSettings)
	if err != nil {
		return Space{}, fmt.Errorf("insert space: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO space_members (user_id, space_id, role, joined_at)
VALUES ($1, $2, 'owner', $3);
`, userID, spaceID, now)
	if err != nil {
		return Space{}, fmt.Errorf("insert space membership: %w", err)
	}

	if templateKey := strings.TrimSpace(input.Template); templateKey != "" {
		if err := s.applyTemplateTx(ctx, tx, userID, spaceID, templateKey, now); err != nil {
			return Space{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return Space{}, fmt.Errorf("commit create space transaction: %w", err)
	}

	return Space{
		ID:             spaceID,
		OrganizationID: organizationID,
		Name:           validated.Name,
		Slug:           validated.Slug,
		Description:    validated.Description,
		Role:           "owner",
		Site:           site,
		Capabilities:   permissions.CapabilitiesFor("owner"),
		CreatedAt:      now,
		UpdatedAt:      now,
	}, nil
}

func (s *Service) applyTemplateTx(ctx context.Context, tx *sql.Tx, userID, spaceID, templateKey string, now time.Time) error {
	def, ok := FindBuiltinTemplate(templateKey)
	if !ok {
		return fmt.Errorf("unknown template %s", templateKey)
	}

	collectionIDs := map[string]string{}
	for _, collection := range def.Collections {
		collectionID, err := randomID("col")
		if err != nil {
			return err
		}
		collectionIDs[collection.Name] = collectionID
		schemaJSON, err := json.Marshal(collection.Schema)
		if err != nil {
			return fmt.Errorf("marshal template collection schema: %w", err)
		}
		settingsJSON, err := json.Marshal(DefaultCollectionSettings())
		if err != nil {
			return fmt.Errorf("marshal template collection settings: %w", err)
		}
		_, err = tx.ExecContext(ctx, `
INSERT INTO collections (id, space_id, name, label, schema, settings, created_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8);
`, collectionID, spaceID, collection.Name, collection.Label, schemaJSON, settingsJSON, userID, now)
		if err != nil {
			return fmt.Errorf("insert template collection %s: %w", collection.Name, err)
		}
	}

	for _, entry := range def.Entries {
		collectionID, ok := collectionIDs[entry.Collection]
		if !ok {
			continue
		}
		entryID, err := randomID("ent")
		if err != nil {
			return err
		}
		dataJSON, err := json.Marshal(entry.Data)
		if err != nil {
			return fmt.Errorf("marshal template entry %s: %w", entry.Slug, err)
		}
		_, err = tx.ExecContext(ctx, `
INSERT INTO entries (id, space_id, collection_id, translation_key, data, status, locale, slug, created_by, updated_by, scheduled_at, published_at, current_version, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, 'published', 'en', $6, $7, $7, NULL, $8, 1, $9, $9);
`, entryID, spaceID, collectionID, entryID, dataJSON, entry.Slug, userID, now, now)
		if err != nil {
			return fmt.Errorf("insert template entry %s: %w", entry.Slug, err)
		}
		_, err = tx.ExecContext(ctx, `
INSERT INTO entry_versions (id, entry_id, space_id, collection_id, version, translation_key, data, status, locale, slug, scheduled_at, published_at, created_by, created_at)
VALUES ($1, $2, $3, $4, 1, $5, $6, 'published', 'en', $7, NULL, $8, $9, $10);
`, mustTemplateID("ver"), entryID, spaceID, collectionID, entryID, dataJSON, entry.Slug, now, userID, now)
		if err != nil {
			return fmt.Errorf("insert template entry version %s: %w", entry.Slug, err)
		}
	}

	return nil
}

func (s *Service) ListSpaces(ctx context.Context, userID string) ([]Space, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT sp.id, sp.organization_id, sp.name, sp.slug, sp.description, sm.role, sp.site_settings, sp.created_at, sp.updated_at
FROM spaces sp
JOIN space_members sm ON sm.space_id = sp.id
WHERE sm.user_id = $1
ORDER BY sp.created_at ASC;
`, userID)
	if err != nil {
		return nil, fmt.Errorf("list spaces: %w", err)
	}
	defer rows.Close()

	var spaces []Space
	for rows.Next() {
		space, err := scanSpace(rows)
		if err != nil {
			return nil, err
		}
		spaces = append(spaces, space)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate spaces: %w", err)
	}

	return spaces, nil
}

func (s *Service) GetSpace(ctx context.Context, userID, slug string) (Space, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT sp.id, sp.organization_id, sp.name, sp.slug, sp.description, sm.role, sp.site_settings, sp.created_at, sp.updated_at
FROM spaces sp
JOIN space_members sm ON sm.space_id = sp.id
WHERE sp.slug = $1 AND sm.user_id = $2;
`, slug, userID)
	space, err := scanSpace(row)
	if err != nil {
		return Space{}, normalizeSpaceLoadError(err, "get space")
	}
	return space, nil
}

func (s *Service) GetPublicSpace(ctx context.Context, slug string) (Space, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT id, organization_id, name, slug, description, '' AS role, site_settings, created_at, updated_at
FROM spaces
WHERE slug = $1;
`, slug)
	space, err := scanSpace(row)
	if err != nil {
		return Space{}, normalizeSpaceLoadError(err, "get public space")
	}
	return space, nil
}

func (s *Service) UpdateSite(ctx context.Context, userID, spaceSlug string, input UpdateSiteInput) (Space, error) {
	space, err := s.GetSpace(ctx, userID, spaceSlug)
	if err != nil {
		return Space{}, err
	}

	merged, err := input.mergeSite(space.Site)
	if err != nil {
		return Space{}, err
	}
	validated, err := ValidateSiteSettings(merged, space.Site)
	if err != nil {
		return Space{}, err
	}

	siteJSON, err := json.Marshal(validated)
	if err != nil {
		return Space{}, fmt.Errorf("marshal site settings: %w", err)
	}

	now := time.Now().UTC()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Space{}, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE spaces SET site_settings=$2,updated_at=$3 WHERE id=$1`, space.ID, siteJSON, now); err != nil {
		return Space{}, fmt.Errorf("update site settings: %w", err)
	}
	if validated.Regional.Timezone != space.Site.Regional.Timezone {
		// Recurring schedules follow wall time; single dated schedules remain UTC instants.
		if _, err := tx.ExecContext(ctx, `UPDATE flows SET next_run_at=NULL,updated_at=$2 WHERE space_id=$1 AND trigger_type='schedule'`, space.ID, now); err != nil {
			return Space{}, fmt.Errorf("invalidate recurring schedules: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return Space{}, err
	}

	space.Site = validated
	space.UpdatedAt = now
	return space, nil
}

func (s *Service) CreateCollection(ctx context.Context, userID, spaceSlug string, input CreateCollectionInput) (Collection, error) {
	space, err := s.GetSpace(ctx, userID, spaceSlug)
	if err != nil {
		return Collection{}, err
	}

	available, err := s.availableExtensions(ctx, spaceSlug)
	if err != nil {
		return Collection{}, fmt.Errorf("load available extensions: %w", err)
	}
	validated, err := ValidateCollectionInputWithExtensions(input, available)
	if err != nil {
		return Collection{}, err
	}

	collectionID, err := randomID("col")
	if err != nil {
		return Collection{}, err
	}
	now := time.Now().UTC()
	schemaJSON, err := json.Marshal(validated.Schema)
	if err != nil {
		return Collection{}, fmt.Errorf("marshal collection schema: %w", err)
	}
	settingsJSON, err := json.Marshal(validated.Settings)
	if err != nil {
		return Collection{}, fmt.Errorf("marshal collection settings: %w", err)
	}

	_, err = s.db.ExecContext(ctx, `
INSERT INTO collections (id, space_id, name, label, schema, settings, created_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8);
`, collectionID, space.ID, validated.Name, validated.Label, schemaJSON, settingsJSON, userID, now)
	if err != nil {
		return Collection{}, fmt.Errorf("insert collection: %w", err)
	}

	return Collection{
		ID:        collectionID,
		SpaceID:   space.ID,
		Name:      validated.Name,
		Label:     validated.Label,
		Schema:    validated.Schema,
		Settings:  validated.Settings,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func (s *Service) ListCollections(ctx context.Context, userID, spaceSlug string) ([]Collection, error) {
	space, err := s.GetSpace(ctx, userID, spaceSlug)
	if err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(ctx, `
SELECT id, space_id, name, label, schema, settings, created_at, updated_at
FROM collections
WHERE space_id = $1
ORDER BY created_at ASC;
`, space.ID)
	if err != nil {
		return nil, fmt.Errorf("list collections: %w", err)
	}
	defer rows.Close()

	var collections []Collection
	for rows.Next() {
		collection, err := scanCollection(rows)
		if err != nil {
			return nil, err
		}
		collections = append(collections, collection)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate collections: %w", err)
	}

	return collections, nil
}

func (s *Service) GetCollection(ctx context.Context, userID, spaceSlug, collectionName string) (Collection, error) {
	space, err := s.GetSpace(ctx, userID, spaceSlug)
	if err != nil {
		return Collection{}, err
	}

	row := s.db.QueryRowContext(ctx, `
SELECT id, space_id, name, label, schema, settings, created_at, updated_at
FROM collections
WHERE space_id = $1 AND name = $2;
`, space.ID, collectionName)

	collection, err := scanCollection(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Collection{}, ErrNotFound
		}
		return Collection{}, err
	}
	return collection, nil
}

func (s *Service) UpdateCollection(ctx context.Context, userID, spaceSlug, collectionName string, input UpdateCollectionInput) (Collection, error) {
	existing, err := s.GetCollection(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return Collection{}, err
	}

	label := strings.TrimSpace(input.Label)
	if label == "" {
		label = existing.Label
	}
	available, err := s.availableExtensions(ctx, spaceSlug)
	if err != nil {
		return Collection{}, fmt.Errorf("load available extensions: %w", err)
	}
	validated, err := ValidateCollectionInputWithExtensions(CreateCollectionInput{
		Name:     existing.Name,
		Label:    label,
		Schema:   input.Schema,
		Settings: input.Settings,
	}, available)
	if err != nil {
		return Collection{}, err
	}

	schemaJSON, err := json.Marshal(validated.Schema)
	if err != nil {
		return Collection{}, fmt.Errorf("marshal collection schema: %w", err)
	}
	settingsJSON, err := json.Marshal(validated.Settings)
	if err != nil {
		return Collection{}, fmt.Errorf("marshal collection settings: %w", err)
	}

	now := time.Now().UTC()
	if _, err := s.db.ExecContext(ctx, `
UPDATE collections
SET label = $2, schema = $3, settings = $4, updated_at = $5
WHERE id = $1;
`, existing.ID, validated.Label, schemaJSON, settingsJSON, now); err != nil {
		if conflict := database.UniqueFieldViolation(err); conflict != nil {
			return Collection{}, conflict
		}
		return Collection{}, fmt.Errorf("update collection: %w", err)
	}

	existing.Label = validated.Label
	existing.Schema = validated.Schema
	existing.Settings = validated.Settings
	existing.UpdatedAt = now
	return existing, nil
}

func (s *Service) UpdateCollectionListViewSettings(ctx context.Context, userID, spaceSlug, collectionName string, input CollectionListViewSettings) (Collection, error) {
	existing, err := s.GetCollection(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return Collection{}, err
	}

	existing.Settings.ListView = normalizeCollectionListViewSettings(input, existing.Schema)
	settingsJSON, err := json.Marshal(existing.Settings)
	if err != nil {
		return Collection{}, fmt.Errorf("marshal collection settings: %w", err)
	}

	now := time.Now().UTC()
	if _, err := s.db.ExecContext(ctx, `
UPDATE collections
SET settings = $2, updated_at = $3
WHERE id = $1;
`, existing.ID, settingsJSON, now); err != nil {
		return Collection{}, fmt.Errorf("update collection list view settings: %w", err)
	}

	existing.UpdatedAt = now
	return existing, nil
}

func (s *Service) GetCollectionViewPreference(ctx context.Context, userID, spaceSlug, collectionName string) (UserCollectionViewPreference, error) {
	collection, err := s.GetCollection(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return UserCollectionViewPreference{}, err
	}

	row := s.db.QueryRowContext(ctx, `
SELECT settings, visible_columns, preferred_view, updated_at
FROM user_collection_view_preferences
WHERE user_id = $1 AND collection_id = $2;
`, userID, collection.ID)

	var settingsJSON []byte
	var columnsJSON []byte
	var preference UserCollectionViewPreference
	preference.UserID = userID
	preference.CollectionID = collection.ID
	err = row.Scan(&settingsJSON, &columnsJSON, &preference.PreferredView, &preference.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return preference, nil
		}
		return UserCollectionViewPreference{}, fmt.Errorf("load collection view preference: %w", err)
	}
	if len(settingsJSON) > 0 {
		if err := json.Unmarshal(settingsJSON, &preference); err != nil {
			return UserCollectionViewPreference{}, fmt.Errorf("decode collection view preference settings: %w", err)
		}
	}
	if len(columnsJSON) > 0 {
		if err := json.Unmarshal(columnsJSON, &preference.VisibleColumns); err != nil {
			return UserCollectionViewPreference{}, fmt.Errorf("decode collection view preference columns: %w", err)
		}
	}
	preference = normalizeUserCollectionViewPreference(preference, collection.Schema)
	return preference, nil
}

func (s *Service) UpdateCollectionViewPreference(ctx context.Context, userID, spaceSlug, collectionName string, input UpdateUserCollectionViewPreferenceInput) (UserCollectionViewPreference, error) {
	collection, err := s.GetCollection(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return UserCollectionViewPreference{}, err
	}

	preference := normalizeUserCollectionViewPreference(UserCollectionViewPreference{
		UserID:         userID,
		CollectionID:   collection.ID,
		General:        input.General,
		Table:          input.Table,
		List:           input.List,
		Grid:           input.Grid,
		Kanban:         input.Kanban,
		Calendar:       input.Calendar,
		VisibleColumns: input.VisibleColumns,
		PreferredView:  input.PreferredView,
	}, collection.Schema)
	settingsJSON, err := json.Marshal(preference)
	if err != nil {
		return UserCollectionViewPreference{}, fmt.Errorf("marshal collection view preference settings: %w", err)
	}
	columnsJSON, err := json.Marshal(preference.VisibleColumns)
	if err != nil {
		return UserCollectionViewPreference{}, fmt.Errorf("marshal collection view preference columns: %w", err)
	}

	now := time.Now().UTC()
	if _, err := s.db.ExecContext(ctx, `
INSERT INTO user_collection_view_preferences (user_id, collection_id, settings, visible_columns, preferred_view, updated_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (user_id, collection_id)
DO UPDATE SET settings = EXCLUDED.settings, visible_columns = EXCLUDED.visible_columns, preferred_view = EXCLUDED.preferred_view, updated_at = EXCLUDED.updated_at;
`, userID, collection.ID, settingsJSON, columnsJSON, preference.PreferredView, now); err != nil {
		return UserCollectionViewPreference{}, fmt.Errorf("save collection view preference: %w", err)
	}

	preference.UpdatedAt = now
	return preference, nil
}

func (s *Service) DeleteCollectionViewPreference(ctx context.Context, userID, spaceSlug, collectionName string) error {
	collection, err := s.GetCollection(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return err
	}

	if _, err := s.db.ExecContext(ctx, `
DELETE FROM user_collection_view_preferences
WHERE user_id = $1 AND collection_id = $2;
`, userID, collection.ID); err != nil {
		return fmt.Errorf("delete collection view preference: %w", err)
	}
	return nil
}

func (s *Service) DeleteCollection(ctx context.Context, userID, spaceSlug, collectionName string) error {
	space, err := s.GetSpace(ctx, userID, spaceSlug)
	if err != nil {
		return err
	}

	existing, err := s.GetCollection(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return err
	}

	if referencesSiteCollection(space.Site.Collections, existing.Name) {
		return fmt.Errorf("%w: collection %q is referenced by site settings", ErrConflict, existing.Name)
	}

	usedBy, err := s.referencingCollections(ctx, space.ID, existing.Name)
	if err != nil {
		return err
	}
	if len(usedBy) > 0 {
		return fmt.Errorf("%w: collection %q is referenced by relation fields in %s", ErrConflict, existing.Name, strings.Join(usedBy, ", "))
	}

	var entryCount int
	if err := s.db.QueryRowContext(ctx, `
SELECT COUNT(*)
FROM entries
WHERE space_id = $1 AND collection_id = $2;
`, space.ID, existing.ID).Scan(&entryCount); err != nil {
		return fmt.Errorf("count collection entries: %w", err)
	}
	if entryCount > 0 {
		return fmt.Errorf("%w: collection %q still has %d entries", ErrConflict, existing.Name, entryCount)
	}

	result, err := s.db.ExecContext(ctx, `
DELETE FROM collections
WHERE id = $1;
`, existing.ID)
	if err != nil {
		return fmt.Errorf("delete collection: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete collection rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

func (s *Service) referencingCollections(ctx context.Context, spaceID, targetName string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT name, schema
FROM collections
WHERE space_id = $1 AND name <> $2;
`, spaceID, targetName)
	if err != nil {
		return nil, fmt.Errorf("list collection references: %w", err)
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		var schemaJSON []byte
		if err := rows.Scan(&name, &schemaJSON); err != nil {
			return nil, fmt.Errorf("scan collection reference: %w", err)
		}

		var def CollectionSchema
		if err := json.Unmarshal(schemaJSON, &def); err != nil {
			return nil, fmt.Errorf("decode referencing collection schema: %w", err)
		}

		for _, field := range def.Fields {
			if field.Type == "relation" && field.Target == targetName {
				names = append(names, name)
				break
			}
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate collection references: %w", err)
	}

	return names, nil
}

func referencesSiteCollection(collections SiteCollections, target string) bool {
	return collections.Posts == target || collections.Pages == target || collections.Links == target
}

type scanner interface {
	Scan(dest ...any) error
}

func scanSpace(row scanner) (Space, error) {
	var space Space
	var siteJSON []byte
	err := row.Scan(
		&space.ID,
		&space.OrganizationID,
		&space.Name,
		&space.Slug,
		&space.Description,
		&space.Role,
		&siteJSON,
		&space.CreatedAt,
		&space.UpdatedAt,
	)
	if err != nil {
		return Space{}, err
	}

	if len(siteJSON) == 0 {
		space.Site = DefaultSiteSettings(space.Name)
		return space, nil
	}
	if err := json.Unmarshal(siteJSON, &space.Site); err != nil {
		return Space{}, fmt.Errorf("decode site settings: %w", err)
	}
	validated, err := ValidateSiteSettings(space.Site, DefaultSiteSettings(space.Name))
	if err != nil {
		return Space{}, fmt.Errorf("normalize site settings: %w", err)
	}
	space.Site = validated
	space.Capabilities = permissions.CapabilitiesFor(space.Role)
	return space, nil
}

func scanCollection(row scanner) (Collection, error) {
	var collection Collection
	var schemaJSON []byte
	var settingsJSON []byte
	err := row.Scan(
		&collection.ID,
		&collection.SpaceID,
		&collection.Name,
		&collection.Label,
		&schemaJSON,
		&settingsJSON,
		&collection.CreatedAt,
		&collection.UpdatedAt,
	)
	if err != nil {
		return Collection{}, err
	}

	if err := json.Unmarshal(schemaJSON, &collection.Schema); err != nil {
		return Collection{}, fmt.Errorf("decode collection schema: %w", err)
	}
	if len(settingsJSON) == 0 {
		collection.Settings = DefaultCollectionSettings()
		collection.Settings.ListView = normalizeCollectionListViewSettings(collection.Settings.ListView, collection.Schema)
		return collection, nil
	}
	if err := json.Unmarshal(settingsJSON, &collection.Settings); err != nil {
		return Collection{}, fmt.Errorf("decode collection settings: %w", err)
	}
	validatedSettings, err := ValidateCollectionSettings(collection.Settings)
	if err != nil {
		return Collection{}, fmt.Errorf("normalize collection settings: %w", err)
	}
	validatedSettings.ListView = normalizeCollectionListViewSettings(validatedSettings.ListView, collection.Schema)
	collection.Settings = validatedSettings

	return collection, nil
}

func normalizeUserCollectionViewPreference(input UserCollectionViewPreference, schema CollectionSchema) UserCollectionViewPreference {
	fieldNames := map[string]struct{}{}
	fieldTypes := map[string]string{}
	for _, field := range schema.Fields {
		fieldNames[field.Name] = struct{}{}
		fieldTypes[field.Name] = field.Type
	}

	if input.General.PrimaryField == "" && input.PreferredView == "" && len(input.VisibleColumns) > 0 {
		input.Table.VisibleColumns = input.VisibleColumns
	}
	if input.Table.VisibleColumns == nil && input.VisibleColumns != nil {
		input.Table.VisibleColumns = input.VisibleColumns
	}
	if input.General.PreferredView == "" {
		input.General.PreferredView = input.PreferredView
	}

	if candidate := normalizeIdentifier(input.General.PrimaryField); candidate != "" {
		if len(fieldNames) == 0 {
			input.General.PrimaryField = candidate
		} else if _, ok := fieldNames[candidate]; ok {
			input.General.PrimaryField = candidate
		} else {
			input.General.PrimaryField = ""
		}
	} else {
		input.General.PrimaryField = ""
	}

	input.Table = normalizeTableViewSettings(input.Table, fieldNames, CollectionTableViewSettings{})
	input.List = normalizeLayoutViewSettings(input.List, fieldNames, CollectionLayoutViewSettings{})
	input.Grid = normalizeLayoutViewSettings(input.Grid, fieldNames, CollectionLayoutViewSettings{})
	input.Kanban = normalizeKanbanViewSettings(input.Kanban, fieldNames, fieldTypes, CollectionKanbanViewSettings{})
	input.Calendar = normalizeCalendarViewSettings(input.Calendar, fieldNames, fieldTypes, CollectionCalendarViewSettings{})

	view := strings.TrimSpace(strings.ToLower(input.General.PreferredView))
	if _, ok := validCollectionViews[view]; ok {
		input.General.PreferredView = view
	} else {
		input.General.PreferredView = ""
	}
	if input.Table.VisibleColumns != nil {
		input.VisibleColumns = append([]string(nil), input.Table.VisibleColumns...)
	} else {
		input.VisibleColumns = nil
	}
	input.PreferredView = input.General.PreferredView

	return input
}

func normalizeSpaceLoadError(err error, operation string) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return fmt.Errorf("%s: %w", operation, err)
}

func randomID(prefix string) (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate %s id: %w", prefix, err)
	}
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(buf)), nil
}

func mustTemplateID(prefix string) string {
	id, err := randomID(prefix)
	if err != nil {
		panic(err)
	}
	return id
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
