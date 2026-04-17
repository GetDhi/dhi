package schema

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"dhi/internal/blocks"
	"dhi/internal/extensionspec"
)

type AvailableExtensions struct {
	FieldTypes []extensionspec.FieldType
	BlockTypes []extensionspec.BlockType
}

var (
	spaceSlugPattern      = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	identifierPattern     = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	domainPattern         = regexp.MustCompile(`^(?i:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)+)$`)
	supportedFieldTypes   = map[string]struct{}{"text": {}, "textarea": {}, "number": {}, "date": {}, "datetime": {}, "boolean": {}, "email": {}, "url": {}, "slug": {}, "select": {}, "multiselect": {}, "json": {}, "relation": {}, "asset": {}, "blocks": {}, "document": {}}
	supportedCardinality  = map[string]struct{}{"one_to_one": {}, "one_to_many": {}, "many_to_one": {}, "many_to_many": {}}
	reservedStatuses      = map[string]struct{}{"draft": {}, "scheduled": {}, "published": {}, "archived": {}}
	validCollectionViews  = map[string]struct{}{"table": {}, "list": {}, "grid": {}, "kanban": {}, "calendar": {}}
	errUnsupportedField   = errors.New("unsupported field type")
	errInvalidIdentifier  = errors.New("invalid identifier")
	errDuplicateFieldName = errors.New("duplicate field name")
	extensionFieldTypes   = map[string]extensionspec.FieldType{}
)

func RegisterExtensionFieldTypes(definitions []extensionspec.FieldType) {
	next := map[string]extensionspec.FieldType{}
	for _, definition := range definitions {
		key := strings.TrimSpace(strings.ToLower(definition.Key))
		if key == "" {
			continue
		}
		next[key] = definition
	}
	extensionFieldTypes = next
}

func RegisteredExtensionFieldTypes() []extensionspec.FieldType {
	items := make([]extensionspec.FieldType, 0, len(extensionFieldTypes))
	for _, definition := range extensionFieldTypes {
		items = append(items, definition)
	}
	return items
}

func ExtensionFieldType(fieldType string) (extensionspec.FieldType, bool) {
	definition, ok := extensionFieldTypes[strings.TrimSpace(strings.ToLower(fieldType))]
	return definition, ok
}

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

func ValidateDomainName(value string) (string, error) {
	domain := strings.ToLower(strings.TrimSpace(value))
	domain = strings.TrimPrefix(domain, "https://")
	domain = strings.TrimPrefix(domain, "http://")
	domain = strings.TrimSuffix(domain, "/")
	if slash := strings.Index(domain, "/"); slash >= 0 {
		domain = domain[:slash]
	}
	if domain == "" {
		return "", errors.New("domain is required")
	}
	if !domainPattern.MatchString(domain) {
		return "", errors.New("domain must be a valid hostname")
	}
	return domain, nil
}

func DefaultSiteSettings(spaceName string) SiteSettings {
	siteName := strings.TrimSpace(spaceName)
	if siteName == "" {
		siteName = "Untitled Space"
	}

	return SiteSettings{
		SiteName:     siteName,
		Tagline:      "",
		LogoURL:      "",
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
		Email: SiteEmail{
			FromName:     siteName,
			FromEmail:    "",
			ReplyToEmail: "",
			FooterText:   "",
			FooterHTML:   "",
		},
		Localization: LocalizationConfig{
			Enabled:       false,
			DefaultLocale: "en",
			Locales: []LocaleInfo{
				{Code: "en", Label: "English", Direction: "ltr"},
			},
		},
		Collaboration: CollaborationConfig{
			RealtimeEnabled:  true,
			PresenceEnabled:  true,
			ActivityEnabled:  true,
			EntryLockingMode: "lease_takeover",
			LeaseTimeoutSecs: 300,
			IdleTimeoutSecs:  60,
		},
		Comments: DefaultCommentPolicy(),
	}
}

func DefaultCollectionSettings() CollectionSettings {
	return CollectionSettings{
		AdditionalStatuses: []CollectionStatus{},
		Versioning: CollectionVersioningRules{
			Mode: "timeline_plus_live",
		},
		Editor: defaultCollectionEditorSettingsForProfile("editorial"),
		ListView: CollectionListViewSettings{
			General: CollectionViewGeneralSettings{
				DefaultView:  "table",
				EnabledViews: []string{"table", "list", "grid", "kanban", "calendar"},
			},
			Table: CollectionTableViewSettings{
				Density: "default",
			},
			List: CollectionLayoutViewSettings{
				VisibleFields: []string{"status", "updated"},
			},
			Grid: CollectionLayoutViewSettings{
				VisibleFields: []string{"status", "updated"},
			},
			Kanban: CollectionKanbanViewSettings{
				VisibleFields: []string{"status", "activity"},
				GroupBy:       "status",
				DateField:     "updated",
			},
			Calendar: CollectionCalendarViewSettings{
				DateField: "created",
			},
		},
		Form: CollectionFormSettings{
			SuccessMessage: "Thank you for your submission.",
			Captcha: CollectionFormCaptchaConfig{
				Provider: "turnstile",
			},
		},
		Comments: CollectionCommentSettings{
			Mode:   "inherit",
			Policy: DefaultCommentPolicy(),
		},
	}
}

