package content

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"dhi/internal/assets"
	"dhi/internal/blocks"
	"dhi/internal/collaboration"
	"dhi/internal/document"
	"dhi/internal/extensionspec"
	"dhi/internal/permissions"
	"dhi/internal/schema"
)

var ErrNotFound = errors.New("not found")
var ErrInvalid = errors.New("invalid entry")
var ErrForbidden = errors.New("forbidden")
var ErrConflict = errors.New("conflict")

type Service struct {
	db          *sql.DB
	assets      *assets.Service
	collab      *collaboration.Service
	permissions *permissions.Service
	extensions  ExtensionProvider
}

type ExtensionProvider interface {
	EnabledFieldTypes(ctx context.Context, spaceSlug string) ([]extensionspec.FieldType, error)
	EnabledBlockTypes(ctx context.Context, spaceSlug string) ([]extensionspec.BlockType, error)
}

type Entry struct {
	ID                 string                            `json:"id"`
	SpaceID            string                            `json:"space_id"`
	CollectionID       string                            `json:"collection_id"`
	Collection         string                            `json:"collection"`
	TranslationKey     string                            `json:"translation_key"`
	Data               map[string]any                    `json:"data"`
	Status             string                            `json:"status"`
	Locale             string                            `json:"locale"`
	DefaultLocale      string                            `json:"default_locale,omitempty"`
	Translations       []TranslationInfo                 `json:"translations,omitempty"`
	MissingLocales     []string                          `json:"missing_locales,omitempty"`
	Slug               string                            `json:"slug,omitempty"`
	CreatedBy          string                            `json:"created_by"`
	UpdatedBy          string                            `json:"updated_by"`
	CurrentVersion     int                               `json:"current_version"`
	CommentMode        string                            `json:"comment_mode"`
	ScheduledAt        *time.Time                        `json:"scheduled_at,omitempty"`
	PublishedAt        *time.Time                        `json:"published_at,omitempty"`
	ContributionState  *EntryContributionState           `json:"contribution_state,omitempty"`
	ReviewState        *EntryReviewState                 `json:"review_state,omitempty"`
	WorkflowGovernance *EntryWorkflowGovernance          `json:"workflow_governance,omitempty"`
	EditingState       *EntryEditingState                `json:"editing_state,omitempty"`
	DocumentCollab     *EntryDocumentCollab              `json:"document_collaboration,omitempty"`
	CreatedAt          time.Time                         `json:"created_at"`
	UpdatedAt          time.Time                         `json:"updated_at"`
	Rendered           map[string]string                 `json:"rendered,omitempty"`
	PlainText          map[string]string                 `json:"plain_text,omitempty"`
	RelationDisplay    map[string][]EntryRelationDisplay `json:"relation_display,omitempty"`
}

type EntryRelationDisplay struct {
	EntryID string `json:"entry_id"`
	Label   string `json:"label"`
	Slug    string `json:"slug,omitempty"`
	Status  string `json:"status,omitempty"`
	Missing bool   `json:"missing,omitempty"`
}

type EntryDocumentCollab struct {
	Enabled             bool                         `json:"enabled"`
	RealtimeEnabled     bool                         `json:"realtime_enabled"`
	PresenceEnabled     bool                         `json:"presence_enabled"`
	CrdtEnabled         bool                         `json:"crdt_enabled,omitempty"`
	FallbackAvailable   bool                         `json:"fallback_available,omitempty"`
	Transport           string                       `json:"transport,omitempty"`
	RuntimeStatus       string                       `json:"runtime_status,omitempty"`
	SupportedModes      []string                     `json:"supported_modes,omitempty"`
	DocumentFields      []EntryDocumentCollabField   `json:"document_fields,omitempty"`
	ActiveSessionCount  int                          `json:"active_session_count"`
	SharedSessionCount  int                          `json:"shared_session_count"`
	PersistedStateCount int                          `json:"persisted_state_count"`
	DivergedFieldCount  int                          `json:"diverged_field_count"`
	HealthyFieldCount   int                          `json:"healthy_field_count"`
	PendingFieldCount   int                          `json:"pending_field_count"`
	StaleFieldCount     int                          `json:"stale_field_count"`
	DegradedFieldCount  int                          `json:"degraded_field_count"`
	FieldSessions       []EntryDocumentCollabSession `json:"field_sessions,omitempty"`
	FieldStates         []EntryDocumentCollabState   `json:"field_states,omitempty"`
}

type EntryDocumentCollabField struct {
	FieldName               string     `json:"field_name"`
	SessionKey              string     `json:"session_key"`
	Localizable             bool       `json:"localizable"`
	Locale                  string     `json:"locale,omitempty"`
	HasActiveSession        bool       `json:"has_active_session,omitempty"`
	ParticipantCount        int        `json:"participant_count,omitempty"`
	LastActivityAt          *time.Time `json:"last_activity_at,omitempty"`
	CheckpointLastSeq       int64      `json:"checkpoint_last_seq,omitempty"`
	CheckpointUpdatedAt     *time.Time `json:"checkpoint_updated_at,omitempty"`
	HealthStatus            string     `json:"health_status,omitempty"`
	HealthMessage           string     `json:"health_message,omitempty"`
	PersistedStateVersion   int        `json:"persisted_state_version,omitempty"`
	PersistedStateUpdatedAt *time.Time `json:"persisted_state_updated_at,omitempty"`
	RecoveryAvailable       bool       `json:"recovery_available,omitempty"`
	RecoveryRecommended     bool       `json:"recovery_recommended,omitempty"`
	RecoveryMessage         string     `json:"recovery_message,omitempty"`
}

type EntryDocumentCollabSession struct {
	Key              string    `json:"key"`
	FieldName        string    `json:"field_name"`
	Locale           string    `json:"locale,omitempty"`
	Workspace        string    `json:"workspace,omitempty"`
	ActivityKind     string    `json:"activity_kind,omitempty"`
	Shared           bool      `json:"shared"`
	ParticipantCount int       `json:"participant_count"`
	LastSeen         time.Time `json:"last_seen"`
}

type EntryDocumentCollabState struct {
	Key               string    `json:"key"`
	FieldName         string    `json:"field_name"`
	Locale            string    `json:"locale,omitempty"`
	Shared            bool      `json:"shared"`
	Version           int       `json:"version"`
	UpdatedBy         string    `json:"updated_by,omitempty"`
	UpdatedByName     string    `json:"updated_by_name,omitempty"`
	UpdatedAt         time.Time `json:"updated_at"`
	DivergedFromEntry bool      `json:"diverged_from_entry"`
}

type EntryVersion struct {
	ID             string         `json:"id"`
	EntryID        string         `json:"entry_id"`
	Version        int            `json:"version"`
	TranslationKey string         `json:"translation_key"`
	Data           map[string]any `json:"data"`
	Status         string         `json:"status"`
	Locale         string         `json:"locale"`
	Slug           string         `json:"slug,omitempty"`
	CommentMode    string         `json:"comment_mode"`
	ScheduledAt    *time.Time     `json:"scheduled_at,omitempty"`
	PublishedAt    *time.Time     `json:"published_at,omitempty"`
	CreatedBy      string         `json:"created_by"`
	CreatedAt      time.Time      `json:"created_at"`
}

type EntryDiff struct {
	LeftVersion  int               `json:"left_version"`
	RightVersion int               `json:"right_version"`
	Added        map[string]any    `json:"added"`
	Removed      map[string]any    `json:"removed"`
	Modified     map[string][2]any `json:"modified"`
	Status       [2]string         `json:"status,omitempty"`
	Locale       [2]string         `json:"locale,omitempty"`
	Slug         [2]string         `json:"slug,omitempty"`
	CommentMode  [2]string         `json:"comment_mode,omitempty"`
	ScheduledAt  [2]*time.Time     `json:"scheduled_at,omitempty"`
	PublishedAt  [2]*time.Time     `json:"published_at,omitempty"`
}

type ListResult struct {
	Entries          []Entry             `json:"entries"`
	Total            int                 `json:"total"`
	Page             int                 `json:"page"`
	Limit            int                 `json:"limit"`
	ActiveLocale     string              `json:"active_locale,omitempty"`
	DefaultLocale    string              `json:"default_locale,omitempty"`
	AvailableLocales []schema.LocaleInfo `json:"available_locales,omitempty"`
}

type CollectionContext struct {
	Space      schema.Space
	Collection schema.Collection
}

type PutEntryInput struct {
	Data            map[string]any `json:"data"`
	Status          string         `json:"status"`
	Locale          string         `json:"locale"`
	TranslationKey  string         `json:"translation_key"`
	CommentMode     string         `json:"comment_mode"`
	ScheduledAt     *time.Time     `json:"scheduled_at"`
	ExpectedVersion *int           `json:"expected_version,omitempty"`
}

type PatchEntryInput struct {
	Data            map[string]any `json:"data"`
	Status          *string        `json:"status"`
	Locale          *string        `json:"locale"`
	CommentMode     *string        `json:"comment_mode"`
	ScheduledAt     *time.Time     `json:"scheduled_at"`
	ScheduledAtSet  bool           `json:"-"`
	ExpectedVersion *int           `json:"expected_version,omitempty"`
}

type TranslationInfo struct {
	EntryID string `json:"entry_id"`
	Locale  string `json:"locale"`
	Status  string `json:"status"`
	Slug    string `json:"slug,omitempty"`
}

type ContributionMergeSummary struct {
	Mode            string   `json:"mode,omitempty"`
	FieldNames      []string `json:"field_names,omitempty"`
	BaselineKind    string   `json:"baseline_kind,omitempty"`
	BaselineVersion int      `json:"baseline_version,omitempty"`
}

type WorkflowAgingSummary struct {
	Kind        string     `json:"kind"`
	Status      string     `json:"status"`
	AgeHours    int        `json:"age_hours"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	DueAt       *time.Time `json:"due_at,omitempty"`
	EscalatesAt *time.Time `json:"escalates_at,omitempty"`
	Message     string     `json:"message,omitempty"`
}

type EntryWorkflowGovernance struct {
	HighestStatus     string                `json:"highest_status"`
	NeedsAttention    bool                  `json:"needs_attention"`
	ReviewAging       *WorkflowAgingSummary `json:"review_aging,omitempty"`
	ContributionAging *WorkflowAgingSummary `json:"contribution_aging,omitempty"`
}

type CreateTranslationInput struct {
	SourceEntryID string `json:"source_entry_id"`
	Locale        string `json:"locale"`
	Status        string `json:"status"`
}

type ScheduleEntryInput struct {
	ScheduledAt     time.Time `json:"scheduled_at"`
	ExpectedVersion *int      `json:"expected_version,omitempty"`
}

type VersionConflictError struct {
	ExpectedVersion int       `json:"expected_version"`
	CurrentVersion  int       `json:"current_version"`
	UpdatedBy       string    `json:"updated_by"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (e *VersionConflictError) Error() string {
	return "entry changed on the server"
}

func (e *VersionConflictError) Is(target error) bool {
	return target == ErrConflict
}

func NewService(db *sql.DB, assetService *assets.Service, permissionsService *permissions.Service, collaborationService *collaboration.Service, providers ...ExtensionProvider) *Service {
	var provider ExtensionProvider
	if len(providers) > 0 {
		provider = providers[0]
	}
	return &Service{db: db, assets: assetService, collab: collaborationService, permissions: permissionsService, extensions: provider}
}

func normalizeEntryCommentMode(value string) (string, error) {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "", "inherit":
		return "inherit", nil
	case "disabled":
		return "disabled", nil
	case "open":
		return "open", nil
	case "closed":
		return "closed", nil
	default:
		return "", fmt.Errorf("%w: comment mode must be inherit, disabled, open, or closed", ErrInvalid)
	}
}

func (s *Service) allowedBlockTypes(ctx context.Context, spaceSlug string, collection schema.Collection, field schema.FieldDefinition) ([]string, error) {
	if len(field.AllowedBlocks) > 0 {
		return field.AllowedBlocks, nil
	}
	if len(collection.Settings.Editor.NodeWhitelist) > 0 {
		return collection.Settings.Editor.NodeWhitelist, nil
	}
	allowed := blocks.BuiltinSupportedTypes()
	if s.extensions == nil {
		return allowed, nil
	}
	definitions, err := s.extensions.EnabledBlockTypes(ctx, spaceSlug)
	if err != nil {
		return nil, err
	}
	for _, definition := range definitions {
		key := strings.TrimSpace(strings.ToLower(definition.Key))
		if key != "" {
			allowed = append(allowed, key)
		}
	}
	return allowed, nil
}

func (s *Service) enabledExtensionFieldDefinitions(ctx context.Context, spaceSlug string) (map[string]extensionspec.FieldType, error) {
	if s.extensions == nil {
		return nil, nil
	}
	definitions, err := s.extensions.EnabledFieldTypes(ctx, spaceSlug)
	if err != nil {
		return nil, err
	}
	out := make(map[string]extensionspec.FieldType, len(definitions))
	for _, definition := range definitions {
		key := strings.TrimSpace(strings.ToLower(definition.Key))
		if key == "" {
			continue
		}
		out[key] = definition
	}
	return out, nil
}

