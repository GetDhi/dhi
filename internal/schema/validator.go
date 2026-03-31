package schema

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	spaceSlugPattern      = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	identifierPattern     = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	supportedFieldTypes   = map[string]struct{}{"text": {}, "number": {}, "date": {}, "boolean": {}, "json": {}, "relation": {}, "asset": {}, "blocks": {}}
	supportedBlockTypes   = map[string]struct{}{"paragraph": {}, "heading": {}, "image": {}, "quote": {}, "code": {}}
	errUnsupportedField   = errors.New("unsupported field type")
	errInvalidIdentifier  = errors.New("invalid identifier")
	errDuplicateFieldName = errors.New("duplicate field name")
)

func ValidateSpaceInput(input CreateSpaceInput) (CreateSpaceInput, error) {
	name := strings.TrimSpace(input.Name)
	slug := normalizeSpaceSlug(input.Slug)
	if slug == "" {
		slug = normalizeSpaceSlug(name)
	}

	if name == "" {
		return CreateSpaceInput{}, errors.New("space name is required")
	}
	if !spaceSlugPattern.MatchString(slug) {
		return CreateSpaceInput{}, errors.New("space slug must contain lowercase letters, numbers, and hyphens only")
	}

	return CreateSpaceInput{
		Name:        name,
		Slug:        slug,
		Description: strings.TrimSpace(input.Description),
		Template:    strings.TrimSpace(input.Template),
	}, nil
}

func DefaultSiteSettings(spaceName string) SiteSettings {
	siteName := strings.TrimSpace(spaceName)
	if siteName == "" {
		siteName = "Untitled Space"
	}

	return SiteSettings{
		SiteName:     siteName,
		Tagline:      "",
		PostsPerPage: 10,
		Collections: SiteCollections{
			Posts: "posts",
			Pages: "pages",
			Links: "links",
		},
		Navigation: []NavigationItem{},
		SEO: SiteSEO{
			Description: "",
			TitleSuffix: siteName,
		},
		Theme: SiteTheme{
			Key:      "default",
			Settings: map[string]any{},
		},
		Localization: LocalizationConfig{
			Enabled:       false,
			DefaultLocale: "en",
			Locales: []LocaleInfo{
				{Code: "en", Label: "English", Direction: "ltr"},
			},
		},
	}
}

func ValidateCollectionInput(input CreateCollectionInput) (CreateCollectionInput, error) {
	name := normalizeIdentifier(input.Name)
	label := strings.TrimSpace(input.Label)
	if name == "" {
		return CreateCollectionInput{}, errors.New("collection name is required")
	}
	if !identifierPattern.MatchString(name) {
		return CreateCollectionInput{}, fmt.Errorf("%w: collection name must start with a letter and contain only lowercase letters, numbers, and underscores", errInvalidIdentifier)
	}
	if label == "" {
		return CreateCollectionInput{}, errors.New("collection label is required")
	}

	schema, err := ValidateCollectionSchema(input.Schema)
	if err != nil {
		return CreateCollectionInput{}, err
	}

	return CreateCollectionInput{
		Name:   name,
		Label:  label,
		Schema: schema,
	}, nil
}

func ValidateSiteSettings(input SiteSettings, fallback SiteSettings) (SiteSettings, error) {
	next := fallback

	if siteName := strings.TrimSpace(input.SiteName); siteName != "" {
		next.SiteName = siteName
	}
	next.Tagline = strings.TrimSpace(input.Tagline)

	if input.PostsPerPage > 0 {
		next.PostsPerPage = input.PostsPerPage
	}
	if next.PostsPerPage <= 0 {
		next.PostsPerPage = 10
	}

	collections, err := validateSiteCollections(input.Collections, fallback.Collections)
	if err != nil {
		return SiteSettings{}, err
	}
	next.Collections = collections

	navigation, err := validateNavigation(input.Navigation)
	if err != nil {
		return SiteSettings{}, err
	}
	next.Navigation = navigation

	next.SEO = SiteSEO{
		TitleSuffix: strings.TrimSpace(input.SEO.TitleSuffix),
		Description: strings.TrimSpace(input.SEO.Description),
	}
	if next.SEO.TitleSuffix == "" {
		next.SEO.TitleSuffix = next.SiteName
	}

	theme, err := validateTheme(input.Theme, fallback.Theme)
	if err != nil {
		return SiteSettings{}, err
	}
	next.Theme = theme

	localization, err := validateLocalization(input.Localization, fallback.Localization)
	if err != nil {
		return SiteSettings{}, err
	}
	next.Localization = localization

	return next, nil
}

