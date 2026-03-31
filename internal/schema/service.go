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

	"dhi/internal/permissions"
)

var ErrNotFound = errors.New("not found")
var ErrForbidden = errors.New("forbidden")

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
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

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Space{}, fmt.Errorf("begin create space transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
INSERT INTO spaces (id, name, slug, description, created_by, created_at, updated_at, site_settings)
VALUES ($1, $2, $3, $4, $5, $6, $6, $7);
`, spaceID, validated.Name, validated.Slug, validated.Description, userID, now, siteSettings)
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
		ID:           spaceID,
		Name:         validated.Name,
		Slug:         validated.Slug,
		Description:  validated.Description,
		Role:         "owner",
		Site:         site,
		Capabilities: permissions.CapabilitiesFor("owner"),
		CreatedAt:    now,
		UpdatedAt:    now,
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
		_, err = tx.ExecContext(ctx, `
INSERT INTO collections (id, space_id, name, label, schema, created_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $7);
`, collectionID, spaceID, collection.Name, collection.Label, schemaJSON, userID, now)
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
SELECT sp.id, sp.name, sp.slug, sp.description, sm.role, sp.site_settings, sp.created_at, sp.updated_at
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
SELECT sp.id, sp.name, sp.slug, sp.description, sm.role, sp.site_settings, sp.created_at, sp.updated_at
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
SELECT id, name, slug, description, '' AS role, site_settings, created_at, updated_at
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

	validated, err := ValidateSiteSettings(input.Site, space.Site)
	if err != nil {
		return Space{}, err
	}

	siteJSON, err := json.Marshal(validated)
	if err != nil {
		return Space{}, fmt.Errorf("marshal site settings: %w", err)
	}

	now := time.Now().UTC()
	if _, err := s.db.ExecContext(ctx, `
UPDATE spaces
SET site_settings = $2, updated_at = $3
WHERE id = $1;
`, space.ID, siteJSON, now); err != nil {
		return Space{}, fmt.Errorf("update site settings: %w", err)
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

	validated, err := ValidateCollectionInput(input)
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

	_, err = s.db.ExecContext(ctx, `
INSERT INTO collections (id, space_id, name, label, schema, created_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $7);
`, collectionID, space.ID, validated.Name, validated.Label, schemaJSON, userID, now)
	if err != nil {
		return Collection{}, fmt.Errorf("insert collection: %w", err)
	}

	return Collection{
		ID:        collectionID,
		SpaceID:   space.ID,
		Name:      validated.Name,
		Label:     validated.Label,
		Schema:    validated.Schema,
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
SELECT id, space_id, name, label, schema, created_at, updated_at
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
SELECT id, space_id, name, label, schema, created_at, updated_at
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

type scanner interface {
	Scan(dest ...any) error
}

func scanSpace(row scanner) (Space, error) {
	var space Space
	var siteJSON []byte
	err := row.Scan(
		&space.ID,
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
	err := row.Scan(
		&collection.ID,
		&collection.SpaceID,
		&collection.Name,
		&collection.Label,
		&schemaJSON,
		&collection.CreatedAt,
		&collection.UpdatedAt,
	)
	if err != nil {
		return Collection{}, err
	}

	if err := json.Unmarshal(schemaJSON, &collection.Schema); err != nil {
		return Collection{}, fmt.Errorf("decode collection schema: %w", err)
	}

	return collection, nil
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