func (s *Service) CreateEntry(ctx context.Context, userID, spaceSlug, collectionName string, input PutEntryInput, role string) (Entry, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return Entry{}, err
	}
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	canCreateDirect := s.collectionActionAllowed(roleDef, cc.Collection.Name, "create")
	canSubmitContribution := contributionSubmissionAllowed(cc.Collection, roleDef)
	if !canCreateDirect && !canSubmitContribution {
		return Entry{}, ErrForbidden
	}

	validatedData, relations, slug, locale, status, scheduledAt, err := s.validateEntryData(ctx, cc, input.Data, input.Locale, input.Status, input.ScheduledAt, roleDef, "")
	if err != nil {
		return Entry{}, err
	}
	translationKey := strings.TrimSpace(input.TranslationKey)
	if translationKey == "" {
		translationKey, err = randomID("trk")
		if err != nil {
			return Entry{}, err
		}
	}
	if err := s.requireTranslationCompletionState(ctx, cc, "", translationKey, locale, status); err != nil {
		return Entry{}, err
	}
	baseEntry, err := s.resolveBaseEntry(ctx, cc, Entry{TranslationKey: translationKey, Locale: locale})
	if err != nil {
		return Entry{}, err
	}
	validatedData, err = s.applyLocalizationRules(ctx, cc, Entry{
		TranslationKey: translationKey,
		Locale:         locale,
	}, baseEntry, validatedData)
	if err != nil {
		return Entry{}, err
	}

	entryID, err := randomID("ent")
	if err != nil {
		return Entry{}, err
	}
	now := time.Now().UTC()
	entry := Entry{
		ID:             entryID,
		SpaceID:        cc.Space.ID,
		CollectionID:   cc.Collection.ID,
		Collection:     cc.Collection.Name,
		TranslationKey: translationKey,
		Data:           validatedData,
		Status:         status,
		Locale:         locale,
		Slug:           slug,
		CreatedBy:      userID,
		UpdatedBy:      userID,
		CurrentVersion: 1,
		ScheduledAt:    scheduledAt,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	entry.CommentMode, err = normalizeEntryCommentMode(input.CommentMode)
	if err != nil {
		return Entry{}, err
	}

	if status == "published" {
		entry.PublishedAt = &now
	}

	initialContributionState := ""
	if contributionMode(cc.Collection) != "closed" && !roleDef.Capabilities.ManageContributions {
		initialContributionState = "proposed"
	}

	if err := s.persistEntry(ctx, cc.Collection, roleDef, entry, relations, versioningMode(cc.Collection), initialContributionState); err != nil {
		return Entry{}, err
	}

	entry, err = s.decorateEntryLocalization(ctx, cc, entry)
	if err != nil {
		return Entry{}, err
	}
	entryBatch := []Entry{entry}
	if err := s.attachEntryStateBundle(ctx, userID, cc.Collection, entryBatch); err != nil {
		return Entry{}, err
	}
	entry = entryBatch[0]
	return entry, nil
}

func (s *Service) CreatePublicEntry(ctx context.Context, actorID, spaceSlug, collectionName string, input PutEntryInput) (Entry, error) {
	cc, err := s.loadPublicCollectionContext(ctx, spaceSlug, collectionName)
	if err != nil {
		return Entry{}, err
	}

	validatedData, relations, slug, locale, status, scheduledAt, err := s.validateEntryData(ctx, cc, input.Data, input.Locale, input.Status, input.ScheduledAt, permissions.RoleDefinition{}, "")
	if err != nil {
		return Entry{}, err
	}
	translationKey := strings.TrimSpace(input.TranslationKey)
	if translationKey == "" {
		translationKey, err = randomID("trk")
		if err != nil {
			return Entry{}, err
		}
	}
	if err := s.requireTranslationCompletionState(ctx, cc, "", translationKey, locale, status); err != nil {
		return Entry{}, err
	}

	entryID, err := randomID("ent")
	if err != nil {
		return Entry{}, err
	}
	now := time.Now().UTC()
	entry := Entry{
		ID:             entryID,
		SpaceID:        cc.Space.ID,
		CollectionID:   cc.Collection.ID,
		Collection:     cc.Collection.Name,
		TranslationKey: translationKey,
		Data:           validatedData,
		Status:         status,
		Locale:         locale,
		Slug:           slug,
		CreatedBy:      actorID,
		UpdatedBy:      actorID,
		CurrentVersion: 1,
		ScheduledAt:    scheduledAt,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	entry.CommentMode, err = normalizeEntryCommentMode(input.CommentMode)
	if err != nil {
		return Entry{}, err
	}
	if status == "published" {
		entry.PublishedAt = &now
	}
	initialContributionState := ""
	if contributionMode(cc.Collection) != "closed" {
		initialContributionState = "proposed"
	}
	if err := s.persistEntry(ctx, cc.Collection, permissions.RoleDefinition{}, entry, relations, versioningMode(cc.Collection), initialContributionState); err != nil {
		return Entry{}, err
	}
	entry, err = s.decorateEntryLocalization(ctx, cc, entry)
	if err != nil {
		return Entry{}, err
	}
	entryBatch := []Entry{entry}
	if err := s.attachEntryStateBundle(ctx, actorID, cc.Collection, entryBatch); err != nil {
		return Entry{}, err
	}
	return entryBatch[0], nil
}

func (s *Service) GetEntry(ctx context.Context, userID, spaceSlug, collectionName, entryID, role string) (Entry, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return Entry{}, err
	}

	row := s.db.QueryRowContext(ctx, `
SELECT e.id, e.space_id, e.collection_id, e.translation_key, e.data, e.status, e.locale, COALESCE(e.slug, ''), e.created_by, e.updated_by, e.published_at, e.created_at, e.updated_at, e.current_version, e.scheduled_at, COALESCE(e.comment_mode, 'inherit')
FROM entries e
WHERE e.id = $1 AND e.space_id = $2 AND e.collection_id = $3;
`, entryID, cc.Space.ID, cc.Collection.ID)

	entry, err := scanEntry(row, cc.Collection.Name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Entry{}, ErrNotFound
		}
		return Entry{}, err
	}
	entry, err = s.decorateEntryLocalization(ctx, cc, entry)
	if err != nil {
		return Entry{}, err
	}
	entryBatch := []Entry{entry}
	if err := s.attachEntryStateBundle(ctx, userID, cc.Collection, entryBatch); err != nil {
		return Entry{}, err
	}
	entry = entryBatch[0]
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	if !s.collectionActionAllowed(roleDef, cc.Collection.Name, "read") {
		return Entry{}, ErrForbidden
	}
	return s.filterEntryForRole(cc, entry, roleDef), nil
}

func (s *Service) UpdateEntry(ctx context.Context, userID, spaceSlug, collectionName, entryID string, input PutEntryInput, role string) (Entry, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return Entry{}, err
	}

	existing, err := s.GetEntry(ctx, userID, spaceSlug, collectionName, entryID, "")
	if err != nil {
		return Entry{}, err
	}
	if input.ExpectedVersion != nil && *input.ExpectedVersion != existing.CurrentVersion {
		return Entry{}, &VersionConflictError{
			ExpectedVersion: *input.ExpectedVersion,
			CurrentVersion:  existing.CurrentVersion,
			UpdatedBy:       existing.UpdatedBy,
			UpdatedAt:       existing.UpdatedAt,
		}
	}
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	if !s.collectionActionAllowed(roleDef, cc.Collection.Name, "update") {
		contributionState, stateErr := s.entryContributionState(ctx, cc.Collection, existing)
		if stateErr != nil {
			return Entry{}, stateErr
		}
		if !contributionEditableBySubmitter(cc.Collection, roleDef, userID, existing, contributionState) {
			return Entry{}, ErrForbidden
		}
	}

	validatedData, relations, slug, locale, status, scheduledAt, err := s.validateEntryData(ctx, cc, input.Data, input.Locale, input.Status, input.ScheduledAt, roleDef, existing.ID)
	if err != nil {
		return Entry{}, err
	}
	if err := s.requireTranslationCompletionState(ctx, cc, existing.ID, existing.TranslationKey, locale, status); err != nil {
		return Entry{}, err
	}

	baseEntry, err := s.resolveBaseEntry(ctx, cc, existing)
	if err != nil {
		return Entry{}, err
	}
	validatedData, err = s.applyLocalizationRules(ctx, cc, existing, baseEntry, validatedData)
	if err != nil {
		return Entry{}, err
	}

	previous := existing
	existing.Data = validatedData
	existing.Status = status
	existing.Locale = locale
	existing.CommentMode, err = normalizeEntryCommentMode(input.CommentMode)
	if err != nil {
		return Entry{}, err
	}
	existing.Slug = slug
	existing.UpdatedBy = userID
	existing.UpdatedAt = time.Now().UTC()
	existing.ScheduledAt = scheduledAt
	if status == "published" && existing.PublishedAt == nil {
		existing.PublishedAt = &existing.UpdatedAt
	}
	if status != "published" {
		existing.PublishedAt = nil
	}
	existing.CurrentVersion++
	if strings.TrimSpace(strings.ToLower(cc.Collection.Settings.Editor.ReviewPolicy)) == "required" &&
		reviewStateResetsForEntryChange(previous, existing) &&
		(existing.Status == "published" || existing.Status == "scheduled") {
		return Entry{}, &ReviewStateConflictError{CurrentStatus: "drafting"}
	}

	nextContributionState := ""
	if contributionMode(cc.Collection) != "closed" && !roleDef.Capabilities.ManageContributions {
		nextContributionState = "proposed"
	}

	if err := s.updateEntry(ctx, cc.Collection, roleDef, previous, existing, relations, versioningMode(cc.Collection), nextContributionState); err != nil {
		return Entry{}, err
	}

	if err := s.syncSharedFieldsAcrossTranslations(ctx, cc, existing); err != nil {
		return Entry{}, err
	}

	existing, err = s.decorateEntryLocalization(ctx, cc, existing)
	if err != nil {
		return Entry{}, err
	}
	entryBatch := []Entry{existing}
	if err := s.attachEntryStateBundle(ctx, userID, cc.Collection, entryBatch); err != nil {
		return Entry{}, err
	}
	existing = entryBatch[0]
	return s.filterEntryForRole(cc, existing, roleDef), nil
}

func (s *Service) PatchEntry(ctx context.Context, userID, spaceSlug, collectionName, entryID string, input PatchEntryInput, role string) (Entry, error) {
	existing, err := s.GetEntry(ctx, userID, spaceSlug, collectionName, entryID, "")
	if err != nil {
		return Entry{}, err
	}

	nextData := copyMap(existing.Data)
	for key, value := range input.Data {
		nextData[key] = value
	}

	nextStatus := existing.Status
	if input.Status != nil {
		nextStatus = strings.TrimSpace(*input.Status)
	}
	nextLocale := existing.Locale
	if input.Locale != nil {
		nextLocale = strings.TrimSpace(*input.Locale)
	}
	nextCommentMode := existing.CommentMode
	if input.CommentMode != nil {
		nextCommentMode = strings.TrimSpace(*input.CommentMode)
	}

	nextScheduledAt := existing.ScheduledAt
	if input.ScheduledAtSet {
		nextScheduledAt = input.ScheduledAt
	}

	return s.UpdateEntry(ctx, userID, spaceSlug, collectionName, entryID, PutEntryInput{
		Data:            nextData,
		Status:          nextStatus,
		Locale:          nextLocale,
		CommentMode:     nextCommentMode,
		ScheduledAt:     nextScheduledAt,
		ExpectedVersion: input.ExpectedVersion,
	}, role)
}

