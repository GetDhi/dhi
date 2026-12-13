package schema

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"sort"
	"strings"
	"time"
)

type SpaceTemplate struct {
	Key          string                    `json:"key"`
	Label        string                    `json:"label"`
	Description  string                    `json:"description"`
	SiteName     string                    `json:"site_name"`
	Navigation   []NavigationItem          `json:"navigation"`
	Collections  []SpaceTemplateCollection `json:"collections"`
	SampleRoutes []string                  `json:"sample_routes"`
	EntryCount   int                       `json:"entry_count"`
}

type SpaceTemplateCollection struct {
	Name   string   `json:"name"`
	Label  string   `json:"label"`
	Fields []string `json:"fields"`
}

type SpaceExport struct {
	Meta         SpaceTransferMeta       `json:"meta"`
	Space        CreateSpaceInput        `json:"space"`
	SiteSettings SiteSettings            `json:"site_settings"`
	Extensions   []SpaceExtensionInstall `json:"extensions,omitempty"`
	Collections  []Collection            `json:"collections"`
	Entries      []ExportEntry           `json:"entries"`
}

type SpaceExtensionInstall struct {
	Key              string         `json:"key"`
	Enabled          bool           `json:"enabled"`
	InstalledVersion string         `json:"installed_version,omitempty"`
	Settings         map[string]any `json:"settings,omitempty"`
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
	Meta         SpaceTransferMeta       `json:"meta"`
	Space        CreateSpaceInput        `json:"space"`
	SiteSettings SiteSettings            `json:"site_settings"`
	Extensions   []SpaceExtensionInstall `json:"extensions,omitempty"`
	Collections  []Collection            `json:"collections"`
	Entries      []ExportEntry           `json:"entries"`
}

type SpaceTransferMeta struct {
	SchemaVersion int       `json:"schema_version"`
	ExportedAt    time.Time `json:"exported_at"`
	SourceSpace   string    `json:"source_space,omitempty"`
}

type ImportValidationResult struct {
	Valid       bool     `json:"valid"`
	Errors      []string `json:"errors,omitempty"`
	Warnings    []string `json:"warnings,omitempty"`
	Collections int      `json:"collections"`
	Entries     int      `json:"entries"`
	Locales     []string `json:"locales,omitempty"`
	Suggested   struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	} `json:"suggested"`
}

func (s *Service) ListTemplates() []SpaceTemplate {
	defs := BuiltinTemplates()
	out := make([]SpaceTemplate, 0, len(defs))
	for _, def := range defs {
		collections := make([]SpaceTemplateCollection, 0, len(def.Collections))
		for _, collection := range def.Collections {
			fields := make([]string, 0, len(collection.Schema.Fields))
			for _, field := range collection.Schema.Fields {
				fields = append(fields, field.Label)
			}
			collections = append(collections, SpaceTemplateCollection{
				Name:   collection.Name,
				Label:  collection.Label,
				Fields: fields,
			})
		}
		out = append(out, SpaceTemplate{
			Key:          def.Key,
			Label:        def.Label,
			Description:  def.Description,
			SiteName:     def.SiteName,
			Navigation:   append([]NavigationItem(nil), def.Navigation...),
			Collections:  collections,
			SampleRoutes: append([]string(nil), def.SampleRoutes...),
			EntryCount:   len(def.Entries),
		})
	}
	return out
}