func defaultCollectionEditorSettingsForProfile(profile string) CollectionEditorSettings {
	base := CollectionEditorSettings{
		WorkflowProfile:             "editorial",
		DefaultWorkspace:            "write",
		AllowedWorkspaces:           []string{"write", "collaborate", "structured", "review", "fullscreen"},
		SourceModes:                 []string{"visual"},
		PreviewMode:                 "split",
		LockingPolicy:               "lease_takeover",
		ReviewPolicy:                "optional",
		SelfApprovalPolicy:          "allow",
		ReviewAssignmentPolicy:      "optional",
		RequiredApprovals:           1,
		ContributionMode:            "closed",
		TranslationCompletionPolicy: "optional",
		NodeWhitelist:               []string{},
	}

	switch strings.TrimSpace(strings.ToLower(profile)) {
	case "solo":
		base.WorkflowProfile = "solo"
		base.DefaultWorkspace = "write"
		base.AllowedWorkspaces = []string{"write", "fullscreen"}
		base.PreviewMode = "inline"
		base.LockingPolicy = "soft_warning"
	case "community":
		base.WorkflowProfile = "community"
		base.DefaultWorkspace = "collaborate"
		base.AllowedWorkspaces = []string{"collaborate", "write", "review", "fullscreen"}
		base.SourceModes = []string{"visual", "source"}
		base.PreviewMode = "inline"
		base.LockingPolicy = "soft_warning"
		base.ContributionMode = "open"
	case "structured":
		base.WorkflowProfile = "structured"
		base.DefaultWorkspace = "structured"
		base.AllowedWorkspaces = []string{"structured", "review", "fullscreen"}
		base.SourceModes = []string{"visual", "source"}
		base.PreviewMode = "inline"
		base.LockingPolicy = "lease_takeover"
	case "strict":
		base.WorkflowProfile = "strict"
		base.DefaultWorkspace = "review"
		base.AllowedWorkspaces = []string{"review", "write", "structured", "fullscreen"}
		base.SourceModes = []string{"visual", "source"}
		base.LockingPolicy = "hard_lock"
		base.ReviewPolicy = "required"
		base.SelfApprovalPolicy = "disallow"
		base.ReviewAssignmentPolicy = "required"
		base.RequiredApprovals = 2
		base.TranslationCompletionPolicy = "require_all_locales_live"
	case "", "editorial":
		base.WorkflowProfile = "editorial"
	default:
		base.WorkflowProfile = "editorial"
	}

	return base
}

func DefaultCommentPolicy() CommentPolicy {
	return CommentPolicy{
		Enabled:                  true,
		ModerationMode:           "premoderated",
		RepliesEnabled:           true,
		MaxNestingDepth:          3,
		AnonymousAllowed:         true,
		EmailRequired:            true,
		RateLimit:                "standard",
		MaxLinks:                 2,
		SpamCheckEnabled:         true,
		CloseAfterDays:           0,
		RequireLogin:             false,
		PublishedOnly:            true,
		EmitAutomationEvents:     true,
		NotificationEmailEnabled: false,
	}
}

func ValidateCollectionInput(input CreateCollectionInput) (CreateCollectionInput, error) {
	return ValidateCollectionInputWithExtensions(input, AvailableExtensions{})
}

func ValidateCollectionInputWithExtensions(input CreateCollectionInput, available AvailableExtensions) (CreateCollectionInput, error) {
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

	schema, err := ValidateCollectionSchemaWithExtensions(input.Schema, available)
	if err != nil {
		return CreateCollectionInput{}, err
	}

	settings, err := ValidateCollectionSettings(input.Settings)
	if err != nil {
		return CreateCollectionInput{}, err
	}
	settings.ListView = normalizeCollectionListViewSettings(settings.ListView, schema)

	return CreateCollectionInput{
		Name:     name,
		Label:    label,
		Schema:   schema,
		Settings: settings,
	}, nil
}

func extensionFieldDefinitions(available AvailableExtensions) map[string]extensionspec.FieldType {
	if len(available.FieldTypes) == 0 {
		return extensionFieldTypes
	}
	out := make(map[string]extensionspec.FieldType, len(available.FieldTypes))
	for _, definition := range available.FieldTypes {
		key := strings.TrimSpace(strings.ToLower(definition.Key))
		if key == "" {
			continue
		}
		out[key] = definition
	}
	return out
}

func availableBlockTypes(available AvailableExtensions) map[string]struct{} {
	out := map[string]struct{}{}
	for _, blockType := range blocks.BuiltinSupportedTypes() {
		out[blockType] = struct{}{}
	}
	if len(available.BlockTypes) == 0 {
		for _, blockType := range blocks.SupportedTypes() {
			out[blockType] = struct{}{}
		}
		return out
	}
	for _, definition := range available.BlockTypes {
		key := strings.TrimSpace(strings.ToLower(definition.Key))
		if key == "" {
			continue
		}
		out[key] = struct{}{}
	}
	return out
}