func ValidateCollectionSchema(input CollectionSchema) (CollectionSchema, error) {
	if len(input.Fields) == 0 {
		return CollectionSchema{}, errors.New("at least one field is required")
	}

	seen := make(map[string]struct{}, len(input.Fields))
	fields := make([]FieldDefinition, 0, len(input.Fields))
	for _, field := range input.Fields {
		next, err := ValidateFieldDefinition(field)
		if err != nil {
			return CollectionSchema{}, err
		}
		if _, exists := seen[next.Name]; exists {
			return CollectionSchema{}, fmt.Errorf("%w: %s", errDuplicateFieldName, next.Name)
		}
		seen[next.Name] = struct{}{}
		fields = append(fields, next)
	}

	localized := input.Localized
	if !localized {
		for _, field := range fields {
			if field.Localized {
				return CollectionSchema{}, errors.New("localized fields require collection localization to be enabled")
			}
		}
	}

	return CollectionSchema{Localized: localized, Fields: fields}, nil
}

func ValidateFieldDefinition(input FieldDefinition) (FieldDefinition, error) {
	name := normalizeIdentifier(input.Name)
	label := strings.TrimSpace(input.Label)
	fieldType := strings.TrimSpace(strings.ToLower(input.Type))

	if name == "" {
		return FieldDefinition{}, errors.New("field name is required")
	}
	if !identifierPattern.MatchString(name) {
		return FieldDefinition{}, fmt.Errorf("%w: field names must start with a letter and contain only lowercase letters, numbers, and underscores", errInvalidIdentifier)
	}
	if label == "" {
		label = humanizeIdentifier(name)
	}
	if _, ok := supportedFieldTypes[fieldType]; !ok {
		return FieldDefinition{}, fmt.Errorf("%w: %s", errUnsupportedField, fieldType)
	}
	target := normalizeIdentifier(input.Target)
	if fieldType == "relation" {
		if target == "" {
			return FieldDefinition{}, errors.New("relation fields require a target collection")
		}
		if !identifierPattern.MatchString(target) {
			return FieldDefinition{}, fmt.Errorf("%w: relation targets must contain only lowercase letters, numbers, and underscores", errInvalidIdentifier)
		}
	}

	allowedBlocks := make([]string, 0, len(input.AllowedBlocks))
	if fieldType == "blocks" {
		seen := map[string]struct{}{}
		for _, raw := range input.AllowedBlocks {
			blockType := strings.TrimSpace(strings.ToLower(raw))
			if blockType == "" {
				continue
			}
			if _, ok := supportedBlockTypes[blockType]; !ok {
				return FieldDefinition{}, fmt.Errorf("%w: unsupported block type %s", errUnsupportedField, blockType)
			}
			if _, exists := seen[blockType]; exists {
				continue
			}
			seen[blockType] = struct{}{}
			allowedBlocks = append(allowedBlocks, blockType)
		}
	}

	readRoles := normalizeRoleRefs(input.ReadRoles)
	writeRoles := normalizeRoleRefs(input.WriteRoles)

	return FieldDefinition{
		Name:          name,
		Label:         label,
		Type:          fieldType,
		Required:      input.Required,
		Localized:     input.Localized,
		Target:        target,
		AllowedBlocks: allowedBlocks,
		ReadRoles:     readRoles,
		WriteRoles:    writeRoles,
	}, nil
}

func normalizeSpaceSlug(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, "_", "-")
	value = strings.Join(strings.Fields(value), "-")
	for strings.Contains(value, "--") {
		value = strings.ReplaceAll(value, "--", "-")
	}
	return strings.Trim(value, "-")
}

func normalizeIdentifier(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, "-", "_")
	value = strings.Join(strings.Fields(value), "_")
	for strings.Contains(value, "__") {
		value = strings.ReplaceAll(value, "__", "_")
	}
	return strings.Trim(value, "_")
}

func humanizeIdentifier(value string) string {
	parts := strings.Split(value, "_")
	for i, part := range parts {
		if part == "" {
			continue
		}
		parts[i] = strings.ToUpper(part[:1]) + part[1:]
	}
	return strings.Join(parts, " ")
}

func normalizeRoleRefs(input []string) []string {
	seen := map[string]struct{}{}
	roles := make([]string, 0, len(input))
	for _, raw := range input {
		role := normalizeIdentifier(raw)
		if role == "" {
			continue
		}
		if _, ok := seen[role]; ok {
			continue
		}
		seen[role] = struct{}{}
		roles = append(roles, role)
	}
	return roles
}

func validateSiteCollections(input SiteCollections, fallback SiteCollections) (SiteCollections, error) {
	next := fallback

	if value := normalizeIdentifier(input.Posts); value != "" {
		next.Posts = value
	}
	if value := normalizeIdentifier(input.Pages); value != "" {
		next.Pages = value
	}
	if value := normalizeIdentifier(input.Links); value != "" {
		next.Links = value
	}

	for _, pair := range []struct {
		label string
		value string
	}{
		{label: "posts collection", value: next.Posts},
		{label: "pages collection", value: next.Pages},
		{label: "links collection", value: next.Links},
	} {
		if pair.value == "" {
			continue
		}
		if !identifierPattern.MatchString(pair.value) {
			return SiteCollections{}, fmt.Errorf("%w: %s must start with a letter and contain only lowercase letters, numbers, and underscores", errInvalidIdentifier, pair.label)
		}
	}

	return next, nil
}