func (s *Service) ListDomains(ctx context.Context, userID, spaceSlug string) ([]Domain, error) {
	space, err := s.GetSpace(ctx, userID, spaceSlug)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT id, space_id, domain, is_primary, verified_at, COALESCE(verification_host, ''), COALESCE(verification_value, ''), COALESCE(health_status, 'pending'), COALESCE(health_message, ''), last_checked_at, created_at, updated_at
FROM domains
WHERE space_id = $1
ORDER BY is_primary DESC, created_at ASC;
`, space.ID)
	if err != nil {
		return nil, fmt.Errorf("list domains: %w", err)
	}
	defer rows.Close()
	domains := []Domain{}
	for rows.Next() {
		var domain Domain
		if err := rows.Scan(&domain.ID, &domain.SpaceID, &domain.Domain, &domain.IsPrimary, &domain.VerifiedAt, &domain.VerificationHost, &domain.VerificationValue, &domain.HealthStatus, &domain.HealthMessage, &domain.LastCheckedAt, &domain.CreatedAt, &domain.UpdatedAt); err != nil {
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
	domainName, err := ValidateDomainName(input.Domain)
	if err != nil {
		return Domain{}, err
	}
	now := time.Now().UTC()
	domainID, err := randomID("dom")
	if err != nil {
		return Domain{}, err
	}
	verificationValue, err := randomDomainVerificationValue()
	if err != nil {
		return Domain{}, err
	}
	verificationHost := "_dhi-verify." + domainName
	if input.IsPrimary {
		if _, err := s.db.ExecContext(ctx, `UPDATE domains SET is_primary = FALSE, updated_at = NOW() WHERE space_id = $1;`, space.ID); err != nil {
			return Domain{}, fmt.Errorf("clear primary domains: %w", err)
		}
	}
	row := s.db.QueryRowContext(ctx, `
INSERT INTO domains (id, space_id, domain, is_primary, verified_at, verification_host, verification_value, health_status, health_message, last_checked_at, created_at, updated_at)
VALUES ($1, $2, $3, $4, NULL, $5, $6, 'pending', 'Add the verification TXT record, then run verification.', NULL, $7, $7)
RETURNING id, space_id, domain, is_primary, verified_at, verification_host, verification_value, health_status, health_message, last_checked_at, created_at, updated_at;
`, domainID, space.ID, domainName, input.IsPrimary, verificationHost, verificationValue, now)
	var domain Domain
	if err := row.Scan(&domain.ID, &domain.SpaceID, &domain.Domain, &domain.IsPrimary, &domain.VerifiedAt, &domain.VerificationHost, &domain.VerificationValue, &domain.HealthStatus, &domain.HealthMessage, &domain.LastCheckedAt, &domain.CreatedAt, &domain.UpdatedAt); err != nil {
		return Domain{}, fmt.Errorf("insert domain: %w", err)
	}
	return domain, nil
}

func (s *Service) UpdateDomain(ctx context.Context, userID, spaceSlug, domainID string, input UpdateDomainInput) (Domain, error) {
	space, err := s.GetSpace(ctx, userID, spaceSlug)
	if err != nil {
		return Domain{}, err
	}
	existing, err := s.getDomain(ctx, space.ID, domainID)
	if err != nil {
		return Domain{}, err
	}
	domainName, err := ValidateDomainName(input.Domain)
	if err != nil {
		return Domain{}, err
	}
	now := time.Now().UTC()
	if input.IsPrimary {
		if _, err := s.db.ExecContext(ctx, `UPDATE domains SET is_primary = FALSE, updated_at = NOW() WHERE space_id = $1 AND id <> $2;`, space.ID, domainID); err != nil {
			return Domain{}, fmt.Errorf("clear primary domains: %w", err)
		}
	}
	verifiedAt := existing.VerifiedAt
	verificationHost := existing.VerificationHost
	verificationValue := existing.VerificationValue
	healthStatus := existing.HealthStatus
	healthMessage := existing.HealthMessage
	lastCheckedAt := existing.LastCheckedAt
	if existing.Domain != domainName {
		verifiedAt = nil
		lastCheckedAt = nil
		healthStatus = "pending"
		healthMessage = "Domain changed. Update the verification TXT record, then verify again."
		verificationValue, err = randomDomainVerificationValue()
		if err != nil {
			return Domain{}, err
		}
		verificationHost = "_dhi-verify." + domainName
	}
	row := s.db.QueryRowContext(ctx, `
UPDATE domains
SET domain = $3,
    is_primary = $4,
    verified_at = $5,
    verification_host = $6,
    verification_value = $7,
    health_status = $8,
    health_message = $9,
    last_checked_at = $10,
    updated_at = $11
WHERE id = $1 AND space_id = $2
RETURNING id, space_id, domain, is_primary, verified_at, verification_host, verification_value, health_status, health_message, last_checked_at, created_at, updated_at;
`, domainID, space.ID, domainName, input.IsPrimary, verifiedAt, verificationHost, verificationValue, healthStatus, healthMessage, lastCheckedAt, now)
	var domain Domain
	if err := row.Scan(&domain.ID, &domain.SpaceID, &domain.Domain, &domain.IsPrimary, &domain.VerifiedAt, &domain.VerificationHost, &domain.VerificationValue, &domain.HealthStatus, &domain.HealthMessage, &domain.LastCheckedAt, &domain.CreatedAt, &domain.UpdatedAt); err != nil {
		return Domain{}, fmt.Errorf("update domain: %w", err)
	}
	return domain, nil
}

func (s *Service) DeleteDomain(ctx context.Context, userID, spaceSlug, domainID string) error {
	space, err := s.GetSpace(ctx, userID, spaceSlug)
	if err != nil {
		return err
	}
	result, err := s.db.ExecContext(ctx, `DELETE FROM domains WHERE id = $1 AND space_id = $2;`, domainID, space.ID)
	if err != nil {
		return fmt.Errorf("delete domain: %w", err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) VerifyDomain(ctx context.Context, userID, spaceSlug, domainID string) (Domain, error) {
	space, err := s.GetSpace(ctx, userID, spaceSlug)
	if err != nil {
		return Domain{}, err
	}
	domain, err := s.getDomain(ctx, space.ID, domainID)
	if err != nil {
		return Domain{}, err
	}
	now := time.Now().UTC()
	txtRecords, lookupErr := net.LookupTXT(domain.VerificationHost)
	verifiedAt := domain.VerifiedAt
	healthStatus := "misconfigured"
	healthMessage := "Verification TXT record not found yet."
	if lookupErr == nil {
		for _, record := range txtRecords {
			if strings.TrimSpace(record) == strings.TrimSpace(domain.VerificationValue) {
				verifiedAt = &now
				healthStatus = "healthy"
				healthMessage = "Verification record found."
				break
			}
		}
	} else {
		healthMessage = lookupErr.Error()
	}
	row := s.db.QueryRowContext(ctx, `
UPDATE domains
SET verified_at = $3,
    health_status = $4,
    health_message = $5,
    last_checked_at = $6,
    updated_at = $6
WHERE id = $1 AND space_id = $2
RETURNING id, space_id, domain, is_primary, verified_at, verification_host, verification_value, health_status, health_message, last_checked_at, created_at, updated_at;
`, domain.ID, space.ID, verifiedAt, healthStatus, healthMessage, now)
	if err := row.Scan(&domain.ID, &domain.SpaceID, &domain.Domain, &domain.IsPrimary, &domain.VerifiedAt, &domain.VerificationHost, &domain.VerificationValue, &domain.HealthStatus, &domain.HealthMessage, &domain.LastCheckedAt, &domain.CreatedAt, &domain.UpdatedAt); err != nil {
		return Domain{}, fmt.Errorf("update domain verification: %w", err)
	}
	return domain, nil
}

func (s *Service) RefreshDomainHealth(ctx context.Context, userID, spaceSlug, domainID string) (Domain, error) {
	space, err := s.GetSpace(ctx, userID, spaceSlug)
	if err != nil {
		return Domain{}, err
	}
	domain, err := s.getDomain(ctx, space.ID, domainID)
	if err != nil {
		return Domain{}, err
	}
	now := time.Now().UTC()
	status := "pending"
	message := "Verify the domain before checking health."
	if domain.VerifiedAt != nil {
		status = "degraded"
		message = "DNS lookup failed."
		if hosts, err := net.LookupHost(domain.Domain); err == nil && len(hosts) > 0 {
			status = "healthy"
			message = "Domain resolves in DNS."
		} else if err != nil {
			message = err.Error()
		}
	}
	row := s.db.QueryRowContext(ctx, `
UPDATE domains
SET health_status = $3,
    health_message = $4,
    last_checked_at = $5,
    updated_at = $5
WHERE id = $1 AND space_id = $2
RETURNING id, space_id, domain, is_primary, verified_at, verification_host, verification_value, health_status, health_message, last_checked_at, created_at, updated_at;
`, domain.ID, space.ID, status, message, now)
	if err := row.Scan(&domain.ID, &domain.SpaceID, &domain.Domain, &domain.IsPrimary, &domain.VerifiedAt, &domain.VerificationHost, &domain.VerificationValue, &domain.HealthStatus, &domain.HealthMessage, &domain.LastCheckedAt, &domain.CreatedAt, &domain.UpdatedAt); err != nil {
		return Domain{}, fmt.Errorf("update domain health: %w", err)
	}
	return domain, nil
}

func (s *Service) GetPublicSpaceByDomain(ctx context.Context, host string) (Space, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT sp.id, sp.organization_id, sp.name, sp.slug, sp.description, '' AS role, sp.site_settings, sp.created_at, sp.updated_at
FROM domains d
JOIN spaces sp ON sp.id = d.space_id
WHERE d.domain = $1 AND d.verified_at IS NOT NULL;
`, host)
	space, err := scanSpace(row)
	if err != nil {
		return Space{}, normalizeSpaceLoadError(err, "get public space by domain")
	}
	return space, nil
}

