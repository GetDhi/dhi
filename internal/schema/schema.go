package schema

import (
	"time"

	"dhi/internal/permissions"
)

type Space struct {
	ID                string                        `json:"id"`
	OrganizationID    string                        `json:"organization_id"`
	Name              string                        `json:"name"`
	Slug              string                        `json:"slug"`
	Description       string                        `json:"description"`
	Role              string                        `json:"role"`
	Site              SiteSettings                  `json:"site"`
	Domains           []Domain                      `json:"domains,omitempty"`
	Capabilities      permissions.Capabilities      `json:"capabilities"`
	CurrentRoleScopes []permissions.CollectionScope `json:"current_role_scopes,omitempty"`
	CreatedAt         time.Time                     `json:"created_at"`
	UpdatedAt         time.Time                     `json:"updated_at"`
}

type Domain struct {
	ID                string     `json:"id"`
	SpaceID           string     `json:"space_id"`
	Domain            string     `json:"domain"`
	IsPrimary         bool       `json:"is_primary"`
	VerifiedAt        *time.Time `json:"verified_at,omitempty"`
	VerificationHost  string     `json:"verification_host,omitempty"`
	VerificationValue string     `json:"verification_value,omitempty"`
	HealthStatus      string     `json:"health_status"`
	HealthMessage     string     `json:"health_message,omitempty"`
	LastCheckedAt     *time.Time `json:"last_checked_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type SiteSettings struct {
	SiteName      string              `json:"site_name"`
	Tagline       string              `json:"tagline"`
	LogoURL       string              `json:"logo_url,omitempty"`
	PostsPerPage  int                 `json:"posts_per_page"`
	Collections   SiteCollections     `json:"collections"`
	Navigation    []NavigationItem    `json:"navigation"`
	SEO           SiteSEO             `json:"seo"`
	Theme         SiteTheme           `json:"theme"`
	Email         SiteEmail           `json:"email"`
	Localization  LocalizationConfig  `json:"localization"`
	Collaboration CollaborationConfig `json:"collaboration"`
	Proposals     ProposalSettings    `json:"proposals"`
	Comments      CommentPolicy       `json:"comments"`
}

type SiteCollections struct {
	Posts string `json:"posts"`
	Pages string `json:"pages"`
	Links string `json:"links"`
}

type NavigationItem struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

type SiteSEO struct {
	TitleSuffix string `json:"title_suffix"`
	Description string `json:"description"`
}

type SiteTheme struct {
	Key      string         `json:"key"`
	Settings map[string]any `json:"settings"`
}

type SiteEmail struct {
	FromName     string `json:"from_name"`
	FromEmail    string `json:"from_email"`
	ReplyToEmail string `json:"reply_to_email"`
	FooterText   string `json:"footer_text"`
	FooterHTML   string `json:"footer_html"`
}

type LocalizationConfig struct {
	Enabled       bool         `json:"enabled"`
	DefaultLocale string       `json:"default_locale"`
	Locales       []LocaleInfo `json:"locales"`
}

type CollaborationConfig struct {
	RealtimeEnabled  bool   `json:"realtime_enabled"`
	PresenceEnabled  bool   `json:"presence_enabled"`
	ActivityEnabled  bool   `json:"activity_feed_enabled"`
	EntryLockingMode string `json:"entry_locking_mode"`
	LeaseTimeoutSecs int    `json:"lease_timeout_seconds"`
	IdleTimeoutSecs  int    `json:"idle_timeout_seconds"`
}

type ProposalSettings struct {
	BaseSnapshotRetentionDays *int `json:"base_snapshot_retention_days,omitempty"`
}

type LocaleInfo struct {
	Code      string `json:"code"`
	Label     string `json:"label"`
	Direction string `json:"direction"`
}

type Collection struct {
	ID        string             `json:"id"`
	SpaceID   string             `json:"space_id"`
	Name      string             `json:"name"`
	Label     string             `json:"label"`
	Schema    CollectionSchema   `json:"schema"`
	Settings  CollectionSettings `json:"settings"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`
}

type CollectionSchema struct {
	Localized bool              `json:"localized"`
	Fields    []FieldDefinition `json:"fields"`
}

type CollectionSettings struct {
	AdditionalStatuses []CollectionStatus         `json:"additional_statuses,omitempty"`
	Versioning         CollectionVersioningRules  `json:"versioning"`
	Editor             CollectionEditorSettings   `json:"editor"`
	EditorLayout       CollectionEditorLayout     `json:"editor_layout,omitempty"`
	ListView           CollectionListViewSettings `json:"list_view"`
	Form               CollectionFormSettings     `json:"form"`
	Comments           CollectionCommentSettings  `json:"comments"`
}

type CollectionEditorLayout struct {
	Sections []CollectionEditorLayoutSection `json:"sections,omitempty"`
}

type CollectionEditorLayoutSection struct {
	Label  string                        `json:"label,omitempty"`
	Zone   string                        `json:"zone"`
	Fields []CollectionEditorLayoutField `json:"fields"`
}

type CollectionEditorLayoutField struct {
	Name  string `json:"name"`
	Width string `json:"width,omitempty"`
}

type CollectionViewGeneralSettings struct {
	PrimaryField string   `json:"primary_field,omitempty"`
	DefaultView  string   `json:"default_view,omitempty"`
	EnabledViews []string `json:"enabled_views,omitempty"`
}

type CollectionTableViewSettings struct {
	VisibleColumns []string       `json:"visible_columns"`
	PinnedColumns  []string       `json:"pinned_columns,omitempty"`
	ColumnWidths   map[string]int `json:"column_widths,omitempty"`
	Density        string         `json:"density,omitempty"`
}

type CollectionLayoutViewSettings struct {
	SecondaryField string   `json:"secondary_field,omitempty"`
	VisibleFields  []string `json:"visible_fields"`
}

type CollectionKanbanViewSettings struct {
	SecondaryField string   `json:"secondary_field,omitempty"`
	VisibleFields  []string `json:"visible_fields"`
	GroupBy        string   `json:"group_by,omitempty"`
	DateField      string   `json:"date_field,omitempty"`
}

type CollectionCalendarViewSettings struct {
	DateField string `json:"date_field,omitempty"`
}

type CollectionListViewSettings struct {
	General  CollectionViewGeneralSettings  `json:"general,omitempty"`
	Table    CollectionTableViewSettings    `json:"table,omitempty"`
	List     CollectionLayoutViewSettings   `json:"list,omitempty"`
	Grid     CollectionLayoutViewSettings   `json:"grid,omitempty"`
	Kanban   CollectionKanbanViewSettings   `json:"kanban,omitempty"`
	Calendar CollectionCalendarViewSettings `json:"calendar,omitempty"`

	PrimaryField   string   `json:"primary_field,omitempty"`
	VisibleColumns []string `json:"visible_columns,omitempty"`
	DefaultView    string   `json:"default_view,omitempty"`
	EnabledViews   []string `json:"enabled_views,omitempty"`
}

type CommentPolicy struct {
	Enabled                  bool   `json:"enabled"`
	ModerationMode           string `json:"moderation_mode"`
	RepliesEnabled           bool   `json:"replies_enabled"`
	MaxNestingDepth          int    `json:"max_nesting_depth"`
	AnonymousAllowed         bool   `json:"anonymous_allowed"`
	EmailRequired            bool   `json:"email_required"`
	RateLimit                string `json:"rate_limit"`
	MaxLinks                 int    `json:"max_links"`
	SpamCheckEnabled         bool   `json:"spam_check_enabled"`
	CloseAfterDays           int    `json:"close_after_days"`
	RequireLogin             bool   `json:"require_login"`
	PublishedOnly            bool   `json:"published_only"`
	EmitAutomationEvents     bool   `json:"emit_automation_events"`
	NotificationEmailEnabled bool   `json:"notification_email_enabled"`
}

type CollectionCommentSettings struct {
	Mode   string        `json:"mode"`
	Policy CommentPolicy `json:"policy"`
}

type CollectionStatus struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type CollectionVersioningRules struct {
	Mode string `json:"mode"`
}

type CollectionEditorSettings struct {
	SourceModes                       []string `json:"source_modes,omitempty"`
	LockingPolicy                     string   `json:"locking_policy"`
	ProposalMode                      string   `json:"proposal_mode"`
	ProposalBaseSnapshotRetentionDays *int     `json:"proposal_base_snapshot_retention_days,omitempty"`
	TranslationCompletionPolicy       string   `json:"translation_completion_policy"`
	NodeWhitelist                     []string `json:"node_whitelist,omitempty"`
}

type CollectionFormSettings struct {
	Managed            bool                        `json:"managed"`
	Enabled            bool                        `json:"enabled"`
	SuccessMessage     string                      `json:"success_message"`
	RedirectURL        string                      `json:"redirect_url"`
	EmailNotifications bool                        `json:"email_notifications"`
	NotifyEmails       []string                    `json:"notify_emails,omitempty"`
	Captcha            CollectionFormCaptchaConfig `json:"captcha"`
}

type CollectionFormCaptchaConfig struct {
	Enabled   bool   `json:"enabled"`
	Provider  string `json:"provider"`
	SiteKey   string `json:"site_key"`
	SecretKey string `json:"secret_key"`
}

type FieldDefinition struct {
	Name         string         `json:"name"`
	Label        string         `json:"label"`
	Type         string         `json:"type"`
	Required     bool           `json:"required"`
	Placeholder  string         `json:"placeholder,omitempty"`
	Options      []string       `json:"options,omitempty"`
	Localized    bool           `json:"localized,omitempty"`
	Target       string         `json:"target,omitempty"`
	Cardinality  string         `json:"cardinality,omitempty"`
	AllowedNodes []string       `json:"allowed_nodes,omitempty"`
	ReadRoles    []string       `json:"read_roles,omitempty"`
	WriteRoles   []string       `json:"write_roles,omitempty"`
	Config       map[string]any `json:"config,omitempty"`
}

type CreateSpaceInput struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Template    string `json:"template"`
}

type DuplicateSpaceInput struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type SpaceTransferInput struct {
	TargetOrganizationSlug string `json:"target_organization_slug"`
}

type SpaceTransferMemberMapping struct {
	SourceUserID string    `json:"source_user_id"`
	Email        string    `json:"email"`
	Name         string    `json:"name"`
	Role         string    `json:"role,omitempty"`
	JoinedAt     time.Time `json:"joined_at,omitempty"`
	IsMember     bool      `json:"is_member"`
	TargetUserID string    `json:"target_user_id,omitempty"`
	TargetName   string    `json:"target_name,omitempty"`
	Status       string    `json:"status"`
}

type SpaceTransferPreflight struct {
	SourceOrganizationID   string                       `json:"source_organization_id"`
	TargetOrganizationID   string                       `json:"target_organization_id"`
	TargetOrganizationSlug string                       `json:"target_organization_slug"`
	TargetOrganizationName string                       `json:"target_organization_name"`
	MemberMappings         []SpaceTransferMemberMapping `json:"member_mappings"`
	UnresolvedCount        int                          `json:"unresolved_count"`
}

type CreateDomainInput struct {
	Domain    string `json:"domain"`
	IsPrimary bool   `json:"is_primary"`
}

type UpdateDomainInput struct {
	Domain    string `json:"domain"`
	IsPrimary bool   `json:"is_primary"`
}

type UpdateSiteInput struct {
	Site SiteSettings `json:"site"`
}

type CreateCollectionInput struct {
	Name     string             `json:"name"`
	Label    string             `json:"label"`
	Schema   CollectionSchema   `json:"schema"`
	Settings CollectionSettings `json:"settings"`
}

type UpdateCollectionInput struct {
	Label    string             `json:"label"`
	Schema   CollectionSchema   `json:"schema"`
	Settings CollectionSettings `json:"settings"`
}

type UserCollectionViewGeneralPreference struct {
	PrimaryField  string `json:"primary_field,omitempty"`
	PreferredView string `json:"preferred_view,omitempty"`
}

type UserCollectionViewPreference struct {
	UserID         string                              `json:"-"`
	CollectionID   string                              `json:"-"`
	General        UserCollectionViewGeneralPreference `json:"general,omitempty"`
	Table          CollectionTableViewSettings         `json:"table,omitempty"`
	List           CollectionLayoutViewSettings        `json:"list,omitempty"`
	Grid           CollectionLayoutViewSettings        `json:"grid,omitempty"`
	Kanban         CollectionKanbanViewSettings        `json:"kanban,omitempty"`
	Calendar       CollectionCalendarViewSettings      `json:"calendar,omitempty"`
	VisibleColumns []string                            `json:"visible_columns,omitempty"`
	PreferredView  string                              `json:"preferred_view,omitempty"`
	UpdatedAt      time.Time                           `json:"updated_at"`
}

type UpdateUserCollectionViewPreferenceInput struct {
	General        UserCollectionViewGeneralPreference `json:"general,omitempty"`
	Table          CollectionTableViewSettings         `json:"table,omitempty"`
	List           CollectionLayoutViewSettings        `json:"list,omitempty"`
	Grid           CollectionLayoutViewSettings        `json:"grid,omitempty"`
	Kanban         CollectionKanbanViewSettings        `json:"kanban,omitempty"`
	Calendar       CollectionCalendarViewSettings      `json:"calendar,omitempty"`
	VisibleColumns []string                            `json:"visible_columns,omitempty"`
	PreferredView  string                              `json:"preferred_view,omitempty"`
	UpdatedAt      time.Time                           `json:"updated_at,omitempty"`
}
