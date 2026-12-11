package content

import (
	"context"
	"database/sql"
	"fmt"
	"html"
	"strings"

	"dhi/internal/permissions"
	"dhi/internal/schema"
)

type SearchResult struct {
	ID              string `json:"id"`
	Collection      string `json:"collection"`
	CollectionLabel string `json:"collection_label"`
	Status          string `json:"status"`
	Locale          string `json:"locale"`
	Slug            string `json:"slug,omitempty"`
	Title           string `json:"title"`
	Excerpt         string `json:"excerpt"`
	UpdatedAt       string `json:"updated_at"`
}

type PublicSearchResult struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	Excerpt string `json:"excerpt"`
	URL     string `json:"url"`
}

func (s *Service) SearchEntries(ctx context.Context, userID, spaceSlug, rawQuery string, limit int, role string, allowedCollections []string) ([]SearchResult, error) {
	query := strings.TrimSpace(rawQuery)
	if query == "" {
		return []SearchResult{}, nil
	}
	if limit <= 0 {
		limit = 25
	}
	if limit > 100 {
		limit = 100
	}

	space, err := s.loadSpaceContext(ctx, userID, spaceSlug)
	if err != nil {
		return nil, err
	}
	roleDef := s.resolveRoleDefinition(ctx, space.ID, role)

	collections, err := s.loadAccessibleCollections(ctx, space.ID, roleDef)
	if err != nil {
		return nil, err
	}
	collections = filterCollectionsByAllowedNames(collections, allowedCollections)
	if len(collections) == 0 {
		return []SearchResult{}, nil
	}

	tsQueryArg := query
	args := []any{space.ID}
	collectionLookup := make(map[string]schema.Collection, len(collections))
	for _, collection := range collections {
		args = append(args, collection.ID)
		collectionLookup[collection.ID] = collection
	}
	args = append(args, tsQueryArg, limit)
	searchParamIndex := len(args) - 1
	collectionConditions := make([]string, 0, len(collections))
	for index, collection := range collections {
		collectionArgIndex := index + 2
		collectionConditions = append(collectionConditions, fmt.Sprintf(
			"(e.collection_id = $%d AND %s @@ websearch_to_tsquery('simple', $%d))",
			collectionArgIndex,
			searchVectorForCollectionSQL("e", collection, roleDef),
			searchParamIndex,
		))
	}

	rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`
SELECT e.id, e.space_id, e.collection_id, e.translation_key, e.data, e.status, e.locale, COALESCE(e.slug, ''), e.created_by, e.updated_by, e.published_at, e.created_at, e.updated_at, e.current_version, e.scheduled_at
FROM entries e
WHERE e.space_id = $1
  AND (%s)
ORDER BY e.updated_at DESC
LIMIT $%d;
`, strings.Join(collectionConditions, " OR "), len(args)), args...)
	if err != nil {
		return nil, fmt.Errorf("search entries: %w", err)
	}
	defer rows.Close()

	terms := searchTerms(query)
	results := make([]SearchResult, 0, limit)
	for rows.Next() {
		entry, err := scanEntry(rows, "")
		if err != nil {
			return nil, err
		}
		collection := collectionLookup[entry.CollectionID]
		filtered := s.filterEntryForRole(CollectionContext{Space: space, Collection: collection}, entry, roleDef)
		results = append(results, SearchResult{
			ID:              filtered.ID,
			Collection:      collection.Name,
			CollectionLabel: firstNonEmptyString(collection.Label, collection.Name),
			Status:          filtered.Status,
			Locale:          filtered.Locale,
			Slug:            filtered.Slug,
			Title:           searchTitle(filtered),
			Excerpt:         searchExcerpt(filtered, terms),
			UpdatedAt:       filtered.UpdatedAt.Format(timeLayoutRFC3339),
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate search results: %w", err)
	}
	return results, nil
}

func (s *Service) SearchPublishedEntries(ctx context.Context, spaceSlug, locale, rawQuery string, limit int) ([]PublicSearchResult, error) {
	query := strings.TrimSpace(rawQuery)
	if query == "" {
		return []PublicSearchResult{}, nil
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}

	space, err := s.loadPublicSpaceContext(ctx, spaceSlug)
	if err != nil {
		return nil, err
	}
	config := localizationConfig(space)
	resolvedLocale := normalizeLocale(locale)
	if resolvedLocale == "" {
		resolvedLocale = config.DefaultLocale
	}

	collections := []struct {
		Name string
		Kind string
		URL  func(string) string
	}{
		{Name: space.Site.Collections.Pages, Kind: "Page", URL: func(slug string) string { return "/" + slug }},
		{Name: space.Site.Collections.Posts, Kind: "Post", URL: func(slug string) string { return "/blog/" + slug }},
		{Name: space.Site.Collections.Links, Kind: "Link", URL: func(slug string) string {
			if strings.TrimSpace(slug) == "" {
				return "/links"
			}
			return "/links#" + slug
		}},
	}

	args := []any{space.ID, resolvedLocale}
	names := make([]string, 0, len(collections))
	kindByName := make(map[string]string, len(collections))
	urlByName := make(map[string]func(string) string, len(collections))
	for _, collection := range collections {
		if strings.TrimSpace(collection.Name) == "" {
			continue
		}
		args = append(args, collection.Name)
		names = append(names, fmt.Sprintf("$%d", len(args)))
		kindByName[collection.Name] = collection.Kind
		urlByName[collection.Name] = collection.URL
	}
	if len(names) == 0 {
		return []PublicSearchResult{}, nil
	}
	args = append(args, query, limit)

	rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`
SELECT c.name, e.id, e.space_id, e.collection_id, e.translation_key, e.data, e.status, e.locale, COALESCE(e.slug, ''), e.created_by, e.updated_by, e.published_at, e.created_at, e.updated_at, e.current_version, e.scheduled_at
FROM published_entries e
JOIN collections c ON c.id = e.collection_id
WHERE e.space_id = $1
  AND e.status = 'published'
  AND e.locale = $2
  AND c.name IN (%s)
  AND %s @@ websearch_to_tsquery('simple', $%d)
ORDER BY ts_rank(%s, websearch_to_tsquery('simple', $%d)) DESC, e.published_at DESC NULLS LAST, e.updated_at DESC
LIMIT $%d;
`, strings.Join(names, ", "), searchVectorSQL("e"), len(args)-1, searchVectorSQL("e"), len(args)-1, len(args)), args...)
	if err != nil {
		return nil, fmt.Errorf("search published entries: %w", err)
	}
	defer rows.Close()

	terms := searchTerms(query)
	results := make([]PublicSearchResult, 0, limit)
	for rows.Next() {
		var collectionName string
		var (
			entry           Entry
			dataJSON        []byte
			publishedAtNull sql.NullTime
			scheduledAtNull sql.NullTime
		)
		if err := rows.Scan(
			&collectionName,
			&entry.ID,
			&entry.SpaceID,
			&entry.CollectionID,
			&entry.TranslationKey,
			&dataJSON,
			&entry.Status,
			&entry.Locale,
			&entry.Slug,
			&entry.CreatedBy,
			&entry.UpdatedBy,
			&publishedAtNull,
			&entry.CreatedAt,
			&entry.UpdatedAt,
			&entry.CurrentVersion,
			&scheduledAtNull,
		); err != nil {
			return nil, fmt.Errorf("scan public search result: %w", err)
		}
		entry.Collection = collectionName
		if len(dataJSON) > 0 {
			if err := (&sqlJSON{dest: &entry.Data}).Scan(dataJSON); err != nil {
				return nil, fmt.Errorf("decode public search entry: %w", err)
			}
		}
		if publishedAtNull.Valid {
			t := publishedAtNull.Time
			entry.PublishedAt = &t
		}
		if scheduledAtNull.Valid {
			t := scheduledAtNull.Time
			entry.ScheduledAt = &t
		}
		kind := kindByName[collectionName]
		urlBuilder := urlByName[collectionName]
		path := urlBuilder(entry.Slug)
		results = append(results, PublicSearchResult{
			ID:      entry.ID,
			Kind:    kind,
			Title:   searchTitle(entry),
			Excerpt: searchExcerpt(entry, terms),
			URL:     path,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate public search results: %w", err)
	}
	return results, nil
}

func (s *Service) loadSpaceContext(ctx context.Context, userID, spaceSlug string) (schema.Space, error) {
	var space schema.Space
	err := s.db.QueryRowContext(ctx, `
SELECT sp.id, sp.organization_id, sp.name, sp.slug, sp.description, sm.role, sp.site_settings, sp.created_at, sp.updated_at
FROM spaces sp
JOIN space_members sm ON sm.space_id = sp.id
WHERE sp.slug = $1 AND sm.user_id = $2;
`, spaceSlug, userID).Scan(
		&space.ID,
		&space.OrganizationID,
		&space.Name,
		&space.Slug,
		&space.Description,
		&space.Role,
		&sqlJSON{dest: &space.Site},
		&space.CreatedAt,
		&space.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return schema.Space{}, ErrNotFound
		}
		return schema.Space{}, fmt.Errorf("load space context: %w", err)
	}
	return space, nil
}

