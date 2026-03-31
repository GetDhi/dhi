package schema

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

type SpaceTemplate struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

type SpaceExport struct {
	Space        CreateSpaceInput `json:"space"`
	SiteSettings SiteSettings     `json:"site_settings"`
	Collections  []Collection     `json:"collections"`
	Entries      []ExportEntry    `json:"entries"`
}

type ExportEntry struct {
	Collection     string         `json:"collection"`
	Data           map[string]any `json:"data"`
	Status         string         `json:"status"`
	Locale         string         `json:"locale"`
	TranslationKey string         `json:"translation_key"`
	Slug           string         `json:"slug"`
}

type ImportSpaceInput struct {
	Space        CreateSpaceInput `json:"space"`
	SiteSettings SiteSettings     `json:"site_settings"`
	Collections  []Collection     `json:"collections"`
	Entries      []ExportEntry    `json:"entries"`
}

func (s *Service) ListTemplates() []SpaceTemplate {
	defs := BuiltinTemplates()
	out := make([]SpaceTemplate, 0, len(defs))
	for _, def := range defs {
		out = append(out, SpaceTemplate{Key: def.Key, Label: def.Label, Description: def.Description})
	}
	return out
}

func (s *Service) ListDomains(ctx context.Context, userID, spaceSlug string) ([]Domain, error) {
	space, err := s.GetSpace(ctx, userID, spaceSlug)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT id, space_id, domain, is_primary, verified_at, created_at, updated_at
FROM domains
WHERE space_id = $1
ORDER BY created_at ASC;
`, space.ID)
	if err != nil {
		return nil, fmt.Errorf("list domains: %w", err)
	}
	defer rows.Close()
	domains := []Domain{}
	for rows.Next() {
		var domain Domain
		if err := rows.Scan(&domain.ID, &domain.SpaceID, &domain.Domain, &domain.IsPrimary, &domain.VerifiedAt, &domain.CreatedAt, &domain.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan domain: %w", err)
		}
		domains = append(domains, domain)
	}
	return domains, rows.Err()
}

func (s *Service) CreateDomain(ctx context.Context, userID, spaceSlug string, input CreateDomainInput) (Domain, error) {
	space, err := s.GetSpace(ctx, userID, spaceSlug)
	if err != nil {
		return Domain{}, err
	}
	now := time.Now().UTC()
	domainID, err := randomID("dom")
	if err != nil {
		return Domain{}, err
	}
	if input.IsPrimary {
		if _, err := s.db.ExecContext(ctx, `UPDATE domains SET is_primary = FALSE, updated_at = NOW() WHERE space_id = $1;`, space.ID); err != nil {
			return Domain{}, fmt.Errorf("clear primary domains: %w", err)
		}
	}
	row := s.db.QueryRowContext(ctx, `
INSERT INTO domains (id, space_id, domain, is_primary, verified_at, created_at, updated_at)
VALUES ($1, $2, $3, $4, NULL, $5, $5)
RETURNING id, space_id, domain, is_primary, verified_at, created_at, updated_at;
`, domainID, space.ID, input.Domain, input.IsPrimary, now)
	var domain Domain
	if err := row.Scan(&domain.ID, &domain.SpaceID, &domain.Domain, &domain.IsPrimary, &domain.VerifiedAt, &domain.CreatedAt, &domain.UpdatedAt); err != nil {
		return Domain{}, fmt.Errorf("insert domain: %w", err)
	}
	return domain, nil
}

func (s *Service) GetPublicSpaceByDomain(ctx context.Context, host string) (Space, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT sp.id, sp.name, sp.slug, sp.description, '' AS role, sp.site_settings, sp.created_at, sp.updated_at
FROM domains d
JOIN spaces sp ON sp.id = d.space_id
WHERE d.domain = $1;
`, host)
	space, err := scanSpace(row)
	if err != nil {
		return Space{}, normalizeSpaceLoadError(err, "get public space by domain")
	}
	return space, nil
}