func (s *Service) ExportSpace(ctx context.Context, userID, spaceSlug string, includeExtensionSecrets bool) (SpaceExport, error) {
	space, err := s.GetSpace(ctx, userID, spaceSlug)
	if err != nil {
		return SpaceExport{}, err
	}
	extensions := []SpaceExtensionInstall{}
	if s.extensions != nil {
		extensions, err = s.extensions.ListInstalledExtensions(ctx, spaceSlug, includeExtensionSecrets)
		if err != nil {
			return SpaceExport{}, fmt.Errorf("export extensions: %w", err)
		}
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
		Meta: SpaceTransferMeta{
			SchemaVersion: 1,
			ExportedAt:    time.Now().UTC(),
			SourceSpace:   space.Slug,
		},
		Space: CreateSpaceInput{
			Name:        space.Name + " Imported",
			Slug:        space.Slug + "-imported",
			Description: space.Description,
		},
		SiteSettings: space.Site,
		Extensions:   extensions,
		Collections:  collections,
		Entries:      entries,
	}, rows.Err()
}

func (s *Service) ValidateImport(input ImportSpaceInput) ImportValidationResult {
	result := ImportValidationResult{Valid: true}
	result.Collections = len(input.Collections)
	result.Entries = len(input.Entries)
	if input.Meta.SchemaVersion == 0 {
		result.Warnings = append(result.Warnings, "Import file does not declare a schema version.")
	} else if input.Meta.SchemaVersion > 1 {
		result.Warnings = append(result.Warnings, fmt.Sprintf("Import file was exported with a newer schema version (%d).", input.Meta.SchemaVersion))
	}
	space, err := ValidateSpaceInput(input.Space)
	if err != nil {
		result.Valid = false
		result.Errors = append(result.Errors, err.Error())
	} else {
		result.Suggested.Name = space.Name
		result.Suggested.Slug = space.Slug
	}
	if _, err := ValidateSiteSettings(input.SiteSettings, DefaultSiteSettings(firstNonEmpty(result.Suggested.Name, input.Space.Name))); err != nil {
		result.Valid = false
		result.Errors = append(result.Errors, err.Error())
	}
	seenExtensions := map[string]struct{}{}
	for _, extension := range input.Extensions {
		key := strings.TrimSpace(extension.Key)
		if key == "" {
			result.Valid = false
			result.Errors = append(result.Errors, "Extension entries must include a key.")
			continue
		}
		if _, exists := seenExtensions[key]; exists {
			result.Valid = false
			result.Errors = append(result.Errors, fmt.Sprintf("Duplicate extension %q in import file.", key))
			continue
		}
		seenExtensions[key] = struct{}{}
	}
	seenCollections := map[string]struct{}{}
	for _, collection := range input.Collections {
		validated, err := ValidateCollectionInput(CreateCollectionInput{
			Name:     collection.Name,
			Label:    collection.Label,
			Schema:   collection.Schema,
			Settings: collection.Settings,
		})
		if err != nil {
			result.Valid = false
			result.Errors = append(result.Errors, fmt.Sprintf("Collection %q: %s", collection.Name, err.Error()))
			continue
		}
		if _, exists := seenCollections[validated.Name]; exists {
			result.Valid = false
			result.Errors = append(result.Errors, fmt.Sprintf("Duplicate collection %q in import file.", validated.Name))
			continue
		}
		seenCollections[validated.Name] = struct{}{}
	}
	localeSet := map[string]struct{}{}
	for _, entry := range input.Entries {
		if _, ok := seenCollections[entry.Collection]; !ok {
			result.Warnings = append(result.Warnings, fmt.Sprintf("Entry for collection %q will be skipped because that collection is not present.", entry.Collection))
		}
		locale := strings.TrimSpace(entry.Locale)
		if locale != "" {
			localeSet[locale] = struct{}{}
		}
	}
	result.Locales = make([]string, 0, len(localeSet))
	for locale := range localeSet {
		result.Locales = append(result.Locales, locale)
	}
	sort.Strings(result.Locales)
	if len(input.Collections) == 0 {
		result.Warnings = append(result.Warnings, "Import file does not define any collections.")
	}
	if len(input.Entries) == 0 {
		result.Warnings = append(result.Warnings, "Import file does not contain any entries.")
	}
	return result
}