func validateNavigation(input []NavigationItem) ([]NavigationItem, error) {
	items := make([]NavigationItem, 0, len(input))
	for _, raw := range input {
		label := strings.TrimSpace(raw.Label)
		url := strings.TrimSpace(raw.URL)
		if label == "" && url == "" {
			continue
		}
		if label == "" {
			return nil, errors.New("navigation labels are required when a URL is provided")
		}
		if url == "" {
			return nil, errors.New("navigation URLs are required when a label is provided")
		}
		items = append(items, NavigationItem{
			Label: label,
			URL:   url,
		})
	}
	return items, nil
}

func validateTheme(input SiteTheme, fallback SiteTheme) (SiteTheme, error) {
	key := strings.TrimSpace(strings.ToLower(input.Key))
	if key == "" {
		key = fallback.Key
	}
	if key == "" {
		key = "default"
	}

	settings := map[string]any{}
	for name, value := range fallback.Settings {
		settings[name] = value
	}
	for name, value := range input.Settings {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		settings[name] = value
	}

	return SiteTheme{
		Key:      key,
		Settings: normalizeThemeSettings(settings),
	}, nil
}

func validateLocalization(input LocalizationConfig, fallback LocalizationConfig) (LocalizationConfig, error) {
	next := fallback
	if len(next.Locales) == 0 {
		next = LocalizationConfig{
			Enabled:       false,
			DefaultLocale: "en",
			Locales: []LocaleInfo{
				{Code: "en", Label: "English", Direction: "ltr"},
			},
		}
	}

	next.Enabled = input.Enabled
	if len(input.Locales) > 0 {
		locales, err := normalizeLocales(input.Locales)
		if err != nil {
			return LocalizationConfig{}, err
		}
		next.Locales = locales
	}
	if next.Enabled && len(next.Locales) == 0 {
		return LocalizationConfig{}, errors.New("at least one locale is required when localization is enabled")
	}

	defaultLocale := normalizeLocaleCode(input.DefaultLocale)
	if defaultLocale == "" {
		defaultLocale = normalizeLocaleCode(next.DefaultLocale)
	}
	if defaultLocale == "" && len(next.Locales) > 0 {
		defaultLocale = next.Locales[0].Code
	}
	if next.Enabled && defaultLocale == "" {
		return LocalizationConfig{}, errors.New("default locale is required when localization is enabled")
	}
	if defaultLocale != "" {
		found := false
		for _, locale := range next.Locales {
			if locale.Code == defaultLocale {
				found = true
				break
			}
		}
		if !found {
			return LocalizationConfig{}, errors.New("default locale must be present in locales")
		}
	}
	next.DefaultLocale = defaultLocale

	return next, nil
}

func normalizeLocales(input []LocaleInfo) ([]LocaleInfo, error) {
	seen := map[string]struct{}{}
	locales := make([]LocaleInfo, 0, len(input))
	for _, raw := range input {
		code := normalizeLocaleCode(raw.Code)
		if code == "" {
			continue
		}
		if _, ok := seen[code]; ok {
			return nil, fmt.Errorf("duplicate locale code %s", code)
		}
		seen[code] = struct{}{}
		direction := strings.TrimSpace(strings.ToLower(raw.Direction))
		if direction == "" {
			direction = "ltr"
		}
		if direction != "ltr" && direction != "rtl" {
			return nil, fmt.Errorf("invalid locale direction %s", direction)
		}
		label := strings.TrimSpace(raw.Label)
		if label == "" {
			label = strings.ToUpper(code)
		}
		locales = append(locales, LocaleInfo{
			Code:      code,
			Label:     label,
			Direction: direction,
		})
	}
	return locales, nil
}

func normalizeLocaleCode(value string) string {
	value = strings.TrimSpace(strings.ToLower(value))
	value = strings.ReplaceAll(value, "_", "-")
	return value
}

func normalizeThemeSettings(input map[string]any) map[string]any {
	settings := map[string]any{
		"accent_color": defaultStringSetting(input["accent_color"], "#0f766e"),
		"show_sidebar": defaultBoolSetting(input["show_sidebar"], false),
		"footer_text":  defaultStringSetting(input["footer_text"], ""),
	}
	return settings
}

func defaultStringSetting(value any, fallback string) string {
	if text := strings.TrimSpace(fmt.Sprint(value)); text != "" && text != "<nil>" {
		return text
	}
	return fallback
}

func defaultBoolSetting(value any, fallback bool) bool {
	switch typed := value.(type) {
	case bool:
		return typed
	case string:
		parsed, err := strconv.ParseBool(strings.TrimSpace(typed))
		if err == nil {
			return parsed
		}
	case json.Number:
		parsed, err := typed.Int64()
		if err == nil {
			return parsed != 0
		}
	case float64:
		return typed != 0
	case int:
		return typed != 0
	}
	return fallback
}