func (s *Service) ExportSpace(ctx context.Context, userID, spaceSlug string) (SpaceExport, error) {
	space, err := s.GetSpace(ctx, userID, spaceSlug)
	if err != nil {
		return SpaceExport{}, err
	}
	collections, err := s.ListCollections(ctx, userID, spaceSlug)
	if err != nil {
		return SpaceExport{}, err
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT c.name, e.data, e.status, e.locale, e.translation_key, COALESCE(e.slug, '')
FROM entries e
JOIN collections c ON c.id = e.collection_id
WHERE e.space_id = $1
ORDER BY c.name ASC, e.created_at ASC;
`, space.ID)
	if err != nil {
		return SpaceExport{}, fmt.Errorf("export entries: %w", err)
	}
	defer rows.Close()
	entries := []ExportEntry{}
	for rows.Next() {
		var entry ExportEntry
		var dataJSON []byte
		if err := rows.Scan(&entry.Collection, &dataJSON, &entry.Status, &entry.Locale, &entry.TranslationKey, &entry.Slug); err != nil {
			return SpaceExport{}, fmt.Errorf("scan export entry: %w", err)
		}
		if err := json.Unmarshal(dataJSON, &entry.Data); err != nil {
			return SpaceExport{}, fmt.Errorf("decode export entry data: %w", err)
		}
		entries = append(entries, entry)
	}
	return SpaceExport{
		Space: CreateSpaceInput{
			Name:        space.Name + " Imported",
			Slug:        space.Slug + "-imported",
			Description: space.Description,
		},
		SiteSettings: space.Site,
		Collections:  collections,
		Entries:      entries,
	}, rows.Err()
}

func (s *Service) ImportSpace(ctx context.Context, userID string, input ImportSpaceInput) (Space, error) {
	space, err := s.CreateSpace(ctx, userID, input.Space)
	if err != nil {
		return Space{}, err
	}
	if _, err := s.UpdateSite(ctx, userID, space.Slug, UpdateSiteInput{Site: input.SiteSettings}); err != nil {
		return Space{}, err
	}
	if len(input.Collections) == 0 {
		return s.GetSpace(ctx, userID, space.Slug)
	}
	for _, collection := range input.Collections {
		_, err := s.CreateCollection(ctx, userID, space.Slug, CreateCollectionInput{Name: collection.Name, Label: collection.Label, Schema: collection.Schema})
		if err != nil {
			return Space{}, err
		}
	}
	collectionMap := map[string]Collection{}
	collections, err := s.ListCollections(ctx, userID, space.Slug)
	if err != nil {
		return Space{}, err
	}
	for _, collection := range collections {
		collectionMap[collection.Name] = collection
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Space{}, fmt.Errorf("begin import entries transaction: %w", err)
	}
	defer tx.Rollback()

	now := time.Now().UTC()
	for _, entry := range input.Entries {
		collection, ok := collectionMap[entry.Collection]
		if !ok {
			continue
		}
		entryID, err := randomID("ent")
		if err != nil {
			return Space{}, err
		}
		dataJSON, err := json.Marshal(entry.Data)
		if err != nil {
			return Space{}, fmt.Errorf("marshal import entry: %w", err)
		}
		_, err = tx.ExecContext(ctx, `
INSERT INTO entries (id, space_id, collection_id, translation_key, data, status, locale, slug, created_by, updated_by, scheduled_at, published_at, current_version, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, NULLIF($8, ''), $9, $9, NULL, CASE WHEN $6 = 'published' THEN $10 ELSE NULL END, 1, $10, $10);
`, entryID, space.ID, collection.ID, firstNonEmpty(entry.TranslationKey, entryID), dataJSON, entry.Status, firstNonEmpty(entry.Locale, space.Site.Localization.DefaultLocale), entry.Slug, userID, now)
		if err != nil {
			return Space{}, fmt.Errorf("insert import entry: %w", err)
		}
		_, err = tx.ExecContext(ctx, `
INSERT INTO entry_versions (id, entry_id, space_id, collection_id, version, translation_key, data, status, locale, slug, scheduled_at, published_at, created_by, created_at)
VALUES ($1, $2, $3, $4, 1, $5, $6, $7, $8, NULLIF($9, ''), NULL, CASE WHEN $7 = 'published' THEN $10 ELSE NULL END, $11, $10);
`, mustTemplateID("ver"), entryID, space.ID, collection.ID, firstNonEmpty(entry.TranslationKey, entryID), dataJSON, entry.Status, firstNonEmpty(entry.Locale, space.Site.Localization.DefaultLocale), entry.Slug, now, userID)
		if err != nil {
			return Space{}, fmt.Errorf("insert import entry version: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return Space{}, fmt.Errorf("commit import entries transaction: %w", err)
	}
	return s.GetSpace(ctx, userID, space.Slug)
}