func ValidateSiteSettings(input SiteSettings, fallback SiteSettings) (SiteSettings, error) {
	next := fallback

	if siteName := strings.TrimSpace(input.SiteName); siteName != "" {
		next.SiteName = siteName
	}
	next.Tagline = strings.TrimSpace(input.Tagline)
	next.LogoURL = strings.TrimSpace(input.LogoURL)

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

	next.Email = SiteEmail{
		FromName:     strings.TrimSpace(firstNonEmpty(input.Email.FromName, fallback.Email.FromName)),
		FromEmail:    strings.TrimSpace(firstNonEmpty(input.Email.FromEmail, fallback.Email.FromEmail)),
		ReplyToEmail: strings.TrimSpace(firstNonEmpty(input.Email.ReplyToEmail, fallback.Email.ReplyToEmail)),
		FooterText:   strings.TrimSpace(firstNonEmpty(input.Email.FooterText, fallback.Email.FooterText)),
		FooterHTML:   strings.TrimSpace(firstNonEmpty(input.Email.FooterHTML, fallback.Email.FooterHTML)),
	}
	if next.Email.FromName == "" {
		next.Email.FromName = next.SiteName
	}

	localization, err := validateLocalization(input.Localization, fallback.Localization)
	if err != nil {
		return SiteSettings{}, err
	}
	next.Localization = localization

	collaboration, err := validateCollaboration(input.Collaboration, fallback.Collaboration)
	if err != nil {
		return SiteSettings{}, err
	}
	next.Collaboration = collaboration

	comments, err := validateCommentPolicy(input.Comments, fallback.Comments)
	if err != nil {
		return SiteSettings{}, err
	}
	next.Comments = comments

	return next, nil
}

func validateCommentPolicy(input CommentPolicy, fallback CommentPolicy) (CommentPolicy, error) {
	next := fallback
	if next.ModerationMode == "" {
		next = DefaultCommentPolicy()
	}
	if input == (CommentPolicy{}) {
		return next, nil
	}

	next.Enabled = input.Enabled
	next.RepliesEnabled = input.RepliesEnabled
	next.AnonymousAllowed = input.AnonymousAllowed
	next.EmailRequired = input.EmailRequired
	next.SpamCheckEnabled = input.SpamCheckEnabled
	next.RequireLogin = input.RequireLogin
	next.PublishedOnly = input.PublishedOnly
	next.EmitAutomationEvents = input.EmitAutomationEvents
	next.NotificationEmailEnabled = input.NotificationEmailEnabled

	switch strings.TrimSpace(strings.ToLower(input.ModerationMode)) {
	case "", "premoderated":
		next.ModerationMode = "premoderated"
	case "auto_approve":
		next.ModerationMode = "auto_approve"
	default:
		return CommentPolicy{}, errors.New("comment moderation mode must be premoderated or auto_approve")
	}

	switch strings.TrimSpace(strings.ToLower(input.RateLimit)) {
	case "", "standard":
		next.RateLimit = "standard"
	case "relaxed", "strict":
		next.RateLimit = strings.TrimSpace(strings.ToLower(input.RateLimit))
	default:
		return CommentPolicy{}, errors.New("comment rate limit must be relaxed, standard, or strict")
	}

	if input.MaxNestingDepth > 0 {
		next.MaxNestingDepth = input.MaxNestingDepth
	}
	if next.MaxNestingDepth < 1 {
		return CommentPolicy{}, errors.New("comment max nesting depth must be at least 1")
	}
	if next.MaxNestingDepth > 8 {
		return CommentPolicy{}, errors.New("comment max nesting depth must be 8 or less")
	}

	if input.MaxLinks >= 0 {
		next.MaxLinks = input.MaxLinks
	}
	if next.MaxLinks < 0 {
		return CommentPolicy{}, errors.New("comment max links cannot be negative")
	}
	if next.MaxLinks > 20 {
		return CommentPolicy{}, errors.New("comment max links must be 20 or less")
	}

	if input.CloseAfterDays >= 0 {
		next.CloseAfterDays = input.CloseAfterDays
	}
	if next.CloseAfterDays < 0 {
		return CommentPolicy{}, errors.New("comment close-after days cannot be negative")
	}

	if next.RequireLogin {
		next.EmailRequired = true
		next.AnonymousAllowed = false
	}
	if !next.RepliesEnabled {
		next.MaxNestingDepth = 1
	}

	return next, nil
}

func validateCollectionCommentSettings(input CollectionCommentSettings, fallback CollectionCommentSettings) (CollectionCommentSettings, error) {
	next := fallback
	if next.Mode == "" {
		next = DefaultCollectionSettings().Comments
	}
	if input == (CollectionCommentSettings{}) {
		return next, nil
	}
	switch strings.TrimSpace(strings.ToLower(input.Mode)) {
	case "", "inherit":
		next.Mode = "inherit"
	case "custom", "override":
		next.Mode = "custom"
	default:
		return CollectionCommentSettings{}, errors.New("collection comment mode must be inherit or custom")
	}
	policy, err := validateCommentPolicy(input.Policy, next.Policy)
	if err != nil {
		return CollectionCommentSettings{}, err
	}
	next.Policy = policy
	return next, nil
}

func EffectiveCommentPolicy(spacePolicy CommentPolicy, collectionSettings CollectionCommentSettings) CommentPolicy {
	if strings.TrimSpace(strings.ToLower(collectionSettings.Mode)) == "custom" {
		return collectionSettings.Policy
	}
	return spacePolicy
}