func (s *Service) DeleteEntry(ctx context.Context, userID, spaceSlug, collectionName, entryID string) error {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return err
	}

	result, err := s.db.ExecContext(ctx, `
DELETE FROM entries
WHERE id = $1 AND space_id = $2 AND collection_id = $3;
`, entryID, cc.Space.ID, cc.Collection.ID)
	if err != nil {
		return fmt.Errorf("delete entry: %w", err)
	}

	if affected, _ := result.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) ListEntries(ctx context.Context, userID, spaceSlug, collectionName string, query url.Values, role string) (ListResult, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return ListResult{}, err
	}
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	if !s.collectionActionAllowed(roleDef, cc.Collection.Name, "read") {
		return ListResult{}, ErrForbidden
	}

	page := max(1, parseInt(query.Get("page"), 1))
	limit := min(100, max(1, parseInt(query.Get("limit"), 20)))
	offset := (page - 1) * limit

	conditions := []string{"space_id = $1", "collection_id = $2"}
	args := []any{cc.Space.ID, cc.Collection.ID}

	if status := strings.TrimSpace(query.Get("status")); status != "" {
		args = append(args, status)
		conditions = append(conditions, fmt.Sprintf("status = $%d", len(args)))
	}
	if reviewState := strings.TrimSpace(strings.ToLower(query.Get("review_state"))); reviewState != "" && reviewState != "all" {
		if _, err := normalizeReviewStateStatus(reviewState); err == nil {
			args = append(args, reviewState)
			conditions = append(conditions, fmt.Sprintf("%s = $%d", reviewStateStatusExpression("entries"), len(args)))
		}
	}
	if contributionState := strings.TrimSpace(strings.ToLower(query.Get("contribution_state"))); contributionState != "" && contributionState != "all" && contributionMode(cc.Collection) != "closed" {
		if _, err := normalizeContributionStateStatus(contributionState); err == nil {
			args = append(args, contributionState)
			conditions = append(conditions, fmt.Sprintf("%s = $%d", contributionStateExpression("entries", cc.Collection), len(args)))
		}
	}
	if reviewAssignee := strings.TrimSpace(query.Get("review_assignee")); reviewAssignee != "" && reviewAssignee != "all" {
		targetUserID := reviewAssignee
		if strings.EqualFold(reviewAssignee, "me") {
			targetUserID = userID
		}
		args = append(args, targetUserID)
		conditions = append(conditions, fmt.Sprintf(`EXISTS (
SELECT 1 FROM entry_review_assignees era
WHERE era.entry_id = entries.id AND era.user_id = $%d
)`, len(args)))
	}
	if reviewQueue := strings.TrimSpace(strings.ToLower(query.Get("review_queue"))); reviewQueue != "" && reviewQueue != "all" {
		switch reviewQueue {
		case "needs_my_approval":
			args = append(args, "in_review")
			conditions = append(conditions, fmt.Sprintf("%s = $%d", reviewStateStatusExpression("entries"), len(args)))
			if !roleDef.Capabilities.ApproveEntries {
				conditions = append(conditions, "1 = 0")
				break
			}
			args = append(args, userID)
			conditions = append(conditions, fmt.Sprintf(`NOT EXISTS (
SELECT 1 FROM entry_review_approvals era
WHERE era.entry_id = entries.id AND era.user_id = $%d
)`, len(args)))
			if selfApprovalPolicy(cc.Collection) == "disallow" {
				args = append(args, userID)
				conditions = append(conditions, fmt.Sprintf("updated_by <> $%d", len(args)))
			}
			if reviewAssignmentPolicy(cc.Collection) == "required" {
				args = append(args, userID)
				conditions = append(conditions, fmt.Sprintf(`EXISTS (
SELECT 1 FROM entry_review_assignees era
WHERE era.entry_id = entries.id AND era.user_id = $%d
)`, len(args)))
			}
		case "requested_by_me":
			args = append(args, "in_review")
			conditions = append(conditions, fmt.Sprintf("%s = $%d", reviewStateStatusExpression("entries"), len(args)))
			if !roleDef.Capabilities.ReviewEntries {
				conditions = append(conditions, "1 = 0")
				break
			}
			args = append(args, userID)
			conditions = append(conditions, fmt.Sprintf(`EXISTS (
SELECT 1 FROM entry_review_states ers
WHERE ers.entry_id = entries.id AND ers.requested_by = $%d
)`, len(args)))
		case "awaiting_other_approvals":
			args = append(args, "in_review")
			conditions = append(conditions, fmt.Sprintf("%s = $%d", reviewStateStatusExpression("entries"), len(args)))
			if !roleDef.Capabilities.ApproveEntries {
				conditions = append(conditions, "1 = 0")
				break
			}
			args = append(args, userID)
			conditions = append(conditions, fmt.Sprintf(`EXISTS (
SELECT 1 FROM entry_review_approvals era
WHERE era.entry_id = entries.id AND era.user_id = $%d
)`, len(args)))
		case "blocked_by_open_threads":
			args = append(args, "in_review")
			conditions = append(conditions, fmt.Sprintf("%s = $%d", reviewStateStatusExpression("entries"), len(args)))
			if !roleDef.Capabilities.ReviewEntries && !roleDef.Capabilities.ApproveEntries {
				conditions = append(conditions, "1 = 0")
				break
			}
			conditions = append(conditions, `EXISTS (
SELECT 1 FROM review_threads rt
WHERE rt.entry_id = entries.id AND rt.status = 'open'
)`)
		case "pending_suggestions":
			if !roleDef.Capabilities.ReviewEntries && !roleDef.Capabilities.ApproveEntries && !s.collectionActionAllowed(roleDef, cc.Collection.Name, "update") {
				conditions = append(conditions, "1 = 0")
				break
			}
			conditions = append(conditions, `EXISTS (
SELECT 1 FROM review_threads rt
WHERE rt.entry_id = entries.id
  AND rt.status = 'open'
  AND COALESCE(rt.suggested_text, '') <> ''
  AND rt.suggestion_applied_at IS NULL
)`)
		case "applied_suggestions":
			if !roleDef.Capabilities.ReviewEntries && !roleDef.Capabilities.ApproveEntries && !s.collectionActionAllowed(roleDef, cc.Collection.Name, "update") {
				conditions = append(conditions, "1 = 0")
				break
			}
			conditions = append(conditions, `EXISTS (
SELECT 1 FROM review_threads rt
WHERE rt.entry_id = entries.id
  AND rt.status = 'open'
  AND COALESCE(rt.suggested_text, '') <> ''
  AND rt.suggestion_applied_at IS NOT NULL
)`)
		case "needs_my_changes":
			args = append(args, "changes_requested")
			conditions = append(conditions, fmt.Sprintf("%s = $%d", reviewStateStatusExpression("entries"), len(args)))
			if !s.collectionActionAllowed(roleDef, cc.Collection.Name, "update") {
				conditions = append(conditions, "1 = 0")
				break
			}
			args = append(args, userID)
			conditions = append(conditions, fmt.Sprintf("(created_by = $%d OR updated_by = $%d)", len(args), len(args)))
		case "ready_to_publish":
			if !roleDef.Capabilities.PublishEntries && !roleDef.Capabilities.ScheduleEntries {
				conditions = append(conditions, "1 = 0")
				break
			}
			if strings.EqualFold(cc.Collection.Settings.Editor.ReviewPolicy, "required") {
				args = append(args, "approved")
				conditions = append(conditions, fmt.Sprintf("%s = $%d", reviewStateStatusExpression("entries"), len(args)))
				conditions = append(conditions, `NOT EXISTS (
SELECT 1 FROM review_threads rt
WHERE rt.entry_id = entries.id AND rt.status = 'open'
)`)
			}
			if contributionMode(cc.Collection) != "closed" {
				args = append(args, "accepted")
				conditions = append(conditions, fmt.Sprintf("%s = $%d", contributionStateExpression("entries", cc.Collection), len(args)))
			}
			applyTranslationCompletionPolicyFilter(cc.Collection, localizationConfig(cc.Space), &conditions, &args)
			conditions = append(conditions, `status NOT IN ('published', 'scheduled')`)
		case "overdue_review", "escalated_review":
			if !roleDef.Capabilities.ReviewEntries && !roleDef.Capabilities.ApproveEntries && !s.collectionActionAllowed(roleDef, cc.Collection.Name, "update") {
				conditions = append(conditions, "1 = 0")
				break
			}
			applyWorkflowGovernanceReviewQueueFilter(cc.Collection, reviewQueue, &conditions, &args)
		}
	}
	if contributionQueue := strings.TrimSpace(strings.ToLower(query.Get("contribution_queue"))); contributionQueue != "" && contributionQueue != "all" && contributionMode(cc.Collection) != "closed" {
		switch contributionQueue {
		case "needs_triage":
			if !roleDef.Capabilities.ManageContributions {
				conditions = append(conditions, "1 = 0")
				break
			}
			args = append(args, "proposed")
			conditions = append(conditions, fmt.Sprintf("%s = $%d", contributionStateExpression("entries", cc.Collection), len(args)))
		case "submitted_by_me":
			if !roleDef.Capabilities.SubmitContributions && !roleDef.Capabilities.ManageContributions {
				conditions = append(conditions, "1 = 0")
				break
			}
			args = append(args, userID)
			conditions = append(conditions, fmt.Sprintf(`EXISTS (
SELECT 1 FROM entry_contribution_states ecs
WHERE ecs.entry_id = entries.id AND ecs.submitted_by = $%d
)`, len(args)))
		case "rejected_for_me":
			if !roleDef.Capabilities.SubmitContributions && !roleDef.Capabilities.ManageContributions {
				conditions = append(conditions, "1 = 0")
				break
			}
			args = append(args, "rejected")
			conditions = append(conditions, fmt.Sprintf("%s = $%d", contributionStateExpression("entries", cc.Collection), len(args)))
			args = append(args, userID)
			conditions = append(conditions, fmt.Sprintf(`EXISTS (
SELECT 1 FROM entry_contribution_states ecs
WHERE ecs.entry_id = entries.id AND ecs.submitted_by = $%d
)`, len(args)))
		case "stale_triage", "escalated_triage":
			if !roleDef.Capabilities.ManageContributions {
				conditions = append(conditions, "1 = 0")
				break
			}
			applyWorkflowGovernanceContributionQueueFilter(cc.Collection, contributionQueue, &conditions, &args)
		}
	}
	if editingQueue := strings.TrimSpace(strings.ToLower(query.Get("editing_queue"))); editingQueue != "" && editingQueue != "all" {
		applyEditingQueueFilter(editingQueue, userID, &conditions, &args)
	}
	if translationQueue := strings.TrimSpace(strings.ToLower(query.Get("translation_queue"))); translationQueue != "" && translationQueue != "all" && cc.Collection.Schema.Localized {
		applyTranslationQueueFilter(localizationConfig(cc.Space), translationQueue, &conditions, &args)
	}
	activeLocale := ""
	if locale := normalizeLocale(query.Get("locale")); locale != "" {
		args = append(args, locale)
		conditions = append(conditions, fmt.Sprintf("locale = $%d", len(args)))
		activeLocale = locale
	}
	searchParamIndex := 0
	if search := strings.TrimSpace(query.Get("search")); search != "" {
		args = append(args, search)
		searchParamIndex = len(args)
		conditions = append(conditions, fmt.Sprintf("%s @@ websearch_to_tsquery('simple', $%d)", searchVectorForCollectionSQL("", cc.Collection, roleDef), searchParamIndex))
	}

	fieldDefs := collectionFieldMap(cc.Collection.Schema)
	readableFields := readableFieldMap(cc.Collection, roleDef)
	filterFields := parseFilters(query)
	for fieldName, fieldValue := range filterFields {
		field, ok := fieldDefs[fieldName]
		if !ok {
			continue
		}
		if !readableFields[fieldName] {
			continue
		}
		switch field.Type {
		case "text", "date", "relation":
			args = append(args, fieldValue)
			conditions = append(conditions, fmt.Sprintf("data->>'%s' = $%d", fieldName, len(args)))
		case "number":
			if _, err := strconv.ParseFloat(fieldValue, 64); err != nil {
				continue
			}
			args = append(args, fieldValue)
			conditions = append(conditions, fmt.Sprintf("(data->>'%s')::numeric = $%d::numeric", fieldName, len(args)))
		case "boolean":
			if _, err := strconv.ParseBool(fieldValue); err != nil {
				continue
			}
			args = append(args, fieldValue)
			conditions = append(conditions, fmt.Sprintf("(data->>'%s')::boolean = $%d::boolean", fieldName, len(args)))
		}
	}

	whereClause := strings.Join(conditions, " AND ")
	sortClause := buildSortClause(query.Get("sort"), query.Get("order"), fieldDefs, readableFields)
	if searchParamIndex > 0 && strings.TrimSpace(query.Get("sort")) == "" {
		sortClause = fmt.Sprintf("ts_rank(%s, websearch_to_tsquery('simple', $%d)) DESC, updated_at DESC", searchVectorForCollectionSQL("", cc.Collection, roleDef), searchParamIndex)
	}

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM entries WHERE %s;", whereClause)
	var total int
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return ListResult{}, fmt.Errorf("count entries: %w", err)
	}

	args = append(args, limit, offset)
	listQuery := fmt.Sprintf(`
SELECT id, space_id, collection_id, translation_key, data, status, locale, COALESCE(slug, ''), created_by, updated_by, published_at, created_at, updated_at, current_version, scheduled_at, COALESCE(comment_mode, 'inherit')
FROM entries
WHERE %s
ORDER BY %s
LIMIT $%d OFFSET $%d;
`, whereClause, sortClause, len(args)-1, len(args))

	rows, err := s.db.QueryContext(ctx, listQuery, args...)
	if err != nil {
		return ListResult{}, fmt.Errorf("list entries: %w", err)
	}
	defer rows.Close()

	entries := make([]Entry, 0, limit)
	for rows.Next() {
		entry, err := scanEntry(rows, cc.Collection.Name)
		if err != nil {
			return ListResult{}, err
		}
		entry, err = s.decorateEntryLocalization(ctx, cc, entry)
		if err != nil {
			return ListResult{}, err
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return ListResult{}, fmt.Errorf("iterate entries: %w", err)
	}
	if err := s.attachEntryStateBundle(ctx, userID, cc.Collection, entries); err != nil {
		return ListResult{}, err
	}
	if err := s.attachEntryRelationDisplay(ctx, cc.Space.ID, cc.Collection, entries); err != nil {
		return ListResult{}, err
	}

	result := ListResult{
		Entries:          entries,
		Total:            total,
		Page:             page,
		Limit:            limit,
		ActiveLocale:     activeLocale,
		DefaultLocale:    localizationConfig(cc.Space).DefaultLocale,
		AvailableLocales: localizationConfig(cc.Space).Locales,
	}
	for i := range result.Entries {
		result.Entries[i] = s.filterEntryForRole(cc, result.Entries[i], roleDef)
	}
	return result, nil
}

func applyEditingQueueFilter(queue, userID string, conditions *[]string, args *[]any) {
	switch queue {
	case "active":
		*conditions = append(*conditions, `EXISTS (
SELECT 1 FROM entry_leases el
WHERE el.entry_id = entries.id AND el.expires_at > NOW()
)`)
	case "editing_by_me":
		*args = append(*args, userID)
		*conditions = append(*conditions, fmt.Sprintf(`EXISTS (
SELECT 1 FROM entry_leases el
WHERE el.entry_id = entries.id AND el.expires_at > NOW() AND el.user_id = $%d
)`, len(*args)))
	case "locked_by_others":
		*args = append(*args, userID)
		*conditions = append(*conditions, fmt.Sprintf(`EXISTS (
SELECT 1 FROM entry_leases el
WHERE el.entry_id = entries.id AND el.expires_at > NOW() AND el.user_id <> $%d
)`, len(*args)))
	case "shared_drafts":
		*conditions = append(*conditions, `EXISTS (
SELECT 1 FROM document_collaboration_sessions dcs
WHERE dcs.entry_id = entries.id
)`)
	case "recovery_recommended":
		*conditions = append(*conditions, `EXISTS (
SELECT 1
FROM document_collaboration_sessions dcs
LEFT JOIN document_collab_checkpoints dcc
  ON dcc.space_id = dcs.space_id
 AND dcc.collection_name = dcs.collection_name
 AND dcc.entry_id = dcs.entry_id
 AND dcc.session_key = dcs.session_key
WHERE dcs.entry_id = entries.id
  AND dcs.space_id = entries.space_id
  AND (
    dcc.session_key IS NULL
    OR dcs.updated_at > dcc.updated_at
  )
)`)
	}
}

type relationWrite struct {
	FieldName     string
	TargetEntryID string
}