func (s *Service) ImportSpace(ctx context.Context, userID string, input ImportSpaceInput) (Space, error) {
	validation := s.ValidateImport(input)
	if !validation.Valid {
		return Space{}, fmt.Errorf("invalid import: %s", strings.Join(validation.Errors, "; "))
	}
	space, err := s.CreateSpace(ctx, userID, input.Space)
	if err != nil {
		return Space{}, err
	}
	if _, err := s.UpdateSite(ctx, userID, space.Slug, UpdateSiteInput{Site: input.SiteSettings}); err != nil {
		return Space{}, err
	}
	if len(input.Extensions) > 0 && s.extensions != nil {
		if err := s.extensions.ApplyInstalledExtensions(ctx, space.Slug, input.Extensions); err != nil {
			return Space{}, fmt.Errorf("apply imported extensions: %w", err)
		}
	}
	if len(input.Collections) == 0 {
		return s.GetSpace(ctx, userID, space.Slug)
	}
	for _, collection := range input.Collections {
		_, err := s.CreateCollection(ctx, userID, space.Slug, CreateCollectionInput{
			Name:     collection.Name,
			Label:    collection.Label,
			Schema:   collection.Schema,
			Settings: collection.Settings,
		})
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
VALUES ($1, $2, $3, $4, $5, $6, $7, NULLIF($8, ''), $9, $9, NULL, CASE WHEN $6 = 'published' THEN $10::timestamptz ELSE NULL END, 1, $10, $10);
`, entryID, space.ID, collection.ID, firstNonEmpty(entry.TranslationKey, entryID), dataJSON, entry.Status, firstNonEmpty(entry.Locale, space.Site.Localization.DefaultLocale), entry.Slug, userID, now)
		if err != nil {
			return Space{}, fmt.Errorf("insert import entry: %w", err)
		}
		_, err = tx.ExecContext(ctx, `
INSERT INTO entry_versions (id, entry_id, space_id, collection_id, version, translation_key, data, status, locale, slug, scheduled_at, published_at, created_by, created_at)
VALUES ($1, $2, $3, $4, 1, $5, $6, $7, $8, NULLIF($9, ''), NULL, CASE WHEN $7 = 'published' THEN $10::timestamptz ELSE NULL END, $11, $10);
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

func (s *Service) DuplicateSpace(ctx context.Context, userID, spaceSlug string, input DuplicateSpaceInput, includeExtensionSecrets bool) (Space, error) {
	exported, err := s.ExportSpace(ctx, userID, spaceSlug, includeExtensionSecrets)
	if err != nil {
		return Space{}, err
	}

	if strings.TrimSpace(input.Name) != "" {
		exported.Space.Name = strings.TrimSpace(input.Name)
	}
	if strings.TrimSpace(input.Slug) != "" {
		exported.Space.Slug = strings.TrimSpace(input.Slug)
	}
	if strings.TrimSpace(exported.Space.Name) == "" {
		exported.Space.Name = exported.Space.Slug
	}

	return s.ImportSpace(ctx, userID, ImportSpaceInput(exported))
}

func (s *Service) getDomain(ctx context.Context, spaceID, domainID string) (Domain, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT id, space_id, domain, is_primary, verified_at, COALESCE(verification_host, ''), COALESCE(verification_value, ''), COALESCE(health_status, 'pending'), COALESCE(health_message, ''), last_checked_at, created_at, updated_at
FROM domains
WHERE id = $1 AND space_id = $2;
`, domainID, spaceID)
	var domain Domain
	if err := row.Scan(&domain.ID, &domain.SpaceID, &domain.Domain, &domain.IsPrimary, &domain.VerifiedAt, &domain.VerificationHost, &domain.VerificationValue, &domain.HealthStatus, &domain.HealthMessage, &domain.LastCheckedAt, &domain.CreatedAt, &domain.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return Domain{}, ErrNotFound
		}
		return Domain{}, fmt.Errorf("get domain: %w", err)
	}
	return domain, nil
}

func randomDomainVerificationValue() (string, error) {
	id, err := randomID("verify")
	if err != nil {
		return "", err
	}
	return "dhi-domain-verification=" + id, nil
}