func (s *Service) loadPublicSpaceContext(ctx context.Context, spaceSlug string) (schema.Space, error) {
	var space schema.Space
	err := s.db.QueryRowContext(ctx, `
SELECT id, organization_id, name, slug, description, '' AS role, site_settings, created_at, updated_at
FROM spaces
WHERE slug = $1;
`, spaceSlug).Scan(
		&space.ID,
		&space.OrganizationID,
		&space.Name,
		&space.Slug,
		&space.Description,
		&space.Role,
		&sqlJSON{dest: &space.Site},
		&space.CreatedAt,
		&space.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return schema.Space{}, ErrNotFound
		}
		return schema.Space{}, fmt.Errorf("load public space context: %w", err)
	}
	return space, nil
}

func (s *Service) loadAccessibleCollections(ctx context.Context, spaceID string, role permissions.RoleDefinition) ([]schema.Collection, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, space_id, name, label, schema, settings, created_at, updated_at
FROM collections
WHERE space_id = $1
ORDER BY name ASC;
`, spaceID)
	if err != nil {
		return nil, fmt.Errorf("list collections for search: %w", err)
	}
	defer rows.Close()

	collections := make([]schema.Collection, 0)
	for rows.Next() {
		var collection schema.Collection
		if err := rows.Scan(
			&collection.ID,
			&collection.SpaceID,
			&collection.Name,
			&collection.Label,
			&sqlJSON{dest: &collection.Schema},
			&sqlJSON{dest: &collection.Settings},
			&collection.CreatedAt,
			&collection.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan collection for search: %w", err)
		}
		if !s.collectionActionAllowed(role, collection.Name, "read") {
			continue
		}
		collections = append(collections, collection)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate collections for search: %w", err)
	}
	return collections, nil
}

func searchVectorSQL(alias string) string {
	prefix := ""
	if alias != "" {
		prefix = alias + "."
	}
	return fmt.Sprintf(
		"setweight(to_tsvector('simple', COALESCE(%sslug, '')), 'A') || setweight(jsonb_to_tsvector('simple', COALESCE(%sdata, '{}'::jsonb), '[\"string\"]'::jsonb), 'B')",
		prefix,
		prefix,
	)
}

func searchVectorForCollectionSQL(alias string, collection schema.Collection, role permissions.RoleDefinition) string {
	readableFields := make([]string, 0, len(collection.Schema.Fields))
	for _, field := range collection.Schema.Fields {
		if !fieldAllowsRead(field, collection.Name, role) {
			continue
		}
		readableFields = append(readableFields, field.Name)
	}
	return searchVectorForFieldNamesSQL(alias, readableFields)
}

func filterCollectionsByAllowedNames(collections []schema.Collection, allowedCollections []string) []schema.Collection {
	if len(allowedCollections) == 0 {
		return collections
	}
	allowed := make(map[string]struct{}, len(allowedCollections))
	for _, name := range allowedCollections {
		name = strings.TrimSpace(strings.ToLower(name))
		if name == "" {
			continue
		}
		allowed[name] = struct{}{}
	}
	filtered := make([]schema.Collection, 0, len(collections))
	for _, collection := range collections {
		if _, ok := allowed[strings.TrimSpace(strings.ToLower(collection.Name))]; !ok {
			continue
		}
		filtered = append(filtered, collection)
	}
	return filtered
}

func searchVectorForFieldNamesSQL(alias string, fieldNames []string) string {
	prefix := ""
	if alias != "" {
		prefix = alias + "."
	}
	parts := []string{fmt.Sprintf("COALESCE(%sslug, '')", prefix)}
	for _, fieldName := range fieldNames {
		safe := strings.ReplaceAll(fieldName, "'", "''")
		parts = append(parts, fmt.Sprintf("COALESCE(%sdata->>'%s', '')", prefix, safe))
	}
	return fmt.Sprintf(
		"setweight(to_tsvector('simple', CONCAT_WS(' ', %s)), 'A')",
		strings.Join(parts, ", "),
	)
}

func searchTitle(entry Entry) string {
	for _, key := range []string{"title", "name", "headline", "label"} {
		if value := strings.TrimSpace(stringValue(entry.Data[key])); value != "" {
			return value
		}
	}
	if strings.TrimSpace(entry.Slug) != "" {
		return entry.Slug
	}
	return "Untitled entry"
}

func searchExcerpt(entry Entry, terms []string) string {
	candidates := collectSearchStrings(entry.Data)
	for _, candidate := range candidates {
		if snippet := highlightedSnippet(candidate, terms); snippet != "" {
			return snippet
		}
	}
	if len(candidates) == 0 {
		return ""
	}
	return truncateAndEscape(candidates[0], 180)
}

func collectSearchStrings(value any) []string {
	switch typed := value.(type) {
	case map[string]any:
		values := make([]string, 0, len(typed))
		for _, key := range []string{"title", "headline", "summary", "excerpt", "description", "body", "text", "content", "name"} {
			if text := strings.TrimSpace(stringValue(typed[key])); text != "" {
				values = append(values, text)
			}
		}
		for _, nested := range typed {
			values = append(values, collectSearchStrings(nested)...)
		}
		return dedupeStrings(values)
	case []any:
		values := make([]string, 0, len(typed))
		for _, item := range typed {
			values = append(values, collectSearchStrings(item)...)
		}
		return dedupeStrings(values)
	case string:
		text := strings.TrimSpace(typed)
		if text == "" {
			return nil
		}
		return []string{text}
	default:
		return nil
	}
}

func searchTerms(query string) []string {
	raw := strings.Fields(strings.ToLower(query))
	terms := make([]string, 0, len(raw))
	seen := map[string]struct{}{}
	for _, term := range raw {
		term = strings.Trim(term, "\"'(),.:;!?")
		if len(term) < 2 {
			continue
		}
		if _, exists := seen[term]; exists {
			continue
		}
		seen[term] = struct{}{}
		terms = append(terms, term)
	}
	return terms
}

func highlightedSnippet(text string, terms []string) string {
	source := strings.TrimSpace(text)
	if source == "" {
		return ""
	}
	lower := strings.ToLower(source)
	index := -1
	matched := ""
	for _, term := range terms {
		pos := strings.Index(lower, term)
		if pos >= 0 && (index == -1 || pos < index) {
			index = pos
			matched = term
		}
	}
	if index == -1 {
		return ""
	}
	start := max(0, index-48)
	end := min(len(source), index+len(matched)+96)
	snippet := source[start:end]
	if start > 0 {
		snippet = "..." + strings.TrimLeft(snippet, " ")
	}
	if end < len(source) {
		snippet = strings.TrimRight(snippet, " ") + "..."
	}
	escaped := html.EscapeString(snippet)
	for _, term := range terms {
		if term == "" {
			continue
		}
		escaped = highlightTerm(escaped, html.EscapeString(term))
	}
	return escaped
}

func highlightTerm(text, term string) string {
	lowerText := strings.ToLower(text)
	lowerTerm := strings.ToLower(term)
	if lowerTerm == "" {
		return text
	}
	var builder strings.Builder
	for {
		index := strings.Index(lowerText, lowerTerm)
		if index < 0 {
			builder.WriteString(text)
			break
		}
		builder.WriteString(text[:index])
		builder.WriteString("<mark>")
		builder.WriteString(text[index : index+len(term)])
		builder.WriteString("</mark>")
		text = text[index+len(term):]
		lowerText = lowerText[index+len(term):]
	}
	return builder.String()
}

func truncateAndEscape(text string, limit int) string {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return ""
	}
	if len(trimmed) <= limit {
		return html.EscapeString(trimmed)
	}
	return html.EscapeString(strings.TrimSpace(trimmed[:limit]) + "...")
}

func dedupeStrings(values []string) []string {
	seen := map[string]struct{}{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func stringValue(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	default:
		return ""
	}
}

func firstNonEmptyString(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

const timeLayoutRFC3339 = "2006-01-02T15:04:05Z07:00"