func (s *Service) validateEntryData(ctx context.Context, cc CollectionContext, input map[string]any, locale, status string, scheduledAt *time.Time, role permissions.RoleDefinition, currentEntryID string) (map[string]any, []relationWrite, string, string, string, *time.Time, error) {
	if input == nil {
		input = map[string]any{}
	}
	enabledExtensionFields, err := s.enabledExtensionFieldDefinitions(ctx, cc.Space.Slug)
	if err != nil {
		return nil, nil, "", "", "", nil, fmt.Errorf("%w: load enabled extension field types: %v", ErrInvalid, err)
	}
	validated := make(map[string]any, len(cc.Collection.Schema.Fields))
	relations := make([]relationWrite, 0)
	fieldsByName := collectionFieldMap(cc.Collection.Schema)

	for _, field := range cc.Collection.Schema.Fields {
		value, exists := input[field.Name]
		if exists && !fieldAllowsWrite(field, cc.Collection.Name, role) {
			return nil, nil, "", "", "", nil, fmt.Errorf("%w: field %s is not writable for role %s", ErrInvalid, field.Name, role.Name)
		}
		if !exists {
			if field.Required {
				return nil, nil, "", "", "", nil, fmt.Errorf("%w: missing required field %s", ErrInvalid, field.Name)
			}
			continue
		}

		switch field.Type {
		case "text", "textarea", "email", "url", "slug":
			text, ok := value.(string)
			if !ok {
				return nil, nil, "", "", "", nil, fmt.Errorf("%w: field %s must be text", ErrInvalid, field.Name)
			}
			text = strings.TrimSpace(text)
			if field.Type == "email" && text != "" && !strings.Contains(text, "@") {
				return nil, nil, "", "", "", nil, fmt.Errorf("%w: field %s must be a valid email", ErrInvalid, field.Name)
			}
			if field.Type == "url" && text != "" {
				parsed, err := url.Parse(text)
				if err != nil || (!parsed.IsAbs() && !strings.HasPrefix(text, "/")) {
					return nil, nil, "", "", "", nil, fmt.Errorf("%w: field %s must be a valid url", ErrInvalid, field.Name)
				}
			}
			validated[field.Name] = text
		case "number":
			number, ok := normalizeNumber(value)
			if !ok {
				return nil, nil, "", "", "", nil, fmt.Errorf("%w: field %s must be a number", ErrInvalid, field.Name)
			}
			validated[field.Name] = number
		case "date":
			text, ok := value.(string)
			if !ok || strings.TrimSpace(text) == "" {
				return nil, nil, "", "", "", nil, fmt.Errorf("%w: field %s must be an ISO date string", ErrInvalid, field.Name)
			}
			if _, err := time.Parse("2006-01-02", strings.TrimSpace(text)); err != nil {
				return nil, nil, "", "", "", nil, fmt.Errorf("%w: field %s must be in YYYY-MM-DD format", ErrInvalid, field.Name)
			}
			validated[field.Name] = strings.TrimSpace(text)
		case "datetime":
			text, ok := value.(string)
			if !ok || strings.TrimSpace(text) == "" {
				return nil, nil, "", "", "", nil, fmt.Errorf("%w: field %s must be a datetime string", ErrInvalid, field.Name)
			}
			text = strings.TrimSpace(text)
			if _, err := time.Parse(time.RFC3339, text); err != nil {
				if _, err := time.Parse("2006-01-02T15:04", text); err != nil {
					return nil, nil, "", "", "", nil, fmt.Errorf("%w: field %s must be in RFC3339 or YYYY-MM-DDTHH:MM format", ErrInvalid, field.Name)
				}
			}
			validated[field.Name] = text
		case "boolean":
			boolean, ok := normalizeBool(value)
			if !ok {
				return nil, nil, "", "", "", nil, fmt.Errorf("%w: field %s must be true or false", ErrInvalid, field.Name)
			}
			validated[field.Name] = boolean
		case "select":
			text, ok := value.(string)
			if !ok {
				return nil, nil, "", "", "", nil, fmt.Errorf("%w: field %s must be text", ErrInvalid, field.Name)
			}
			text = strings.TrimSpace(text)
			if text != "" && !containsString(field.Options, text) {
				return nil, nil, "", "", "", nil, fmt.Errorf("%w: field %s must be one of the configured options", ErrInvalid, field.Name)
			}
			validated[field.Name] = text
		case "multiselect":
			values, err := normalizeStringSlice(value)
			if err != nil {
				return nil, nil, "", "", "", nil, fmt.Errorf("%w: field %s must be a list of values", ErrInvalid, field.Name)
			}
			for _, item := range values {
				if !containsString(field.Options, item) {
					return nil, nil, "", "", "", nil, fmt.Errorf("%w: field %s contains an invalid option", ErrInvalid, field.Name)
				}
			}
			validated[field.Name] = values
		case "json":
			validated[field.Name] = value
		case "asset":
			assetID, ok := value.(string)
			if !ok || strings.TrimSpace(assetID) == "" {
				return nil, nil, "", "", "", nil, fmt.Errorf("%w: field %s must be an asset id", ErrInvalid, field.Name)
			}
			assetID = strings.TrimSpace(assetID)
			if s.assets == nil {
				return nil, nil, "", "", "", nil, fmt.Errorf("%w: asset validation is not configured", ErrInvalid)
			}
			if err := s.assets.ValidateAssetReference(ctx, cc.Space.ID, assetID); err != nil {
				return nil, nil, "", "", "", nil, fmt.Errorf("%w: %v", ErrInvalid, err)
			}
			validated[field.Name] = assetID
		case "blocks":
			allowedBlocks, err := s.allowedBlockTypes(ctx, cc.Space.Slug, cc.Collection, field)
			if err != nil {
				return nil, nil, "", "", "", nil, fmt.Errorf("%w: field %s %v", ErrInvalid, field.Name, err)
			}
			rawBlocks, err := blocks.ValidateValue(value, allowedBlocks)
			if err != nil {
				return nil, nil, "", "", "", nil, fmt.Errorf("%w: field %s %v", ErrInvalid, field.Name, err)
			}
			for _, block := range rawBlocks {
				if block.Type != "image" {
					continue
				}
				assetID := strings.TrimSpace(fmt.Sprint(block.Data["asset_id"]))
				if assetID == "" {
					return nil, nil, "", "", "", nil, fmt.Errorf("%w: field %s image block requires an asset id", ErrInvalid, field.Name)
				}
				if s.assets == nil {
					return nil, nil, "", "", "", nil, fmt.Errorf("%w: asset validation is not configured", ErrInvalid)
				}
				if err := s.assets.ValidateAssetReference(ctx, cc.Space.ID, assetID); err != nil {
					return nil, nil, "", "", "", nil, fmt.Errorf("%w: %v", ErrInvalid, err)
				}
			}
			validated[field.Name] = rawBlocks
		case "document":
			allowedBlocks, err := s.allowedBlockTypes(ctx, cc.Space.Slug, cc.Collection, field)
			if err != nil {
				return nil, nil, "", "", "", nil, fmt.Errorf("%w: field %s %v", ErrInvalid, field.Name, err)
			}
			normalizedDocument, rawBlocks, err := document.NormalizeValue(value, allowedBlocks)
			if err != nil {
				return nil, nil, "", "", "", nil, fmt.Errorf("%w: field %s %v", ErrInvalid, field.Name, err)
			}
			for _, block := range rawBlocks {
				if block.Type != "image" {
					continue
				}
				assetID := strings.TrimSpace(fmt.Sprint(block.Data["asset_id"]))
				if assetID == "" {
					return nil, nil, "", "", "", nil, fmt.Errorf("%w: field %s image block requires an asset id", ErrInvalid, field.Name)
				}
				if s.assets == nil {
					return nil, nil, "", "", "", nil, fmt.Errorf("%w: asset validation is not configured", ErrInvalid)
				}
				if err := s.assets.ValidateAssetReference(ctx, cc.Space.ID, assetID); err != nil {
					return nil, nil, "", "", "", nil, fmt.Errorf("%w: %v", ErrInvalid, err)
				}
			}
			validated[field.Name] = normalizedDocument
		case "relation":
			targetIDs, err := normalizeRelationIDs(value, field)
			if err != nil {
				return nil, nil, "", "", "", nil, fmt.Errorf("%w: field %s %v", ErrInvalid, field.Name, err)
			}
			if len(targetIDs) == 0 {
				if field.Required {
					return nil, nil, "", "", "", nil, fmt.Errorf("%w: missing required field %s", ErrInvalid, field.Name)
				}
				continue
			}
			for _, targetID := range targetIDs {
				if err := s.validateRelationTarget(ctx, cc, field, targetID, currentEntryID); err != nil {
					return nil, nil, "", "", "", nil, err
				}
				relations = append(relations, relationWrite{
					FieldName:     field.Name,
					TargetEntryID: targetID,
				})
			}
			if relationAllowsMultiple(field) {
				validated[field.Name] = targetIDs
			} else if len(targetIDs) > 0 {
				validated[field.Name] = targetIDs[0]
			}
		default:
			if definition, ok := enabledExtensionFields[field.Type]; ok {
				normalized, err := s.validateExtensionFieldValue(definition, field, value)
				if err != nil {
					return nil, nil, "", "", "", nil, fmt.Errorf("%w: field %s %v", ErrInvalid, field.Name, err)
				}
				validated[field.Name] = normalized
				continue
			}
			return nil, nil, "", "", "", nil, fmt.Errorf("%w: unsupported field type %s", ErrInvalid, field.Type)
		}
	}

	for key := range input {
		if _, ok := fieldsByName[key]; !ok {
			return nil, nil, "", "", "", nil, fmt.Errorf("%w: unknown field %s", ErrInvalid, key)
		}
	}

	nextLocale, err := resolveLocale(cc, locale)
	if err != nil {
		return nil, nil, "", "", "", nil, err
	}

	nextStatus := strings.TrimSpace(strings.ToLower(status))
	if nextStatus == "" {
		nextStatus = "draft"
	}
	if !isAllowedStatus(cc.Collection, nextStatus) {
		return nil, nil, "", "", "", nil, fmt.Errorf("%w: unsupported status %s", ErrInvalid, nextStatus)
	}

	nextScheduledAt := normalizeScheduledAt(scheduledAt)
	if nextStatus == "scheduled" {
		if nextScheduledAt == nil {
			return nil, nil, "", "", "", nil, fmt.Errorf("%w: scheduled entries require scheduled_at", ErrInvalid)
		}
		if !nextScheduledAt.After(time.Now().UTC()) {
			return nil, nil, "", "", "", nil, fmt.Errorf("%w: scheduled_at must be in the future", ErrInvalid)
		}
	} else {
		nextScheduledAt = nil
	}

	slug := ""
	if rawSlug, ok := validated["slug"].(string); ok {
		slug = slugify(rawSlug)
	} else if rawTitle, ok := validated["title"].(string); ok {
		slug = slugify(rawTitle)
	}

	return validated, relations, slug, nextLocale, nextStatus, nextScheduledAt, nil
}

func (s *Service) validateExtensionFieldValue(definition extensionspec.FieldType, field schema.FieldDefinition, value any) (any, error) {
	switch definition.BaseType {
	case "text", "textarea":
		return strings.TrimSpace(fmt.Sprint(value)), nil
	case "url":
		text := strings.TrimSpace(fmt.Sprint(value))
		if text == "" {
			return "", nil
		}
		parsed, err := url.Parse(text)
		if err != nil || (!parsed.IsAbs() && !strings.HasPrefix(text, "/")) {
			return nil, errors.New("must be a valid url")
		}
		return text, nil
	case "number":
		number, ok := normalizeNumber(value)
		if !ok {
			return nil, errors.New("must be a number")
		}
		if definition.Key == "rating" {
			maxRating := 5.0
			if rawMax, ok := field.Config["max"]; ok {
				if configured, ok := normalizeNumber(rawMax); ok && configured > 0 {
					maxRating = configured
				}
			}
			if number < 0 || number > maxRating {
				return nil, fmt.Errorf("must be between 0 and %.0f", maxRating)
			}
		}
		return number, nil
	case "boolean":
		boolean, ok := normalizeBool(value)
		if !ok {
			return nil, errors.New("must be true or false")
		}
		return boolean, nil
	default:
		return nil, fmt.Errorf("unsupported extension base type %s", definition.BaseType)
	}
}

func resolveLocale(cc CollectionContext, locale string) (string, error) {
	config := localizationConfig(cc.Space)
	requested := normalizeLocale(locale)
	if requested == "" {
		requested = config.DefaultLocale
	}
	if !config.Enabled {
		return config.DefaultLocale, nil
	}
	if !cc.Collection.Schema.Localized {
		if requested != config.DefaultLocale {
			return "", fmt.Errorf("%w: collection %s does not allow locale %s", ErrInvalid, cc.Collection.Name, requested)
		}
		return config.DefaultLocale, nil
	}
	if !localeExists(config, requested) {
		return "", fmt.Errorf("%w: unsupported locale %s", ErrInvalid, requested)
	}
	return requested, nil
}

func localizationConfig(space schema.Space) schema.LocalizationConfig {
	config := space.Site.Localization
	if len(config.Locales) == 0 {
		config = schema.LocalizationConfig{
			Enabled:       false,
			DefaultLocale: "en",
			Locales: []schema.LocaleInfo{
				{Code: "en", Label: "English", Direction: "ltr"},
			},
		}
	}
	if config.DefaultLocale == "" {
		config.DefaultLocale = config.Locales[0].Code
	}
	if !config.Enabled {
		defaultLocale := config.DefaultLocale
		var current schema.LocaleInfo
		for _, locale := range config.Locales {
			if locale.Code == defaultLocale {
				current = locale
				break
			}
		}
		if current.Code == "" {
			current = schema.LocaleInfo{Code: defaultLocale, Label: strings.ToUpper(defaultLocale), Direction: "ltr"}
		}
		config.Locales = []schema.LocaleInfo{current}
	}
	return config
}

func localeExists(config schema.LocalizationConfig, locale string) bool {
	for _, item := range config.Locales {
		if item.Code == locale {
			return true
		}
	}
	return false
}

func normalizeLocale(value string) string {
	value = strings.TrimSpace(strings.ToLower(value))
	value = strings.ReplaceAll(value, "_", "-")
	return value
}

func (s *Service) resolveBaseEntry(ctx context.Context, cc CollectionContext, entry Entry) (Entry, error) {
	if entry.TranslationKey == "" {
		return Entry{}, nil
	}
	config := localizationConfig(cc.Space)
	row := s.db.QueryRowContext(ctx, `
SELECT id, space_id, collection_id, translation_key, data, status, locale, COALESCE(slug, ''), created_by, updated_by, published_at, created_at, updated_at, current_version, scheduled_at, COALESCE(comment_mode, 'inherit')
FROM entries
WHERE space_id = $1 AND collection_id = $2 AND translation_key = $3
ORDER BY CASE WHEN locale = $4 THEN 0 ELSE 1 END, created_at ASC
LIMIT 1;
`, cc.Space.ID, cc.Collection.ID, entry.TranslationKey, config.DefaultLocale)
	base, err := scanEntry(row, cc.Collection.Name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Entry{}, nil
		}
		return Entry{}, fmt.Errorf("load base entry: %w", err)
	}
	return base, nil
}