func validateCollaboration(input CollaborationConfig, fallback CollaborationConfig) (CollaborationConfig, error) {
	next := fallback
	if next.EntryLockingMode == "" {
		next = DefaultSiteSettings("").Collaboration
	}
	if strings.TrimSpace(input.EntryLockingMode) == "" && input.LeaseTimeoutSecs == 0 && input.IdleTimeoutSecs == 0 {
		return next, nil
	}

	next.RealtimeEnabled = input.RealtimeEnabled
	next.PresenceEnabled = input.PresenceEnabled
	next.ActivityEnabled = input.ActivityEnabled

	if mode := strings.TrimSpace(input.EntryLockingMode); mode != "" {
		switch mode {
		case "lease_takeover", "soft_warning", "hard_lock":
			next.EntryLockingMode = mode
		default:
			return CollaborationConfig{}, errors.New("collaboration entry locking mode must be lease_takeover, soft_warning, or hard_lock")
		}
	}

	if input.LeaseTimeoutSecs > 0 {
		next.LeaseTimeoutSecs = input.LeaseTimeoutSecs
	}
	if input.IdleTimeoutSecs > 0 {
		next.IdleTimeoutSecs = input.IdleTimeoutSecs
	}

	if next.LeaseTimeoutSecs < 30 {
		return CollaborationConfig{}, errors.New("lease timeout must be at least 30 seconds")
	}
	if next.IdleTimeoutSecs < 15 {
		return CollaborationConfig{}, errors.New("idle timeout must be at least 15 seconds")
	}

	return next, nil
}

func ValidateCollectionSchema(input CollectionSchema) (CollectionSchema, error) {
	return ValidateCollectionSchemaWithExtensions(input, AvailableExtensions{})
}