func (s *Service) applyLocalizationRules(ctx context.Context, cc CollectionContext, existing, base Entry, validated map[string]any) (map[string]any, error) {
	if !cc.Collection.Schema.Localized || existing.TranslationKey == "" {
		return validated, nil
	}
	config := localizationConfig(cc.Space)
	if base.ID == "" {
		return validated, nil
	}
	if existing.Locale == config.DefaultLocale || existing.ID == base.ID {
		return validated, nil
	}

	fields := collectionFieldMap(cc.Collection.Schema)
	for name, field := range fields {
		if field.Localized {
			continue
		}
		currentValue, currentExists := validated[name]
		baseValue, baseExists := base.Data[name]
		if currentExists != baseExists || (currentExists && !valuesEqual(currentValue, baseValue)) {
			return nil, fmt.Errorf("%w: field %s is shared across locales and must match the base locale", ErrInvalid, name)
		}
	}
	return validated, nil
}

func (s *Service) syncSharedFieldsAcrossTranslations(ctx context.Context, cc CollectionContext, entry Entry) error {
	if !cc.Collection.Schema.Localized || entry.TranslationKey == "" {
		return nil
	}
	config := localizationConfig(cc.Space)
	if entry.Locale != config.DefaultLocale {
		return nil
	}

	shared := map[string]any{}
	for _, field := range cc.Collection.Schema.Fields {
		if field.Localized {
			continue
		}
		if value, ok := entry.Data[field.Name]; ok {
			shared[field.Name] = value
		} else {
			shared[field.Name] = nil
		}
	}
	if len(shared) == 0 {
		return nil
	}

	rows, err := s.db.QueryContext(ctx, `
SELECT id, translation_key, data
FROM entries
WHERE space_id = $1 AND collection_id = $2 AND translation_key = $3 AND id <> $4;
`, cc.Space.ID, cc.Collection.ID, entry.TranslationKey, entry.ID)
	if err != nil {
		return fmt.Errorf("list sibling translations: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var siblingID string
		var translationKey string
		var dataJSON []byte
		if err := rows.Scan(&siblingID, &translationKey, &dataJSON); err != nil {
			return fmt.Errorf("scan sibling translation: %w", err)
		}
		var siblingData map[string]any
		if err := json.Unmarshal(dataJSON, &siblingData); err != nil {
			return fmt.Errorf("decode sibling translation: %w", err)
		}
		if siblingData == nil {
			siblingData = map[string]any{}
		}
		changed := false
		for name, value := range shared {
			if value == nil {
				if _, ok := siblingData[name]; ok {
					delete(siblingData, name)
					changed = true
				}
				continue
			}
			if !valuesEqual(siblingData[name], value) {
				siblingData[name] = value
				changed = true
			}
		}
		if !changed {
			continue
		}
		payload, err := json.Marshal(siblingData)
		if err != nil {
			return fmt.Errorf("marshal sibling translation: %w", err)
		}
		if _, err := s.db.ExecContext(ctx, `
UPDATE entries
SET data = $2, updated_at = $3
WHERE id = $1;
`, siblingID, payload, time.Now().UTC()); err != nil {
			return fmt.Errorf("sync sibling translation: %w", err)
		}
	}
	return rows.Err()
}

func (s *Service) decorateEntryLocalization(ctx context.Context, cc CollectionContext, entry Entry) (Entry, error) {
	config := localizationConfig(cc.Space)
	entry.DefaultLocale = config.DefaultLocale
	entry.Translations = []TranslationInfo{}
	entry.MissingLocales = []string{}
	if entry.TranslationKey == "" {
		return entry, nil
	}

	rows, err := s.db.QueryContext(ctx, `
SELECT id, locale, status, COALESCE(slug, '')
FROM entries
WHERE space_id = $1 AND collection_id = $2 AND translation_key = $3
ORDER BY locale ASC;
`, cc.Space.ID, cc.Collection.ID, entry.TranslationKey)
	if err != nil {
		return Entry{}, fmt.Errorf("list translations: %w", err)
	}
	defer rows.Close()

	seen := map[string]struct{}{}
	for rows.Next() {
		var info TranslationInfo
		if err := rows.Scan(&info.EntryID, &info.Locale, &info.Status, &info.Slug); err != nil {
			return Entry{}, fmt.Errorf("scan translation: %w", err)
		}
		seen[info.Locale] = struct{}{}
		entry.Translations = append(entry.Translations, info)
	}
	if err := rows.Err(); err != nil {
		return Entry{}, fmt.Errorf("iterate translations: %w", err)
	}
	for _, locale := range config.Locales {
		if _, ok := seen[locale.Code]; !ok {
			entry.MissingLocales = append(entry.MissingLocales, locale.Code)
		}
	}
	return entry, nil
}

func (s *Service) RenderEntry(ctx context.Context, userID, spaceSlug, collectionName string, entry Entry, role string) (Entry, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return Entry{}, err
	}
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	if !s.collectionActionAllowed(roleDef, cc.Collection.Name, "read") {
		return Entry{}, ErrForbidden
	}
	next, err := s.decorateRenderedFields(ctx, cc, entry)
	if err != nil {
		return Entry{}, err
	}
	return s.filterEntryForRole(cc, next, roleDef), nil
}

func (s *Service) RenderEntries(ctx context.Context, userID, spaceSlug, collectionName string, entries []Entry, role string) ([]Entry, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return nil, err
	}
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	if !s.collectionActionAllowed(roleDef, cc.Collection.Name, "read") {
		return nil, ErrForbidden
	}

	rendered := make([]Entry, 0, len(entries))
	for _, entry := range entries {
		next, err := s.decorateRenderedFields(ctx, cc, entry)
		if err != nil {
			return nil, err
		}
		rendered = append(rendered, s.filterEntryForRole(cc, next, roleDef))
	}
	return rendered, nil
}

func (s *Service) GetPublishedEntryBySlug(ctx context.Context, spaceSlug, collectionName, slug, locale string) (Entry, error) {
	cc, err := s.loadPublicCollectionContext(ctx, spaceSlug, collectionName)
	if err != nil {
		return Entry{}, err
	}
	resolvedLocale, err := resolveLocale(cc, locale)
	if err != nil {
		return Entry{}, err
	}

	row := s.db.QueryRowContext(ctx, `
SELECT id, space_id, collection_id, translation_key, data, status, locale, COALESCE(slug, ''), created_by, updated_by, published_at, created_at, updated_at, current_version, scheduled_at, COALESCE(comment_mode, 'inherit')
FROM entries
WHERE space_id = $1 AND collection_id = $2 AND slug = $3 AND status = 'published' AND locale = $4;
`, cc.Space.ID, cc.Collection.ID, slug, resolvedLocale)

	entry, err := scanEntry(row, cc.Collection.Name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Entry{}, ErrNotFound
		}
		return Entry{}, fmt.Errorf("get published entry by slug: %w", err)
	}
	entry, err = s.decorateRenderedFields(ctx, cc, entry)
	if err != nil {
		return Entry{}, err
	}
	return s.decorateEntryLocalization(ctx, cc, entry)
}

func (s *Service) ListPublishedEntries(ctx context.Context, spaceSlug, collectionName, locale string, page, limit int) (ListResult, error) {
	cc, err := s.loadPublicCollectionContext(ctx, spaceSlug, collectionName)
	if err != nil {
		return ListResult{}, err
	}
	resolvedLocale, err := resolveLocale(cc, locale)
	if err != nil {
		return ListResult{}, err
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	var total int
	if err := s.db.QueryRowContext(ctx, `
SELECT COUNT(*)
FROM entries
WHERE space_id = $1 AND collection_id = $2 AND status = 'published' AND locale = $3;
`, cc.Space.ID, cc.Collection.ID, resolvedLocale).Scan(&total); err != nil {
		return ListResult{}, fmt.Errorf("count published entries: %w", err)
	}

	rows, err := s.db.QueryContext(ctx, `
SELECT id, space_id, collection_id, translation_key, data, status, locale, COALESCE(slug, ''), created_by, updated_by, published_at, created_at, updated_at, current_version, scheduled_at, COALESCE(comment_mode, 'inherit')
FROM entries
WHERE space_id = $1 AND collection_id = $2 AND status = 'published' AND locale = $3
ORDER BY published_at DESC NULLS LAST, created_at DESC
LIMIT $4 OFFSET $5;
`, cc.Space.ID, cc.Collection.ID, resolvedLocale, limit, offset)
	if err != nil {
		return ListResult{}, fmt.Errorf("list published entries: %w", err)
	}
	defer rows.Close()

	entries := make([]Entry, 0, limit)
	for rows.Next() {
		entry, err := scanEntry(rows, cc.Collection.Name)
		if err != nil {
			return ListResult{}, err
		}
		entry, err = s.decorateRenderedFields(ctx, cc, entry)
		if err != nil {
			return ListResult{}, err
		}
		entry, err = s.decorateEntryLocalization(ctx, cc, entry)
		if err != nil {
			return ListResult{}, err
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return ListResult{}, fmt.Errorf("iterate published entries: %w", err)
	}

	return ListResult{
		Entries:          entries,
		Total:            total,
		Page:             page,
		Limit:            limit,
		ActiveLocale:     resolvedLocale,
		DefaultLocale:    localizationConfig(cc.Space).DefaultLocale,
		AvailableLocales: localizationConfig(cc.Space).Locales,
	}, nil
}

func (s *Service) ListTranslations(ctx context.Context, userID, spaceSlug, collectionName, entryID, role string) ([]TranslationInfo, error) {
	entry, err := s.GetEntry(ctx, userID, spaceSlug, collectionName, entryID, role)
	if err != nil {
		return nil, err
	}
	return entry.Translations, nil
}

func (s *Service) CreateTranslation(ctx context.Context, userID, spaceSlug, collectionName string, input CreateTranslationInput, role string) (Entry, error) {
	source, err := s.GetEntry(ctx, userID, spaceSlug, collectionName, input.SourceEntryID, "")
	if err != nil {
		return Entry{}, err
	}
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return Entry{}, err
	}
	config := localizationConfig(cc.Space)
	if !config.Enabled {
		return Entry{}, fmt.Errorf("%w: localization is disabled for this space", ErrInvalid)
	}
	if !cc.Collection.Schema.Localized {
		return Entry{}, fmt.Errorf("%w: collection %s does not support translations", ErrInvalid, cc.Collection.Name)
	}
	status := strings.TrimSpace(input.Status)
	if status == "" {
		status = "draft"
	}
	return s.CreateEntry(ctx, userID, spaceSlug, collectionName, PutEntryInput{
		Data:           copyMap(source.Data),
		Status:         status,
		Locale:         input.Locale,
		CommentMode:    source.CommentMode,
		TranslationKey: source.TranslationKey,
	}, role)
}

func (s *Service) ListEntryVersions(ctx context.Context, userID, spaceSlug, collectionName, entryID string, role string) ([]EntryVersion, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return nil, err
	}
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	if !s.collectionActionAllowed(roleDef, cc.Collection.Name, "read") {
		return nil, ErrForbidden
	}
	if _, err := s.GetEntry(ctx, userID, spaceSlug, collectionName, entryID, ""); err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(ctx, `
SELECT id, entry_id, version, translation_key, data, status, locale, COALESCE(slug, ''), scheduled_at, published_at, created_by, created_at
       , COALESCE(comment_mode, 'inherit')
FROM entry_versions
WHERE entry_id = $1 AND space_id = $2 AND collection_id = $3
ORDER BY version DESC;
`, entryID, cc.Space.ID, cc.Collection.ID)
	if err != nil {
		return nil, fmt.Errorf("list entry versions: %w", err)
	}
	defer rows.Close()

	versions := []EntryVersion{}
	for rows.Next() {
		version, err := scanEntryVersion(rows)
		if err != nil {
			return nil, err
		}
		version.Data = filterVersionDataForRole(cc, version.Data, roleDef)
		versions = append(versions, version)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate entry versions: %w", err)
	}
	return versions, nil
}

func (s *Service) GetEntryVersion(ctx context.Context, userID, spaceSlug, collectionName, entryID string, version int, role string) (EntryVersion, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return EntryVersion{}, err
	}
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	if !s.collectionActionAllowed(roleDef, cc.Collection.Name, "read") {
		return EntryVersion{}, ErrForbidden
	}
	row := s.db.QueryRowContext(ctx, `
SELECT id, entry_id, version, translation_key, data, status, locale, COALESCE(slug, ''), scheduled_at, published_at, created_by, created_at
       , COALESCE(comment_mode, 'inherit')
FROM entry_versions
WHERE entry_id = $1 AND space_id = $2 AND collection_id = $3 AND version = $4;
`, entryID, cc.Space.ID, cc.Collection.ID, version)

	entryVersion, err := scanEntryVersion(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return EntryVersion{}, ErrNotFound
		}
		return EntryVersion{}, err
	}
	entryVersion.Data = filterVersionDataForRole(cc, entryVersion.Data, roleDef)
	return entryVersion, nil
}

func (s *Service) GetLiveEntryVersion(ctx context.Context, userID, spaceSlug, collectionName, entryID string, role string) (EntryVersion, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return EntryVersion{}, err
	}
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	if !s.collectionActionAllowed(roleDef, cc.Collection.Name, "read") {
		return EntryVersion{}, ErrForbidden
	}
	if _, err := s.GetEntry(ctx, userID, spaceSlug, collectionName, entryID, ""); err != nil {
		return EntryVersion{}, err
	}

	row := s.db.QueryRowContext(ctx, `
SELECT id, entry_id, version, translation_key, data, status, locale, COALESCE(slug, ''), scheduled_at, published_at, created_by, created_at
       , COALESCE(comment_mode, 'inherit')
FROM entry_versions
WHERE entry_id = $1 AND space_id = $2 AND collection_id = $3 AND status = 'published'
ORDER BY published_at DESC NULLS LAST, version DESC
LIMIT 1;
`, entryID, cc.Space.ID, cc.Collection.ID)

	entryVersion, err := scanEntryVersion(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return EntryVersion{}, ErrNotFound
		}
		return EntryVersion{}, err
	}
	entryVersion.Data = filterVersionDataForRole(cc, entryVersion.Data, roleDef)
	return entryVersion, nil
}

func (s *Service) DiffEntryVersions(ctx context.Context, userID, spaceSlug, collectionName, entryID string, leftVersion, rightVersion int, role string) (EntryDiff, error) {
	left, err := s.GetEntryVersion(ctx, userID, spaceSlug, collectionName, entryID, leftVersion, role)
	if err != nil {
		return EntryDiff{}, err
	}
	right, err := s.GetEntryVersion(ctx, userID, spaceSlug, collectionName, entryID, rightVersion, role)
	if err != nil {
		return EntryDiff{}, err
	}
	return buildEntryDiff(left, right), nil
}

func (s *Service) RestoreEntryVersion(ctx context.Context, userID, spaceSlug, collectionName, entryID string, version int, expectedVersion *int, role string) (Entry, error) {
	target, err := s.GetEntryVersion(ctx, userID, spaceSlug, collectionName, entryID, version, "")
	if err != nil {
		return Entry{}, err
	}
	return s.UpdateEntry(ctx, userID, spaceSlug, collectionName, entryID, PutEntryInput{
		Data:            target.Data,
		Status:          target.Status,
		Locale:          target.Locale,
		CommentMode:     target.CommentMode,
		ScheduledAt:     target.ScheduledAt,
		ExpectedVersion: expectedVersion,
	}, role)
}

func (s *Service) ScheduleEntry(ctx context.Context, userID, spaceSlug, collectionName, entryID string, input ScheduleEntryInput, role string) (Entry, error) {
	if !input.ScheduledAt.After(time.Now().UTC()) {
		return Entry{}, fmt.Errorf("%w: scheduled_at must be in the future", ErrInvalid)
	}
	existing, err := s.GetEntry(ctx, userID, spaceSlug, collectionName, entryID, "")
	if err != nil {
		return Entry{}, err
	}
	return s.UpdateEntry(ctx, userID, spaceSlug, collectionName, entryID, PutEntryInput{
		Data:            existing.Data,
		Status:          "scheduled",
		Locale:          existing.Locale,
		CommentMode:     existing.CommentMode,
		ScheduledAt:     &input.ScheduledAt,
		ExpectedVersion: input.ExpectedVersion,
	}, role)
}

func (s *Service) PublishDueScheduledEntries(ctx context.Context) (int, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, space_id, collection_id, translation_key, data, status, locale, COALESCE(slug, ''), created_by, updated_by, published_at, created_at, updated_at, current_version, scheduled_at, COALESCE(comment_mode, 'inherit')
FROM entries
WHERE status = 'scheduled' AND scheduled_at IS NOT NULL AND scheduled_at <= NOW()
ORDER BY scheduled_at ASC;
`)
	if err != nil {
		return 0, fmt.Errorf("list scheduled entries: %w", err)
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		entry, err := scanEntry(rows, "")
		if err != nil {
			return count, err
		}
		previous := entry
		mode, err := s.collectionVersioningMode(ctx, entry.CollectionID)
		if err != nil {
			return count, err
		}
		entry.Status = "published"
		entry.PublishedAt = normalizeScheduledAt(entry.ScheduledAt)
		entry.ScheduledAt = nil
		entry.UpdatedAt = time.Now().UTC()
		entry.UpdatedBy = entry.UpdatedBy
		entry.CurrentVersion++

		relations, err := s.relationsForEntry(ctx, entry.ID)
		if err != nil {
			return count, err
		}
		if err := s.updateEntry(ctx, schema.Collection{}, permissions.RoleDefinition{}, previous, entry, relations, mode, ""); err != nil {
			return count, err
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return count, fmt.Errorf("iterate scheduled entries: %w", err)
	}
	return count, nil
}

func (s *Service) decorateRenderedFields(ctx context.Context, cc CollectionContext, entry Entry) (Entry, error) {
	rendered := map[string]string{}
	plainText := map[string]string{}

	for _, field := range cc.Collection.Schema.Fields {
		if field.Type != "blocks" && field.Type != "document" {
			continue
		}

		value, exists := entry.Data[field.Name]
		if !exists {
			continue
		}

		allowedBlocks, err := s.allowedBlockTypes(ctx, cc.Space.Slug, cc.Collection, field)
		if err != nil {
			return Entry{}, fmt.Errorf("render rich content field %s: %w", field.Name, err)
		}

		resolveAsset := func(ctx context.Context, assetID string) (blocks.AssetRef, error) {
			if s.assets == nil {
				return blocks.AssetRef{}, errors.New("asset service is not configured")
			}
			asset, err := s.assets.ResolveAssetReference(ctx, cc.Space.ID, assetID)
			if err != nil {
				return blocks.AssetRef{}, err
			}
			return blocks.AssetRef{
				URL:          asset.URL,
				OriginalName: asset.OriginalName,
			}, nil
		}

		if field.Type == "document" {
			html, err := document.RenderHTML(ctx, value, allowedBlocks, resolveAsset)
			if err != nil {
				return Entry{}, fmt.Errorf("render rich content field %s: %w", field.Name, err)
			}
			plain, err := document.PlainText(value, allowedBlocks)
			if err != nil {
				return Entry{}, fmt.Errorf("render rich content field %s: %w", field.Name, err)
			}
			rendered[field.Name] = html
			plainText[field.Name] = plain
			continue
		}

		blockList, err := blocks.ValidateValue(value, allowedBlocks)
		if err != nil {
			return Entry{}, fmt.Errorf("render rich content field %s: %w", field.Name, err)
		}

		html, err := blocks.RenderHTML(ctx, blockList, resolveAsset)
		if err != nil {
			return Entry{}, fmt.Errorf("render rich content field %s: %w", field.Name, err)
		}

		rendered[field.Name] = html
		plainText[field.Name] = blocks.PlainText(blockList)
	}

	if len(rendered) > 0 {
		entry.Rendered = rendered
		entry.PlainText = plainText
	}
	return entry, nil
}

func (s *Service) filterEntryForRole(cc CollectionContext, entry Entry, role permissions.RoleDefinition) Entry {
	if strings.TrimSpace(role.Name) == "" {
		return entry
	}

	filteredData := map[string]any{}
	filteredRendered := map[string]string{}
	filteredPlainText := map[string]string{}
	filteredRelationDisplay := map[string][]EntryRelationDisplay{}

	for _, field := range cc.Collection.Schema.Fields {
		if !fieldAllowsRead(field, cc.Collection.Name, role) {
			continue
		}
		if entry.Data != nil {
			if value, ok := entry.Data[field.Name]; ok {
				filteredData[field.Name] = value
			}
		}
		if entry.Rendered != nil {
			if value, ok := entry.Rendered[field.Name]; ok {
				filteredRendered[field.Name] = value
			}
		}
		if entry.PlainText != nil {
			if value, ok := entry.PlainText[field.Name]; ok {
				filteredPlainText[field.Name] = value
			}
		}
		if entry.RelationDisplay != nil {
			if value, ok := entry.RelationDisplay[field.Name]; ok {
				filteredRelationDisplay[field.Name] = value
			}
		}
	}

	entry.Data = filteredData
	if len(filteredRendered) > 0 {
		entry.Rendered = filteredRendered
	} else {
		entry.Rendered = nil
	}
	if len(filteredPlainText) > 0 {
		entry.PlainText = filteredPlainText
	} else {
		entry.PlainText = nil
	}
	if len(filteredRelationDisplay) > 0 {
		entry.RelationDisplay = filteredRelationDisplay
	} else {
		entry.RelationDisplay = nil
	}
	return entry
}

func (s *Service) attachEntryRelationDisplay(ctx context.Context, spaceID string, collection schema.Collection, entries []Entry) error {
	if len(entries) == 0 {
		return nil
	}

	relationFields := map[string]schema.FieldDefinition{}
	targetCollections := map[string]struct{}{}
	for _, field := range collection.Schema.Fields {
		if field.Type != "relation" {
			continue
		}
		relationFields[field.Name] = field
		if target := strings.TrimSpace(field.Target); target != "" {
			targetCollections[target] = struct{}{}
		}
	}
	if len(relationFields) == 0 {
		return nil
	}

	targetSchemas, err := s.loadRelationTargetSchemas(ctx, spaceID, targetCollections)
	if err != nil {
		return fmt.Errorf("load relation target schemas: %w", err)
	}

	entryIndex := make(map[string]int, len(entries))
	entryIDs := make([]string, 0, len(entries))
	for i := range entries {
		entryIndex[entries[i].ID] = i
		entryIDs = append(entryIDs, entries[i].ID)
	}

	fieldNames := make([]string, 0, len(relationFields))
	for fieldName := range relationFields {
		fieldNames = append(fieldNames, fieldName)
	}
	sort.Strings(fieldNames)

	args := make([]any, 0, len(entryIDs)+len(fieldNames))
	entryPlaceholders := make([]string, 0, len(entryIDs))
	for _, entryID := range entryIDs {
		args = append(args, entryID)
		entryPlaceholders = append(entryPlaceholders, fmt.Sprintf("$%d", len(args)))
	}
	fieldPlaceholders := make([]string, 0, len(fieldNames))
	for _, fieldName := range fieldNames {
		args = append(args, fieldName)
		fieldPlaceholders = append(fieldPlaceholders, fmt.Sprintf("$%d", len(args)))
	}

	query := fmt.Sprintf(`
SELECT
  r.source_entry_id,
  r.field_name,
  r.target_entry_id,
  t.id,
  COALESCE(t.slug, ''),
  COALESCE(t.status, ''),
  t.data
FROM relations r
LEFT JOIN entries t ON t.id = r.target_entry_id
WHERE r.source_entry_id IN (%s)
  AND r.field_name IN (%s)
ORDER BY r.source_entry_id, r.field_name, r.sort_order, r.id;
`, strings.Join(entryPlaceholders, ", "), strings.Join(fieldPlaceholders, ", "))

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("list relation display rows: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var sourceEntryID string
		var fieldName string
		var targetRefID string
		var targetID sql.NullString
		var targetSlug string
		var targetStatus string
		var dataJSON []byte
		if err := rows.Scan(
			&sourceEntryID,
			&fieldName,
			&targetRefID,
			&targetID,
			&targetSlug,
			&targetStatus,
			&dataJSON,
		); err != nil {
			return fmt.Errorf("scan relation display row: %w", err)
		}

		entryPos, ok := entryIndex[sourceEntryID]
		if !ok {
			continue
		}
		if entries[entryPos].RelationDisplay == nil {
			entries[entryPos].RelationDisplay = map[string][]EntryRelationDisplay{}
		}

		field := relationFields[fieldName]
		display := EntryRelationDisplay{
			EntryID: targetRefID,
			Label:   "Missing entry",
			Missing: true,
		}
		if targetID.Valid {
			targetData := map[string]any{}
			if len(dataJSON) > 0 {
				if err := json.Unmarshal(dataJSON, &targetData); err != nil {
					return fmt.Errorf("decode related entry data: %w", err)
				}
			}
			display = EntryRelationDisplay{
				EntryID: targetID.String,
				Label: relationTargetLabel(
					targetData,
					targetSlug,
					targetID.String,
					targetSchemas[strings.TrimSpace(field.Target)],
				),
				Slug:   targetSlug,
				Status: targetStatus,
			}
		}

		entries[entryPos].RelationDisplay[fieldName] = append(entries[entryPos].RelationDisplay[fieldName], display)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate relation display rows: %w", err)
	}

	return nil
}

func (s *Service) loadRelationTargetSchemas(ctx context.Context, spaceID string, names map[string]struct{}) (map[string]schema.CollectionSchema, error) {
	if len(names) == 0 {
		return map[string]schema.CollectionSchema{}, nil
	}

	sortedNames := make([]string, 0, len(names))
	for name := range names {
		if strings.TrimSpace(name) != "" {
			sortedNames = append(sortedNames, name)
		}
	}
	sort.Strings(sortedNames)
	if len(sortedNames) == 0 {
		return map[string]schema.CollectionSchema{}, nil
	}

	args := make([]any, 0, len(sortedNames)+1)
	args = append(args, spaceID)
	placeholders := make([]string, 0, len(sortedNames))
	for _, name := range sortedNames {
		args = append(args, name)
		placeholders = append(placeholders, fmt.Sprintf("$%d", len(args)))
	}

	query := fmt.Sprintf(`
SELECT name, schema
FROM collections
WHERE space_id = $1
  AND name IN (%s);
`, strings.Join(placeholders, ", "))

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query relation target collections: %w", err)
	}
	defer rows.Close()

	result := make(map[string]schema.CollectionSchema, len(sortedNames))
	for rows.Next() {
		var name string
		var schemaJSON []byte
		if err := rows.Scan(&name, &schemaJSON); err != nil {
			return nil, fmt.Errorf("scan relation target collection: %w", err)
		}
		var collectionSchema schema.CollectionSchema
		if err := json.Unmarshal(schemaJSON, &collectionSchema); err != nil {
			return nil, fmt.Errorf("decode relation target schema: %w", err)
		}
		result[name] = collectionSchema
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate relation target collections: %w", err)
	}
	return result, nil
}

func relationTargetLabel(data map[string]any, slug, entryID string, schemaDef schema.CollectionSchema) string {
	fieldName := automaticDisplayFieldName(schemaDef)
	if fieldName != "" {
		if value := relationTargetValue(data[fieldName]); value != "" {
			return value
		}
	}
	if strings.TrimSpace(slug) != "" {
		return strings.TrimSpace(slug)
	}
	if strings.TrimSpace(entryID) != "" {
		if len(entryID) > 8 {
			return entryID[:8]
		}
		return entryID
	}
	return "Related entry"
}

func automaticDisplayFieldName(schemaDef schema.CollectionSchema) string {
	if len(schemaDef.Fields) == 0 {
		return ""
	}

	priorityNames := []string{"title", "name", "headline", "subject", "label"}
	for _, candidate := range priorityNames {
		for _, field := range schemaDef.Fields {
			if field.Name == candidate {
				return field.Name
			}
		}
	}

	priorityTypes := map[string]struct{}{
		"text":     {},
		"textarea": {},
		"slug":     {},
		"select":   {},
		"email":    {},
		"url":      {},
		"date":     {},
	}
	for _, field := range schemaDef.Fields {
		if _, ok := priorityTypes[field.Type]; ok {
			return field.Name
		}
	}

	for _, field := range schemaDef.Fields {
		switch field.Type {
		case "document", "blocks", "relation", "asset":
			continue
		default:
			return field.Name
		}
	}

	return schemaDef.Fields[0].Name
}

func relationTargetValue(value any) string {
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	case fmt.Stringer:
		return strings.TrimSpace(typed.String())
	case []string:
		return strings.TrimSpace(strings.Join(typed, ", "))
	case []any:
		parts := make([]string, 0, len(typed))
		for _, item := range typed {
			text := relationTargetValue(item)
			if text != "" {
				parts = append(parts, text)
			}
		}
		return strings.TrimSpace(strings.Join(parts, ", "))
	case bool:
		if typed {
			return "Yes"
		}
		return "No"
	default:
		text := strings.TrimSpace(fmt.Sprint(value))
		if text == "<nil>" {
			return ""
		}
		return text
	}
}

func filterVersionDataForRole(cc CollectionContext, data map[string]any, role permissions.RoleDefinition) map[string]any {
	if strings.TrimSpace(role.Name) == "" {
		return data
	}
	filtered := map[string]any{}
	for _, field := range cc.Collection.Schema.Fields {
		if !fieldAllowsRead(field, cc.Collection.Name, role) {
			continue
		}
		if value, ok := data[field.Name]; ok {
			filtered[field.Name] = value
		}
	}
	return filtered
}

func fieldAllowsRead(field schema.FieldDefinition, collectionName string, role permissions.RoleDefinition) bool {
	if strings.TrimSpace(role.Name) != "" {
		switch permissions.FieldAccessFor(role, collectionName, field.Name) {
		case permissions.FieldAccessHidden:
			return false
		case permissions.FieldAccessRead, permissions.FieldAccessWrite:
			// continue to schema-level guard
		}
	}
	if len(field.ReadRoles) == 0 {
		return true
	}
	roleName := strings.TrimSpace(strings.ToLower(role.Name))
	for _, allowed := range field.ReadRoles {
		if allowed == roleName {
			return true
		}
	}
	return false
}

func fieldAllowsWrite(field schema.FieldDefinition, collectionName string, role permissions.RoleDefinition) bool {
	if strings.TrimSpace(role.Name) != "" && permissions.FieldAccessFor(role, collectionName, field.Name) != permissions.FieldAccessWrite {
		return false
	}
	if len(field.WriteRoles) == 0 {
		return true
	}
	roleName := strings.TrimSpace(strings.ToLower(role.Name))
	for _, allowed := range field.WriteRoles {
		if allowed == roleName {
			return true
		}
	}
	return false
}

func (s *Service) resolveRoleDefinition(ctx context.Context, spaceID, role string) permissions.RoleDefinition {
	role = strings.TrimSpace(strings.ToLower(role))
	if role == "" {
		return permissions.RoleDefinition{}
	}
	if s.permissions == nil {
		return permissions.RoleDefinition{
			Name:         role,
			Capabilities: permissions.CapabilitiesFor(role),
		}
	}
	def, err := s.permissions.ResolveRoleDefinition(ctx, spaceID, role)
	if err != nil {
		return permissions.RoleDefinition{
			Name:         role,
			Capabilities: permissions.CapabilitiesFor(role),
		}
	}
	return def
}

func (s *Service) collectionActionAllowed(role permissions.RoleDefinition, collectionName, action string) bool {
	if strings.TrimSpace(role.Name) == "" {
		return true
	}
	return permissions.CollectionActionAllowed(role, collectionName, action)
}

func isAllowedStatus(collection schema.Collection, status string) bool {
	status = strings.TrimSpace(strings.ToLower(status))
	for _, allowed := range allowedStatusesForCollection(collection) {
		if allowed == status {
			return true
		}
	}
	return false
}

func allowedStatusesForCollection(collection schema.Collection) []string {
	statuses := []string{"draft", "scheduled", "published", "archived"}
	seen := map[string]struct{}{
		"draft":     {},
		"scheduled": {},
		"published": {},
		"archived":  {},
	}
	for _, item := range collection.Settings.AdditionalStatuses {
		value := strings.TrimSpace(strings.ToLower(item.Value))
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		statuses = append(statuses, value)
	}
	return statuses
}

func versioningMode(collection schema.Collection) string {
	mode := strings.TrimSpace(strings.ToLower(collection.Settings.Versioning.Mode))
	switch mode {
	case "none":
		return "none"
	case "snapshot_latest", "latest":
		return "snapshot_latest"
	case "timeline_plus_live":
		return "timeline_plus_live"
	case "timeline", "full":
		return "timeline"
	default:
		return "timeline_plus_live"
	}
}

func (s *Service) collectionVersioningMode(ctx context.Context, collectionID string) (string, error) {
	var settingsJSON []byte
	if err := s.db.QueryRowContext(ctx, `
SELECT settings
FROM collections
WHERE id = $1;
`, collectionID).Scan(&settingsJSON); err != nil {
		return "", fmt.Errorf("load collection settings: %w", err)
	}

	settings := schema.DefaultCollectionSettings()
	if len(settingsJSON) > 0 {
		if err := json.Unmarshal(settingsJSON, &settings); err != nil {
			return "", fmt.Errorf("decode collection settings: %w", err)
		}
		validated, err := schema.ValidateCollectionSettings(settings)
		if err != nil {
			return "", fmt.Errorf("normalize collection settings: %w", err)
		}
		settings = validated
	}

	mode := strings.TrimSpace(strings.ToLower(settings.Versioning.Mode))
	switch mode {
	case "none":
		return "none", nil
	case "snapshot_latest", "latest":
		return "snapshot_latest", nil
	case "timeline_plus_live":
		return "timeline_plus_live", nil
	case "timeline", "full":
		return "timeline", nil
	default:
		return "timeline_plus_live", nil
	}
}

func normalizeScheduledAt(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	next := value.UTC()
	return &next
}

func normalizeRelationIDs(value any, field schema.FieldDefinition) ([]string, error) {
	if relationAllowsMultiple(field) {
		switch raw := value.(type) {
		case []string:
			return dedupeRelationIDs(raw)
		case []any:
			values := make([]string, 0, len(raw))
			for _, item := range raw {
				text := strings.TrimSpace(fmt.Sprint(item))
				if text == "" {
					continue
				}
				values = append(values, text)
			}
			return dedupeRelationIDs(values)
		case string:
			if strings.TrimSpace(raw) == "" {
				return nil, nil
			}
			return dedupeRelationIDs([]string{raw})
		default:
			return nil, errors.New("must be a list of entry ids")
		}
	}

	text, ok := value.(string)
	if !ok {
		return nil, errors.New("must be an entry id")
	}
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	return []string{strings.TrimSpace(text)}, nil
}

func dedupeRelationIDs(values []string) ([]string, error) {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			return nil, fmt.Errorf("contains duplicate target %s", value)
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

func relationAllowsMultiple(field schema.FieldDefinition) bool {
	switch strings.TrimSpace(strings.ToLower(field.Cardinality)) {
	case "one_to_many", "many_to_many":
		return true
	default:
		return false
	}
}

func relationRequiresUniqueTarget(field schema.FieldDefinition) bool {
	switch strings.TrimSpace(strings.ToLower(field.Cardinality)) {
	case "one_to_one", "one_to_many":
		return true
	default:
		return false
	}
}

func (s *Service) validateRelationTarget(ctx context.Context, cc CollectionContext, field schema.FieldDefinition, targetID, currentEntryID string) error {
	var count int
	err := s.db.QueryRowContext(ctx, `
SELECT COUNT(*)
FROM entries e
JOIN collections c ON c.id = e.collection_id
WHERE e.id = $1 AND e.space_id = $2 AND c.name = $3;
`, targetID, cc.Space.ID, field.Target).Scan(&count)
	if err != nil {
		return fmt.Errorf("validate relation target: %w", err)
	}
	if count == 0 {
		return fmt.Errorf("%w: related entry %s was not found in %s", ErrInvalid, targetID, field.Target)
	}

	if relationRequiresUniqueTarget(field) {
		var existing int
		err := s.db.QueryRowContext(ctx, `
SELECT COUNT(*)
FROM relations r
JOIN entries source ON source.id = r.source_entry_id
WHERE r.target_entry_id = $1
  AND source.collection_id = $2
  AND r.field_name = $3
  AND ($4 = '' OR r.source_entry_id <> $4);
`, targetID, cc.Collection.ID, field.Name, currentEntryID).Scan(&existing)
		if err != nil {
			return fmt.Errorf("validate relation uniqueness: %w", err)
		}
		if existing > 0 {
			return fmt.Errorf("%w: related entry %s is already linked by %s", ErrInvalid, targetID, field.Name)
		}
	}

	return nil
}

func (s *Service) persistEntry(ctx context.Context, collection schema.Collection, role permissions.RoleDefinition, entry Entry, relations []relationWrite, mode string, contributionState string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin entry transaction: %w", err)
	}
	defer tx.Rollback()

	dataJSON, err := json.Marshal(entry.Data)
	if err != nil {
		return fmt.Errorf("marshal entry data: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO entries (id, space_id, collection_id, translation_key, data, status, locale, slug, created_by, updated_by, scheduled_at, published_at, current_version, comment_mode, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, NULLIF($8, ''), $9, $10, $11, $12, $13, $14, $15, $16);
`, entry.ID, entry.SpaceID, entry.CollectionID, entry.TranslationKey, dataJSON, entry.Status, entry.Locale, entry.Slug, entry.CreatedBy, entry.UpdatedBy, entry.ScheduledAt, entry.PublishedAt, entry.CurrentVersion, entry.CommentMode, entry.CreatedAt, entry.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert entry: %w", err)
	}

	if err := insertRelations(ctx, tx, entry.ID, entry.SpaceID, relations); err != nil {
		return err
	}

	if err := s.insertEntryVersionTx(ctx, tx, entry, mode); err != nil {
		return err
	}
	if err := ensureEntryReviewStateTx(ctx, tx, entry); err != nil {
		return err
	}
	if strings.TrimSpace(contributionState) != "" {
		if err := upsertEntryContributionStateTx(ctx, tx, entry, contributionStateUpdate{Status: contributionState, ActorID: entry.CreatedBy}); err != nil {
			return err
		}
	} else if err := ensureEntryContributionStateTx(ctx, tx, collection, entry, role); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit entry transaction: %w", err)
	}
	return nil
}