func ValidateCollectionSchemaWithExtensions(input CollectionSchema, available AvailableExtensions) (CollectionSchema, error) {
	if len(input.Fields) == 0 {
		return CollectionSchema{}, errors.New("at least one field is required")
	}

	seen := make(map[string]struct{}, len(input.Fields))
	fields := make([]FieldDefinition, 0, len(input.Fields))
	for _, field := range input.Fields {
		next, err := ValidateFieldDefinitionWithExtensions(field, available)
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

func ValidateCollectionSettings(input CollectionSettings) (CollectionSettings, error) {
	settings := DefaultCollectionSettings()

	statuses := make([]CollectionStatus, 0, len(input.AdditionalStatuses))
	seen := map[string]struct{}{}
	formManaged := input.Form.Managed || input.Form.Enabled
	for _, raw := range input.AdditionalStatuses {
		value := normalizeIdentifier(raw.Value)
		if value == "" {
			continue
		}
		if !identifierPattern.MatchString(value) {
			return CollectionSettings{}, fmt.Errorf("%w: status values must start with a letter and contain only lowercase letters, numbers, and underscores", errInvalidIdentifier)
		}
		if _, reserved := reservedStatuses[value]; reserved {
			if formManaged && (value == "new" || value == "reviewed" || value == "spam") {
				continue
			}
			return CollectionSettings{}, fmt.Errorf("status %q is reserved and managed by the system", value)
		}
		if _, exists := seen[value]; exists {
			return CollectionSettings{}, fmt.Errorf("duplicate status %q", value)
		}
		seen[value] = struct{}{}
		label := strings.TrimSpace(raw.Label)
		if label == "" {
			label = humanizeIdentifier(value)
		}
		statuses = append(statuses, CollectionStatus{
			Value: value,
			Label: label,
		})
	}
	settings.AdditionalStatuses = statuses

	switch strings.TrimSpace(strings.ToLower(input.Versioning.Mode)) {
	case "", "timeline_plus_live":
		settings.Versioning.Mode = "timeline_plus_live"
	case "timeline", "full":
		settings.Versioning.Mode = "timeline"
	case "snapshot_latest", "latest":
		settings.Versioning.Mode = "snapshot_latest"
	case "none":
		settings.Versioning.Mode = "none"
	default:
		return CollectionSettings{}, fmt.Errorf("unsupported versioning mode %q", input.Versioning.Mode)
	}

	editor, err := validateCollectionEditorSettings(input.Editor)
	if err != nil {
		return CollectionSettings{}, err
	}
	settings.Editor = editor

	form, err := validateCollectionFormSettings(input.Form)
	if err != nil {
		return CollectionSettings{}, err
	}
	settings.Form = form
	comments, err := validateCollectionCommentSettings(input.Comments, settings.Comments)
	if err != nil {
		return CollectionSettings{}, err
	}
	settings.Comments = comments
	if settings.Form.Managed {
		settings.AdditionalStatuses = mergeFormStatuses(settings.AdditionalStatuses)
	}
	settings.ListView = normalizeCollectionListViewSettings(input.ListView, CollectionSchema{})

	return settings, nil
}

func normalizeCollectionListViewSettings(input CollectionListViewSettings, schema CollectionSchema) CollectionListViewSettings {
	settings := DefaultCollectionSettings().ListView
	fieldNames := map[string]struct{}{}
	fieldTypes := map[string]string{}
	for _, field := range schema.Fields {
		fieldNames[field.Name] = struct{}{}
		fieldTypes[field.Name] = field.Type
	}

	general := input.General
	if general.PrimaryField == "" {
		general.PrimaryField = input.PrimaryField
	}
	if general.DefaultView == "" {
		general.DefaultView = input.DefaultView
	}
	if len(general.EnabledViews) == 0 {
		general.EnabledViews = input.EnabledViews
	}

	if candidate := normalizeIdentifier(general.PrimaryField); candidate != "" {
		if len(fieldNames) == 0 {
			settings.General.PrimaryField = candidate
		} else if _, ok := fieldNames[candidate]; ok {
			settings.General.PrimaryField = candidate
		}
	}

	seenViews := map[string]struct{}{}
	views := make([]string, 0, len(general.EnabledViews))
	for _, raw := range general.EnabledViews {
		view := strings.TrimSpace(strings.ToLower(raw))
		if _, ok := validCollectionViews[view]; !ok {
			continue
		}
		if _, exists := seenViews[view]; exists {
			continue
		}
		seenViews[view] = struct{}{}
		views = append(views, view)
	}
	if len(views) == 0 {
		views = append([]string(nil), settings.General.EnabledViews...)
	}
	settings.General.EnabledViews = views

	if candidate := strings.TrimSpace(strings.ToLower(general.DefaultView)); candidate != "" {
		if _, ok := validCollectionViews[candidate]; ok {
			settings.General.DefaultView = candidate
		}
	}
	if !sliceContains(settings.General.EnabledViews, settings.General.DefaultView) {
		settings.General.DefaultView = settings.General.EnabledViews[0]
	}

	table := input.Table
	if table.VisibleColumns == nil && input.VisibleColumns != nil {
		table.VisibleColumns = input.VisibleColumns
	}
	settings.Table = normalizeTableViewSettings(table, fieldNames, settings.Table)

	settings.List = normalizeLayoutViewSettings(input.List, fieldNames, settings.List)
	settings.Grid = normalizeLayoutViewSettings(input.Grid, fieldNames, settings.Grid)
	settings.Kanban = normalizeKanbanViewSettings(input.Kanban, fieldNames, fieldTypes, settings.Kanban)
	settings.Calendar = normalizeCalendarViewSettings(input.Calendar, fieldNames, fieldTypes, settings.Calendar)

	return settings
}

func normalizeLayoutViewSettings(
	input CollectionLayoutViewSettings,
	fieldNames map[string]struct{},
	defaults CollectionLayoutViewSettings,
) CollectionLayoutViewSettings {
	settings := defaults
	if candidate := normalizeIdentifier(input.SecondaryField); candidate != "" {
		if len(fieldNames) == 0 {
			settings.SecondaryField = candidate
		} else if _, ok := fieldNames[candidate]; ok {
			settings.SecondaryField = candidate
		}
	}
	if input.VisibleFields != nil {
		settings.VisibleFields = normalizeListViewColumnKeys(input.VisibleFields, fieldNames)
	}
	return settings
}

func normalizeTableViewSettings(
	input CollectionTableViewSettings,
	fieldNames map[string]struct{},
	defaults CollectionTableViewSettings,
) CollectionTableViewSettings {
	settings := defaults
	if input.VisibleColumns != nil {
		settings.VisibleColumns = normalizeListViewColumnKeys(input.VisibleColumns, fieldNames)
	}
	if input.PinnedColumns != nil {
		settings.PinnedColumns = normalizeListViewColumnKeys(input.PinnedColumns, fieldNames)
	}
	if input.ColumnWidths != nil {
		settings.ColumnWidths = normalizeTableColumnWidths(input.ColumnWidths, fieldNames)
	}
	switch normalizeTableDensity(input.Density) {
	case "compact", "default", "comfortable":
		settings.Density = normalizeTableDensity(input.Density)
	}
	return settings
}

func normalizeKanbanViewSettings(
	input CollectionKanbanViewSettings,
	fieldNames map[string]struct{},
	fieldTypes map[string]string,
	defaults CollectionKanbanViewSettings,
) CollectionKanbanViewSettings {
	settings := defaults
	if candidate := normalizeIdentifier(input.SecondaryField); candidate != "" {
		if len(fieldNames) == 0 {
			settings.SecondaryField = candidate
		} else if _, ok := fieldNames[candidate]; ok {
			settings.SecondaryField = candidate
		}
	}
	if input.VisibleFields != nil {
		settings.VisibleFields = normalizeListViewColumnKeys(input.VisibleFields, fieldNames)
	}
	if candidate := normalizeKanbanGroupKey(input.GroupBy, fieldNames, fieldTypes); candidate != "" {
		settings.GroupBy = candidate
	}
	if candidate := normalizeDateViewFieldKey(input.DateField, fieldNames, fieldTypes); candidate != "" {
		settings.DateField = candidate
	}
	return settings
}

func normalizeCalendarViewSettings(
	input CollectionCalendarViewSettings,
	fieldNames map[string]struct{},
	fieldTypes map[string]string,
	defaults CollectionCalendarViewSettings,
) CollectionCalendarViewSettings {
	settings := defaults
	if candidate := normalizeDateViewFieldKey(input.DateField, fieldNames, fieldTypes); candidate != "" {
		settings.DateField = candidate
	}
	return settings
}

func normalizeListViewColumnKeys(values []string, fieldNames map[string]struct{}) []string {
	if values == nil {
		return nil
	}
	seen := map[string]struct{}{}
	columns := make([]string, 0, len(values))
	for _, raw := range values {
		column := normalizeListViewColumnKey(raw, fieldNames)
		if column == "" {
			continue
		}
		if _, exists := seen[column]; exists {
			continue
		}
		seen[column] = struct{}{}
		columns = append(columns, column)
	}
	return columns
}

func normalizeTableColumnWidths(values map[string]int, fieldNames map[string]struct{}) map[string]int {
	if values == nil {
		return nil
	}
	widths := map[string]int{}
	for rawKey, rawWidth := range values {
		key := normalizeListViewColumnKey(rawKey, fieldNames)
		if key == "" {
			continue
		}
		width := rawWidth
		if width < 96 {
			width = 96
		} else if width > 720 {
			width = 720
		}
		widths[key] = width
	}
	return widths
}

func normalizeTableDensity(value string) string {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "compact":
		return "compact"
	case "comfortable":
		return "comfortable"
	case "default":
		return "default"
	default:
		return ""
	}
}

func normalizeListViewColumnKey(value string, fieldNames map[string]struct{}) string {
	column := strings.TrimSpace(strings.ToLower(value))
	if column == "" {
		return ""
	}
	switch column {
	case "title", "id", "slug", "status", "created", "scheduled", "published", "live", "contribution", "review", "language", "translations", "activity", "views", "updated":
		return column
	}
	if strings.HasPrefix(column, "field:") {
		name := normalizeIdentifier(strings.TrimPrefix(column, "field:"))
		if name == "" {
			return ""
		}
		if len(fieldNames) == 0 {
			return "field:" + name
		}
		if _, ok := fieldNames[name]; ok {
			return "field:" + name
		}
	}
	return ""
}

func normalizeDateViewFieldKey(value string, fieldNames map[string]struct{}, fieldTypes map[string]string) string {
	field := strings.TrimSpace(strings.ToLower(value))
	if field == "" {
		return ""
	}
	switch field {
	case "created", "updated", "scheduled", "published":
		return field
	}
	if strings.HasPrefix(field, "field:") {
		name := normalizeIdentifier(strings.TrimPrefix(field, "field:"))
		if name == "" {
			return ""
		}
		if len(fieldNames) == 0 {
			return "field:" + name
		}
		if _, ok := fieldNames[name]; ok && strings.TrimSpace(strings.ToLower(fieldTypes[name])) == "date" {
			return "field:" + name
		}
	}
	return ""
}

func normalizeKanbanGroupKey(value string, fieldNames map[string]struct{}, fieldTypes map[string]string) string {
	groupBy := strings.TrimSpace(strings.ToLower(value))
	if groupBy == "" {
		return ""
	}
	switch groupBy {
	case "status", "review_state", "contribution_state":
		return groupBy
	}
	if strings.HasPrefix(groupBy, "field:") {
		name := normalizeIdentifier(strings.TrimPrefix(groupBy, "field:"))
		if name == "" {
			return ""
		}
		if len(fieldNames) == 0 {
			return "field:" + name
		}
		if _, ok := fieldNames[name]; ok && strings.TrimSpace(strings.ToLower(fieldTypes[name])) == "select" {
			return "field:" + name
		}
	}
	return ""
}

func sliceContains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func validateCollectionEditorSettings(input CollectionEditorSettings) (CollectionEditorSettings, error) {
	settings := DefaultCollectionSettings().Editor
	profile := ""

	switch candidate := strings.TrimSpace(strings.ToLower(input.WorkflowProfile)); candidate {
	case "", "solo", "editorial", "community", "structured", "strict":
		if candidate != "" {
			profile = candidate
			settings = defaultCollectionEditorSettingsForProfile(candidate)
		}
	default:
		return CollectionEditorSettings{}, fmt.Errorf("unsupported workflow profile %q", input.WorkflowProfile)
	}
	if profile == "" {
		settings = defaultCollectionEditorSettingsForProfile(settings.WorkflowProfile)
	}
	profileDefaults := settings

	switch workspace := strings.TrimSpace(strings.ToLower(input.DefaultWorkspace)); workspace {
	case "", "write", "collaborate", "structured", "review", "fullscreen":
		if workspace != "" {
			settings.DefaultWorkspace = workspace
		}
	default:
		return CollectionEditorSettings{}, fmt.Errorf("unsupported default workspace %q", input.DefaultWorkspace)
	}

	allowedWorkspaceSet := map[string]struct{}{}
	settings.AllowedWorkspaces = settings.AllowedWorkspaces[:0]
	for _, raw := range input.AllowedWorkspaces {
		workspace := strings.TrimSpace(strings.ToLower(raw))
		switch workspace {
		case "":
			continue
		case "write", "collaborate", "structured", "review", "fullscreen":
		default:
			return CollectionEditorSettings{}, fmt.Errorf("unsupported workspace %q", raw)
		}
		if _, exists := allowedWorkspaceSet[workspace]; exists {
			continue
		}
		allowedWorkspaceSet[workspace] = struct{}{}
		settings.AllowedWorkspaces = append(settings.AllowedWorkspaces, workspace)
	}
	if len(settings.AllowedWorkspaces) == 0 {
		settings.AllowedWorkspaces = append([]string(nil), profileDefaults.AllowedWorkspaces...)
	}
	if _, ok := allowedWorkspaceSet[settings.DefaultWorkspace]; len(allowedWorkspaceSet) > 0 && !ok {
		settings.DefaultWorkspace = settings.AllowedWorkspaces[0]
	}

	sourceModeSet := map[string]struct{}{}
	settings.SourceModes = settings.SourceModes[:0]
	for _, raw := range input.SourceModes {
		mode := strings.TrimSpace(strings.ToLower(raw))
		switch mode {
		case "":
			continue
		case "visual", "source":
		default:
			return CollectionEditorSettings{}, fmt.Errorf("unsupported source mode %q", raw)
		}
		if _, exists := sourceModeSet[mode]; exists {
			continue
		}
		sourceModeSet[mode] = struct{}{}
		settings.SourceModes = append(settings.SourceModes, mode)
	}
	if len(settings.SourceModes) == 0 {
		settings.SourceModes = append([]string(nil), profileDefaults.SourceModes...)
	}

	switch preview := strings.TrimSpace(strings.ToLower(input.PreviewMode)); preview {
	case "", "none", "inline", "split":
		if preview != "" {
			settings.PreviewMode = preview
		}
	default:
		return CollectionEditorSettings{}, fmt.Errorf("unsupported preview mode %q", input.PreviewMode)
	}

	switch policy := strings.TrimSpace(strings.ToLower(input.LockingPolicy)); policy {
	case "", "inherit", "lease_takeover", "soft_warning", "hard_lock":
		if policy != "" {
			settings.LockingPolicy = policy
		}
	default:
		return CollectionEditorSettings{}, fmt.Errorf("unsupported locking policy %q", input.LockingPolicy)
	}

	switch policy := strings.TrimSpace(strings.ToLower(input.ReviewPolicy)); policy {
	case "", "optional", "required":
		if policy != "" {
			settings.ReviewPolicy = policy
		}
	default:
		return CollectionEditorSettings{}, fmt.Errorf("unsupported review policy %q", input.ReviewPolicy)
	}

	switch policy := strings.TrimSpace(strings.ToLower(input.SelfApprovalPolicy)); policy {
	case "", "allow", "disallow":
		if policy != "" {
			settings.SelfApprovalPolicy = policy
		}
	default:
		return CollectionEditorSettings{}, fmt.Errorf("unsupported self approval policy %q", input.SelfApprovalPolicy)
	}

	switch policy := strings.TrimSpace(strings.ToLower(input.ReviewAssignmentPolicy)); policy {
	case "", "optional", "required":
		if policy != "" {
			settings.ReviewAssignmentPolicy = policy
		}
	default:
		return CollectionEditorSettings{}, fmt.Errorf("unsupported review assignment policy %q", input.ReviewAssignmentPolicy)
	}

	switch {
	case input.RequiredApprovals <= 0:
		settings.RequiredApprovals = profileDefaults.RequiredApprovals
	case input.RequiredApprovals > 10:
		return CollectionEditorSettings{}, fmt.Errorf("required approvals must be between 1 and 10")
	default:
		settings.RequiredApprovals = input.RequiredApprovals
	}

	switch mode := strings.TrimSpace(strings.ToLower(input.ContributionMode)); mode {
	case "", "closed", "inbox", "open":
		if mode != "" {
			settings.ContributionMode = mode
		}
	default:
		return CollectionEditorSettings{}, fmt.Errorf("unsupported contribution mode %q", input.ContributionMode)
	}

	switch policy := strings.TrimSpace(strings.ToLower(input.TranslationCompletionPolicy)); policy {
	case "", "optional", "require_all_locales_present", "require_all_locales_live":
		if policy != "" {
			settings.TranslationCompletionPolicy = policy
		}
	default:
		return CollectionEditorSettings{}, fmt.Errorf("unsupported translation completion policy %q", input.TranslationCompletionPolicy)
	}

	whitelistSeen := map[string]struct{}{}
	settings.NodeWhitelist = settings.NodeWhitelist[:0]
	availableBlocks := availableBlockTypes(AvailableExtensions{})
	for _, raw := range input.NodeWhitelist {
		blockType := strings.TrimSpace(strings.ToLower(raw))
		if blockType == "" {
			continue
		}
		if _, ok := availableBlocks[blockType]; !ok {
			return CollectionEditorSettings{}, fmt.Errorf("unsupported editor node %q", raw)
		}
		if _, exists := whitelistSeen[blockType]; exists {
			continue
		}
		whitelistSeen[blockType] = struct{}{}
		settings.NodeWhitelist = append(settings.NodeWhitelist, blockType)
	}

	return settings, nil
}

func validateCollectionFormSettings(input CollectionFormSettings) (CollectionFormSettings, error) {
	settings := DefaultCollectionSettings().Form
	settings.Managed = input.Managed
	settings.Enabled = input.Enabled
	settings.SuccessMessage = strings.TrimSpace(firstNonEmpty(input.SuccessMessage, settings.SuccessMessage))
	settings.RedirectURL = strings.TrimSpace(input.RedirectURL)
	settings.EmailNotifications = input.EmailNotifications

	seen := map[string]struct{}{}
	settings.NotifyEmails = make([]string, 0, len(input.NotifyEmails))
	for _, raw := range input.NotifyEmails {
		email := strings.ToLower(strings.TrimSpace(raw))
		if email == "" {
			continue
		}
		if !strings.Contains(email, "@") {
			return CollectionFormSettings{}, fmt.Errorf("invalid notification email %q", raw)
		}
		if _, ok := seen[email]; ok {
			continue
		}
		seen[email] = struct{}{}
		settings.NotifyEmails = append(settings.NotifyEmails, email)
	}

	settings.Captcha.Enabled = input.Captcha.Enabled
	switch strings.TrimSpace(strings.ToLower(input.Captcha.Provider)) {
	case "", "turnstile":
		settings.Captcha.Provider = "turnstile"
	case "recaptcha":
		settings.Captcha.Provider = "recaptcha"
	case "hcaptcha":
		settings.Captcha.Provider = "hcaptcha"
	default:
		return CollectionFormSettings{}, fmt.Errorf("unsupported captcha provider %q", input.Captcha.Provider)
	}
	settings.Captcha.SiteKey = strings.TrimSpace(input.Captcha.SiteKey)
	settings.Captcha.SecretKey = strings.TrimSpace(input.Captcha.SecretKey)

	if settings.Enabled && !settings.Managed {
		settings.Managed = true
	}
	if settings.EmailNotifications && len(settings.NotifyEmails) == 0 {
		return CollectionFormSettings{}, errors.New("at least one notification email is required when email notifications are enabled")
	}
	if settings.Captcha.Enabled && settings.Enabled {
		if settings.Captcha.SiteKey == "" || settings.Captcha.SecretKey == "" {
			return CollectionFormSettings{}, errors.New("captcha site key and secret key are required when captcha is enabled")
		}
	}
	if settings.RedirectURL != "" {
		parsed, err := url.Parse(settings.RedirectURL)
		if err != nil || (!parsed.IsAbs() && !strings.HasPrefix(settings.RedirectURL, "/")) {
			return CollectionFormSettings{}, fmt.Errorf("invalid redirect url %q", input.RedirectURL)
		}
	}
	return settings, nil
}

func mergeFormStatuses(statuses []CollectionStatus) []CollectionStatus {
	out := make([]CollectionStatus, 0, len(statuses)+3)
	seen := map[string]struct{}{}
	for _, status := range statuses {
		value := normalizeIdentifier(status.Value)
		if value == "" {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, status)
	}
	for _, status := range []CollectionStatus{
		{Value: "new", Label: "New"},
		{Value: "reviewed", Label: "Reviewed"},
		{Value: "spam", Label: "Spam"},
	} {
		if _, ok := seen[status.Value]; ok {
			continue
		}
		out = append(out, status)
	}
	return out
}

func ValidateFieldDefinition(input FieldDefinition) (FieldDefinition, error) {
	return ValidateFieldDefinitionWithExtensions(input, AvailableExtensions{})
}

func ValidateFieldDefinitionWithExtensions(input FieldDefinition, available AvailableExtensions) (FieldDefinition, error) {
	name := normalizeIdentifier(input.Name)
	label := strings.TrimSpace(input.Label)
	fieldType := strings.TrimSpace(strings.ToLower(input.Type))
	placeholder := strings.TrimSpace(input.Placeholder)
	availableFieldTypes := extensionFieldDefinitions(available)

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
		if _, exists := availableFieldTypes[fieldType]; !exists {
			return FieldDefinition{}, fmt.Errorf("%w: %s", errUnsupportedField, fieldType)
		}
	}
	target := normalizeIdentifier(input.Target)
	cardinality := ""
	options := make([]string, 0, len(input.Options))
	config := map[string]any{}
	if fieldType == "" {
		fieldType = "text"
	}
	if fieldType == "select" || fieldType == "multiselect" {
		seenOptions := map[string]struct{}{}
		for _, raw := range input.Options {
			value := strings.TrimSpace(raw)
			if value == "" {
				continue
			}
			if _, ok := seenOptions[value]; ok {
				continue
			}
			seenOptions[value] = struct{}{}
			options = append(options, value)
		}
		if len(options) == 0 {
			return FieldDefinition{}, errors.New("select fields require at least one option")
		}
	}
	if fieldType == "relation" {
		if target == "" {
			return FieldDefinition{}, errors.New("relation fields require a target collection")
		}
		if !identifierPattern.MatchString(target) {
			return FieldDefinition{}, fmt.Errorf("%w: relation targets must contain only lowercase letters, numbers, and underscores", errInvalidIdentifier)
		}
		cardinality = strings.TrimSpace(strings.ToLower(input.Cardinality))
		if cardinality == "" {
			cardinality = "many_to_one"
		}
		if _, ok := supportedCardinality[cardinality]; !ok {
			return FieldDefinition{}, fmt.Errorf("unsupported relation cardinality %q", input.Cardinality)
		}
	}

	allowedBlocks := make([]string, 0, len(input.AllowedBlocks))
	if fieldType == "blocks" || fieldType == "document" {
		availableBlocks := availableBlockTypes(available)
		seen := map[string]struct{}{}
		for _, raw := range input.AllowedBlocks {
			blockType := strings.TrimSpace(strings.ToLower(raw))
			if blockType == "" {
				continue
			}
			if _, ok := availableBlocks[blockType]; !ok {
				return FieldDefinition{}, fmt.Errorf("%w: unsupported block type %s", errUnsupportedField, blockType)
			}
			if _, exists := seen[blockType]; exists {
				continue
			}
			seen[blockType] = struct{}{}
			allowedBlocks = append(allowedBlocks, blockType)
		}
	}
	if definition, ok := availableFieldTypes[fieldType]; ok {
		validatedConfig, err := extensionspec.ValidateFields(input.Config, definition.ConfigFields, nil)
		if err != nil {
			return FieldDefinition{}, fmt.Errorf("field %s %v", name, err)
		}
		config = validatedConfig
		switch definition.BaseType {
		case "text", "textarea", "number", "boolean", "url":
		default:
			return FieldDefinition{}, fmt.Errorf("%w: unsupported extension base type %s", errUnsupportedField, definition.BaseType)
		}
	}

	readRoles := normalizeRoleRefs(input.ReadRoles)
	writeRoles := normalizeRoleRefs(input.WriteRoles)

	return FieldDefinition{
		Name:          name,
		Label:         label,
		Type:          fieldType,
		Required:      input.Required,
		Placeholder:   placeholder,
		Options:       options,
		Localized:     input.Localized,
		Target:        target,
		Cardinality:   cardinality,
		AllowedBlocks: allowedBlocks,
		ReadRoles:     readRoles,
		WriteRoles:    writeRoles,
		Config:        config,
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