func (s *Service) updateEntry(ctx context.Context, collection schema.Collection, role permissions.RoleDefinition, previous, entry Entry, relations []relationWrite, mode string, contributionState string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin update entry transaction: %w", err)
	}
	defer tx.Rollback()

	var contributionUpdate *contributionStateUpdate
	if strings.TrimSpace(contributionState) != "" {
		contributionUpdate = &contributionStateUpdate{
			Status:  contributionState,
			ActorID: entry.UpdatedBy,
		}
	}
	if err := s.updateEntryTx(ctx, tx, collection, role, previous, entry, relations, mode, contributionUpdate); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit update entry transaction: %w", err)
	}
	return nil
}

func (s *Service) updateEntryTx(ctx context.Context, tx *sql.Tx, collection schema.Collection, role permissions.RoleDefinition, previous, entry Entry, relations []relationWrite, mode string, contributionUpdate *contributionStateUpdate) error {

	dataJSON, err := json.Marshal(entry.Data)
	if err != nil {
		return fmt.Errorf("marshal entry data: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
UPDATE entries
SET data = $2, status = $3, locale = $4, slug = NULLIF($5, ''), updated_by = $6, published_at = $7, updated_at = $8, current_version = $9, scheduled_at = $10, comment_mode = $11
WHERE id = $1;
`, entry.ID, dataJSON, entry.Status, entry.Locale, entry.Slug, entry.UpdatedBy, entry.PublishedAt, entry.UpdatedAt, entry.CurrentVersion, entry.ScheduledAt, entry.CommentMode)
	if err != nil {
		return fmt.Errorf("update entry: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM relations WHERE source_entry_id = $1;`, entry.ID); err != nil {
		return fmt.Errorf("clear entry relations: %w", err)
	}
	if err := insertRelations(ctx, tx, entry.ID, entry.SpaceID, relations); err != nil {
		return err
	}

	if err := s.insertEntryVersionTx(ctx, tx, entry, mode); err != nil {
		return err
	}
	if err := resetEntryReviewStateForContentChangeTx(ctx, tx, previous, entry); err != nil {
		return err
	}
	if contributionUpdate != nil && strings.TrimSpace(contributionUpdate.Status) != "" {
		if err := upsertEntryContributionStateTx(ctx, tx, entry, *contributionUpdate); err != nil {
			return err
		}
	} else if err := resetEntryContributionStateForContentChangeTx(ctx, tx, collection, previous, entry, role); err != nil {
		return err
	}
	return nil
}

func (s *Service) insertEntryVersionTx(ctx context.Context, tx *sql.Tx, entry Entry, mode string) error {
	if mode == "none" {
		return nil
	}

	versionID, err := randomID("ver")
	if err != nil {
		return err
	}

	dataJSON, err := json.Marshal(entry.Data)
	if err != nil {
		return fmt.Errorf("marshal entry version data: %w", err)
	}

	if mode == "snapshot_latest" {
		if _, err := tx.ExecContext(ctx, `DELETE FROM entry_versions WHERE entry_id = $1;`, entry.ID); err != nil {
			return fmt.Errorf("clear latest snapshot versions: %w", err)
		}
		_, err = tx.ExecContext(ctx, `
INSERT INTO entry_versions (id, entry_id, space_id, collection_id, version, translation_key, data, status, locale, slug, comment_mode, scheduled_at, published_at, created_by, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NULLIF($10, ''), $11, $12, $13, $14, $15);
`, versionID, entry.ID, entry.SpaceID, entry.CollectionID, entry.CurrentVersion, entry.TranslationKey, dataJSON, entry.Status, entry.Locale, entry.Slug, entry.CommentMode, entry.ScheduledAt, entry.PublishedAt, entry.UpdatedBy, entry.UpdatedAt)
		if err != nil {
			return fmt.Errorf("insert latest snapshot version: %w", err)
		}
		return nil
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO entry_versions (id, entry_id, space_id, collection_id, version, translation_key, data, status, locale, slug, comment_mode, scheduled_at, published_at, created_by, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NULLIF($10, ''), $11, $12, $13, $14, $15);
`, versionID, entry.ID, entry.SpaceID, entry.CollectionID, entry.CurrentVersion, entry.TranslationKey, dataJSON, entry.Status, entry.Locale, entry.Slug, entry.CommentMode, entry.ScheduledAt, entry.PublishedAt, entry.UpdatedBy, entry.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert entry version: %w", err)
	}
	return nil
}

func insertRelations(ctx context.Context, tx *sql.Tx, entryID, spaceID string, relations []relationWrite) error {
	sort.SliceStable(relations, func(i, j int) bool {
		if relations[i].FieldName == relations[j].FieldName {
			return relations[i].TargetEntryID < relations[j].TargetEntryID
		}
		return relations[i].FieldName < relations[j].FieldName
	})

	for i, relation := range relations {
		relationID, err := randomID("rel")
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `
INSERT INTO relations (id, space_id, source_entry_id, target_entry_id, field_name, sort_order)
VALUES ($1, $2, $3, $4, $5, $6);
`, relationID, spaceID, entryID, relation.TargetEntryID, relation.FieldName, i)
		if err != nil {
			return fmt.Errorf("insert relation: %w", err)
		}
	}
	return nil
}

func (s *Service) relationsForEntry(ctx context.Context, entryID string) ([]relationWrite, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT field_name, target_entry_id
FROM relations
WHERE source_entry_id = $1
ORDER BY sort_order ASC, field_name ASC;
`, entryID)
	if err != nil {
		return nil, fmt.Errorf("list entry relations: %w", err)
	}
	defer rows.Close()

	relations := []relationWrite{}
	for rows.Next() {
		var relation relationWrite
		if err := rows.Scan(&relation.FieldName, &relation.TargetEntryID); err != nil {
			return nil, fmt.Errorf("scan entry relation: %w", err)
		}
		relations = append(relations, relation)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate entry relations: %w", err)
	}
	return relations, nil
}

func (s *Service) loadCollectionContext(ctx context.Context, userID, spaceSlug, collectionName string) (CollectionContext, error) {
	var cc CollectionContext
	err := s.db.QueryRowContext(ctx, `
SELECT sp.id, sp.name, sp.slug, sp.description, sm.role, sp.site_settings, sp.created_at, sp.updated_at,
       c.id, c.space_id, c.name, c.label, c.schema, c.settings, c.created_at, c.updated_at
FROM spaces sp
JOIN space_members sm ON sm.space_id = sp.id
JOIN collections c ON c.space_id = sp.id
WHERE sp.slug = $1 AND c.name = $2 AND sm.user_id = $3;
`, spaceSlug, collectionName, userID).Scan(
		&cc.Space.ID,
		&cc.Space.Name,
		&cc.Space.Slug,
		&cc.Space.Description,
		&cc.Space.Role,
		&sqlJSON{dest: &cc.Space.Site},
		&cc.Space.CreatedAt,
		&cc.Space.UpdatedAt,
		&cc.Collection.ID,
		&cc.Collection.SpaceID,
		&cc.Collection.Name,
		&cc.Collection.Label,
		&sqlJSON{dest: &cc.Collection.Schema},
		&sqlJSON{dest: &cc.Collection.Settings},
		&cc.Collection.CreatedAt,
		&cc.Collection.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return CollectionContext{}, ErrNotFound
		}
		return CollectionContext{}, fmt.Errorf("load collection context: %w", err)
	}
	return cc, nil
}

func (s *Service) loadPublicCollectionContext(ctx context.Context, spaceSlug, collectionName string) (CollectionContext, error) {
	var cc CollectionContext
	err := s.db.QueryRowContext(ctx, `
SELECT sp.id, sp.name, sp.slug, sp.description, '' AS role, sp.site_settings, sp.created_at, sp.updated_at,
       c.id, c.space_id, c.name, c.label, c.schema, c.settings, c.created_at, c.updated_at
FROM spaces sp
JOIN collections c ON c.space_id = sp.id
WHERE sp.slug = $1 AND c.name = $2;
`, spaceSlug, collectionName).Scan(
		&cc.Space.ID,
		&cc.Space.Name,
		&cc.Space.Slug,
		&cc.Space.Description,
		&cc.Space.Role,
		&sqlJSON{dest: &cc.Space.Site},
		&cc.Space.CreatedAt,
		&cc.Space.UpdatedAt,
		&cc.Collection.ID,
		&cc.Collection.SpaceID,
		&cc.Collection.Name,
		&cc.Collection.Label,
		&sqlJSON{dest: &cc.Collection.Schema},
		&sqlJSON{dest: &cc.Collection.Settings},
		&cc.Collection.CreatedAt,
		&cc.Collection.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return CollectionContext{}, ErrNotFound
		}
		return CollectionContext{}, fmt.Errorf("load public collection context: %w", err)
	}
	return cc, nil
}

type sqlJSON struct {
	dest any
}

func marshalNullableJSON(value any) any {
	if value == nil {
		return nil
	}
	bytes, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	return bytes
}

func (s *sqlJSON) Scan(src any) error {
	var bytes []byte
	switch value := src.(type) {
	case nil:
		return nil
	case []byte:
		bytes = value
	case string:
		bytes = []byte(value)
	default:
		return fmt.Errorf("unsupported json source type %T", src)
	}
	return json.Unmarshal(bytes, s.dest)
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanEntryVersion(row rowScanner) (EntryVersion, error) {
	var version EntryVersion
	var dataJSON []byte
	var slug string
	err := row.Scan(
		&version.ID,
		&version.EntryID,
		&version.Version,
		&version.TranslationKey,
		&dataJSON,
		&version.Status,
		&version.Locale,
		&slug,
		&version.ScheduledAt,
		&version.PublishedAt,
		&version.CreatedBy,
		&version.CreatedAt,
		&version.CommentMode,
	)
	if err != nil {
		return EntryVersion{}, err
	}
	version.Slug = slug
	if version.CommentMode == "" {
		version.CommentMode = "inherit"
	}
	if err := json.Unmarshal(dataJSON, &version.Data); err != nil {
		return EntryVersion{}, fmt.Errorf("decode entry version data: %w", err)
	}
	if version.Data == nil {
		version.Data = map[string]any{}
	}
	return version, nil
}

func scanEntry(row rowScanner, collectionName string) (Entry, error) {
	var entry Entry
	var dataJSON []byte
	var slug string
	err := row.Scan(
		&entry.ID,
		&entry.SpaceID,
		&entry.CollectionID,
		&entry.TranslationKey,
		&dataJSON,
		&entry.Status,
		&entry.Locale,
		&slug,
		&entry.CreatedBy,
		&entry.UpdatedBy,
		&entry.PublishedAt,
		&entry.CreatedAt,
		&entry.UpdatedAt,
		&entry.CurrentVersion,
		&entry.ScheduledAt,
		&entry.CommentMode,
	)
	if err != nil {
		return Entry{}, err
	}

	entry.Collection = collectionName
	entry.Slug = slug
	if entry.CommentMode == "" {
		entry.CommentMode = "inherit"
	}
	if err := json.Unmarshal(dataJSON, &entry.Data); err != nil {
		return Entry{}, fmt.Errorf("decode entry data: %w", err)
	}
	if entry.Data == nil {
		entry.Data = map[string]any{}
	}
	return entry, nil
}

func buildEntryDiff(left, right EntryVersion) EntryDiff {
	diff := EntryDiff{
		LeftVersion:  left.Version,
		RightVersion: right.Version,
		Added:        map[string]any{},
		Removed:      map[string]any{},
		Modified:     map[string][2]any{},
	}

	for key, value := range right.Data {
		if before, ok := left.Data[key]; ok {
			if !valuesEqual(before, value) {
				diff.Modified[key] = [2]any{before, value}
			}
			continue
		}
		diff.Added[key] = value
	}
	for key, value := range left.Data {
		if _, ok := right.Data[key]; !ok {
			diff.Removed[key] = value
		}
	}

	if left.Status != right.Status {
		diff.Status = [2]string{left.Status, right.Status}
	}
	if left.Locale != right.Locale {
		diff.Locale = [2]string{left.Locale, right.Locale}
	}
	if left.Slug != right.Slug {
		diff.Slug = [2]string{left.Slug, right.Slug}
	}
	if left.CommentMode != right.CommentMode {
		diff.CommentMode = [2]string{left.CommentMode, right.CommentMode}
	}
	if !timesEqual(left.ScheduledAt, right.ScheduledAt) {
		diff.ScheduledAt = [2]*time.Time{left.ScheduledAt, right.ScheduledAt}
	}
	if !timesEqual(left.PublishedAt, right.PublishedAt) {
		diff.PublishedAt = [2]*time.Time{left.PublishedAt, right.PublishedAt}
	}

	return diff
}

func valuesEqual(left, right any) bool {
	leftJSON, err := json.Marshal(left)
	if err != nil {
		return false
	}
	rightJSON, err := json.Marshal(right)
	if err != nil {
		return false
	}
	return string(leftJSON) == string(rightJSON)
}

func timesEqual(left, right *time.Time) bool {
	switch {
	case left == nil && right == nil:
		return true
	case left == nil || right == nil:
		return false
	default:
		return left.Equal(*right)
	}
}

func buildSortClause(raw, order string, fields map[string]schema.FieldDefinition, readableFields map[string]bool) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "created_at DESC"
	}

	prefixedDesc := strings.HasPrefix(raw, "-")
	if prefixedDesc {
		raw = strings.TrimPrefix(raw, "-")
	}

	direction := "ASC"
	switch strings.ToLower(strings.TrimSpace(order)) {
	case "asc":
		direction = "ASC"
	case "desc":
		direction = "DESC"
	default:
		if prefixedDesc {
			direction = "DESC"
		}
	}

	switch raw {
	case "created_at", "updated_at", "published_at", "scheduled_at", "current_version", "status", "slug":
		return fmt.Sprintf("%s %s", raw, direction)
	}

	if field, ok := fields[raw]; ok && readableFields[raw] {
		switch field.Type {
		case "number":
			return fmt.Sprintf("(data->>'%s')::numeric %s NULLS LAST", raw, direction)
		default:
			return fmt.Sprintf("data->>'%s' %s NULLS LAST", raw, direction)
		}
	}

	return "created_at DESC"
}

func readableFieldMap(collection schema.Collection, role permissions.RoleDefinition) map[string]bool {
	readable := make(map[string]bool, len(collection.Schema.Fields))
	for _, field := range collection.Schema.Fields {
		if fieldAllowsRead(field, collection.Name, role) {
			readable[field.Name] = true
		}
	}
	return readable
}

func parseFilters(query url.Values) map[string]string {
	filters := map[string]string{}
	for key, values := range query {
		if len(values) == 0 {
			continue
		}
		if strings.HasPrefix(key, "filter[") && strings.HasSuffix(key, "]") {
			field := strings.TrimSuffix(strings.TrimPrefix(key, "filter["), "]")
			filters[field] = values[0]
		}
	}
	return filters
}

func collectionFieldMap(schemaDef schema.CollectionSchema) map[string]schema.FieldDefinition {
	fields := make(map[string]schema.FieldDefinition, len(schemaDef.Fields))
	for _, field := range schemaDef.Fields {
		fields[field.Name] = field
	}
	return fields
}

func normalizeNumber(value any) (float64, bool) {
	switch typed := value.(type) {
	case float64:
		if math.IsNaN(typed) || math.IsInf(typed, 0) {
			return 0, false
		}
		return typed, true
	case float32:
		return float64(typed), true
	case int:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case int32:
		return float64(typed), true
	case json.Number:
		next, err := typed.Float64()
		return next, err == nil
	case string:
		next, err := strconv.ParseFloat(strings.TrimSpace(typed), 64)
		return next, err == nil
	default:
		return 0, false
	}
}

func normalizeBool(value any) (bool, bool) {
	switch typed := value.(type) {
	case bool:
		return typed, true
	case string:
		next, err := strconv.ParseBool(strings.TrimSpace(typed))
		return next, err == nil
	default:
		return false, false
	}
}

func normalizeStringSlice(value any) ([]string, error) {
	switch typed := value.(type) {
	case []string:
		return typed, nil
	case []any:
		out := make([]string, 0, len(typed))
		for _, item := range typed {
			text := strings.TrimSpace(fmt.Sprint(item))
			if text == "" {
				continue
			}
			out = append(out, text)
		}
		return out, nil
	case string:
		text := strings.TrimSpace(typed)
		if text == "" {
			return []string{}, nil
		}
		return []string{text}, nil
	default:
		return nil, errors.New("invalid string list")
	}
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func slugify(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var b strings.Builder
	lastDash := false
	for _, r := range value {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			lastDash = false
		case unicode.IsSpace(r) || r == '-' || r == '_':
			if !lastDash && b.Len() > 0 {
				b.WriteRune('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

func parseInt(raw string, fallback int) int {
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return fallback
	}
	return value
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func copyMap(input map[string]any) map[string]any {
	if input == nil {
		return map[string]any{}
	}
	next := make(map[string]any, len(input))
	for key, value := range input {
		next[key] = value
	}
	return next
}

func randomID(prefix string) (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate %s id: %w", prefix, err)
	}
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(buf)), nil
}
