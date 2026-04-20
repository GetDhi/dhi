package content

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"dhi/internal/permissions"
	"dhi/internal/schema"
)

type ReviewThreadAnchor struct {
	Kind  string `json:"kind"`
	From  int    `json:"from"`
	To    int    `json:"to"`
	Quote string `json:"quote"`
}

type ReviewSuggestionPayload struct {
	Kind    string `json:"kind"`
	Scope   string `json:"scope"`
	Style   string `json:"style"`
	Enabled *bool  `json:"enabled,omitempty"`
	Level   int    `json:"level,omitempty"`
	Href    string `json:"href,omitempty"`
}

type ReviewThread struct {
	ID                      string                   `json:"id"`
	SpaceID                 string                   `json:"space_id"`
	CollectionID            string                   `json:"collection_id"`
	EntryID                 string                   `json:"entry_id"`
	FieldName               string                   `json:"field_name,omitempty"`
	Locale                  string                   `json:"locale,omitempty"`
	Anchor                  *ReviewThreadAnchor      `json:"anchor,omitempty"`
	SuggestionKind          string                   `json:"suggestion_kind,omitempty"`
	SuggestedText           string                   `json:"suggested_text,omitempty"`
	SuggestionPayload       *ReviewSuggestionPayload `json:"suggestion_payload,omitempty"`
	SuggestionAppliedBy     string                   `json:"suggestion_applied_by,omitempty"`
	SuggestionAppliedByName string                   `json:"suggestion_applied_by_name,omitempty"`
	SuggestionAppliedAt     *time.Time               `json:"suggestion_applied_at,omitempty"`
	Status                  string                   `json:"status"`
	CreatedBy               string                   `json:"created_by"`
	CreatedByName           string                   `json:"created_by_name"`
	ResolvedBy              string                   `json:"resolved_by,omitempty"`
	ResolvedByName          string                   `json:"resolved_by_name,omitempty"`
	ResolvedAt              *time.Time               `json:"resolved_at,omitempty"`
	CreatedAt               time.Time                `json:"created_at"`
	UpdatedAt               time.Time                `json:"updated_at"`
	Messages                []ReviewThreadMessage    `json:"messages,omitempty"`
}

type ReviewThreadMessage struct {
	ID        string    `json:"id"`
	ThreadID  string    `json:"thread_id"`
	UserID    string    `json:"user_id"`
	UserName  string    `json:"user_name"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateReviewThreadInput struct {
	FieldName         string                   `json:"field_name"`
	Locale            string                   `json:"locale"`
	Anchor            *ReviewThreadAnchor      `json:"anchor"`
	SuggestionKind    string                   `json:"suggestion_kind"`
	SuggestedText     string                   `json:"suggested_text"`
	SuggestionPayload *ReviewSuggestionPayload `json:"suggestion_payload"`
	Body              string                   `json:"body"`
}

type AddReviewThreadMessageInput struct {
	Body string `json:"body"`
}

type UpdateReviewThreadInput struct {
	Status            string `json:"status"`
	SuggestionApplied *bool  `json:"suggestion_applied,omitempty"`
}

func (s *Service) ListReviewThreads(ctx context.Context, userID, spaceSlug, collectionName, entryID, role string) ([]ReviewThread, error) {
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
SELECT t.id, t.space_id, t.collection_id, t.entry_id, COALESCE(t.field_name, ''), COALESCE(t.locale, ''), COALESCE(t.anchor_json::text, ''), COALESCE(t.suggestion_kind, ''), COALESCE(t.suggested_text, ''), COALESCE(t.suggestion_payload_json::text, ''), COALESCE(t.suggestion_applied_by, ''), COALESCE(suggestion_applier.name, ''), t.suggestion_applied_at, t.status,
       t.created_by, creator.name, COALESCE(t.resolved_by, ''), COALESCE(resolver.name, ''), t.resolved_at,
       t.created_at, t.updated_at
FROM review_threads t
JOIN users creator ON creator.id = t.created_by
LEFT JOIN users resolver ON resolver.id = t.resolved_by
LEFT JOIN users suggestion_applier ON suggestion_applier.id = t.suggestion_applied_by
WHERE t.entry_id = $1 AND t.space_id = $2 AND t.collection_id = $3
ORDER BY CASE WHEN t.status = 'open' THEN 0 ELSE 1 END, t.updated_at DESC, t.created_at DESC;
`, entryID, cc.Space.ID, cc.Collection.ID)
	if err != nil {
		return nil, fmt.Errorf("list review threads: %w", err)
	}
	defer rows.Close()

	threads := []ReviewThread{}
	visibleThreadIDs := make([]string, 0)
	for rows.Next() {
		var thread ReviewThread
		var anchorJSON string
		var suggestionPayloadJSON string
		if err := rows.Scan(
			&thread.ID,
			&thread.SpaceID,
			&thread.CollectionID,
			&thread.EntryID,
			&thread.FieldName,
			&thread.Locale,
			&anchorJSON,
			&thread.SuggestionKind,
			&thread.SuggestedText,
			&suggestionPayloadJSON,
			&thread.SuggestionAppliedBy,
			&thread.SuggestionAppliedByName,
			&thread.SuggestionAppliedAt,
			&thread.Status,
			&thread.CreatedBy,
			&thread.CreatedByName,
			&thread.ResolvedBy,
			&thread.ResolvedByName,
			&thread.ResolvedAt,
			&thread.CreatedAt,
			&thread.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan review thread: %w", err)
		}
		thread.Anchor, err = parseReviewThreadAnchorJSON(anchorJSON)
		if err != nil {
			return nil, err
		}
		thread.SuggestionPayload, err = parseReviewSuggestionPayloadJSON(suggestionPayloadJSON)
		if err != nil {
			return nil, err
		}
		if !reviewThreadVisibleToRole(cc.Collection, roleDef, thread.FieldName) {
			continue
		}
		thread.Messages = []ReviewThreadMessage{}
		threads = append(threads, thread)
		visibleThreadIDs = append(visibleThreadIDs, thread.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate review threads: %w", err)
	}
	if len(threads) == 0 {
		return threads, nil
	}

	messagesByThread, err := s.reviewThreadMessages(ctx, visibleThreadIDs)
	if err != nil {
		return nil, err
	}
	for i := range threads {
		threads[i].Messages = messagesByThread[threads[i].ID]
	}
	return threads, nil
}

func (s *Service) CreateReviewThread(ctx context.Context, userID, spaceSlug, collectionName, entryID string, input CreateReviewThreadInput, role string) (ReviewThread, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return ReviewThread{}, err
	}
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	if !roleDef.Capabilities.ReviewEntries || !s.collectionActionAllowed(roleDef, cc.Collection.Name, "read") {
		return ReviewThread{}, ErrForbidden
	}
	if _, err := s.GetEntry(ctx, userID, spaceSlug, collectionName, entryID, ""); err != nil {
		return ReviewThread{}, err
	}

	fieldName, locale, anchor, body, suggestionKind, suggestedText, suggestionPayload, err := validateReviewThreadInput(
		cc,
		roleDef,
		input.FieldName,
		input.Locale,
		input.Anchor,
		input.Body,
		input.SuggestionKind,
		input.SuggestedText,
		input.SuggestionPayload,
	)
	if err != nil {
		return ReviewThread{}, err
	}

	threadID, err := randomID("rth")
	if err != nil {
		return ReviewThread{}, err
	}
	messageID, err := randomID("rtm")
	if err != nil {
		return ReviewThread{}, err
	}
	now := time.Now().UTC()
	anchorJSON, err := reviewThreadAnchorJSON(anchor)
	if err != nil {
		return ReviewThread{}, err
	}
	suggestionPayloadJSON, err := reviewSuggestionPayloadJSON(suggestionPayload)
	if err != nil {
		return ReviewThread{}, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ReviewThread{}, fmt.Errorf("begin review thread transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
INSERT INTO review_threads (id, space_id, collection_id, entry_id, field_name, locale, anchor_json, suggestion_kind, suggested_text, suggestion_payload_json, status, created_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, NULLIF($5, ''), NULLIF($6, ''), $7, NULLIF($8, ''), $9, $10, 'open', $11, $12, $12);
`, threadID, cc.Space.ID, cc.Collection.ID, entryID, fieldName, locale, anchorJSON, suggestionKind, suggestedText, suggestionPayloadJSON, userID, now); err != nil {
		return ReviewThread{}, fmt.Errorf("insert review thread: %w", err)
	}
	if body != "" {
		if _, err := tx.ExecContext(ctx, `
INSERT INTO review_thread_messages (id, thread_id, user_id, body, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $5);
`, messageID, threadID, userID, body, now); err != nil {
			return ReviewThread{}, fmt.Errorf("insert review thread message: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return ReviewThread{}, fmt.Errorf("commit review thread transaction: %w", err)
	}

	return s.GetReviewThread(ctx, userID, spaceSlug, collectionName, entryID, threadID, role)
}

func (s *Service) GetReviewThread(ctx context.Context, userID, spaceSlug, collectionName, entryID, threadID, role string) (ReviewThread, error) {
	threads, err := s.ListReviewThreads(ctx, userID, spaceSlug, collectionName, entryID, role)
	if err != nil {
		return ReviewThread{}, err
	}
	for _, thread := range threads {
		if thread.ID == threadID {
			return thread, nil
		}
	}
	return ReviewThread{}, ErrNotFound
}

func (s *Service) AddReviewThreadMessage(ctx context.Context, userID, spaceSlug, collectionName, entryID, threadID string, input AddReviewThreadMessageInput, role string) (ReviewThread, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return ReviewThread{}, err
	}
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	if !roleDef.Capabilities.ReviewEntries || !s.collectionActionAllowed(roleDef, cc.Collection.Name, "read") {
		return ReviewThread{}, ErrForbidden
	}

	thread, err := s.reviewThreadRecord(ctx, cc, roleDef, entryID, threadID)
	if err != nil {
		return ReviewThread{}, err
	}
	if thread.Status != "open" {
		return ReviewThread{}, fmt.Errorf("%w: review thread is resolved", ErrInvalid)
	}
	body := strings.TrimSpace(input.Body)
	if body == "" {
		return ReviewThread{}, fmt.Errorf("%w: review reply body is required", ErrInvalid)
	}

	messageID, err := randomID("rtm")
	if err != nil {
		return ReviewThread{}, err
	}
	now := time.Now().UTC()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ReviewThread{}, fmt.Errorf("begin review reply transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
INSERT INTO review_thread_messages (id, thread_id, user_id, body, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $5);
`, messageID, threadID, userID, body, now); err != nil {
		return ReviewThread{}, fmt.Errorf("insert review reply: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
UPDATE review_threads
SET updated_at = $2
WHERE id = $1;
`, threadID, now); err != nil {
		return ReviewThread{}, fmt.Errorf("touch review thread: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return ReviewThread{}, fmt.Errorf("commit review reply transaction: %w", err)
	}

	return s.GetReviewThread(ctx, userID, spaceSlug, collectionName, entryID, threadID, role)
}

func (s *Service) UpdateReviewThread(ctx context.Context, userID, spaceSlug, collectionName, entryID, threadID string, input UpdateReviewThreadInput, role string) (ReviewThread, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return ReviewThread{}, err
	}
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	if !s.collectionActionAllowed(roleDef, cc.Collection.Name, "read") {
		return ReviewThread{}, ErrForbidden
	}
	thread, err := s.reviewThreadRecord(ctx, cc, roleDef, entryID, threadID)
	if err != nil {
		return ReviewThread{}, err
	}

	status := strings.TrimSpace(strings.ToLower(input.Status))
	updateStatus := status != ""
	if updateStatus && status != "open" && status != "resolved" {
		return ReviewThread{}, fmt.Errorf("%w: review thread status must be open or resolved", ErrInvalid)
	}
	updateSuggestionApplied := input.SuggestionApplied != nil
	if !updateStatus && !updateSuggestionApplied {
		return ReviewThread{}, fmt.Errorf("%w: no review thread changes requested", ErrInvalid)
	}
	if updateStatus && !roleDef.Capabilities.ResolveReviews {
		return ReviewThread{}, ErrForbidden
	}
	if updateSuggestionApplied && !reviewThreadHasSuggestion(thread) {
		return ReviewThread{}, fmt.Errorf("%w: only suggestion threads can be marked applied", ErrInvalid)
	}
	if updateSuggestionApplied && !s.collectionActionAllowed(roleDef, cc.Collection.Name, "update") && !roleDef.Capabilities.ReviewEntries {
		return ReviewThread{}, ErrForbidden
	}

	now := time.Now().UTC()
	if updateSuggestionApplied {
		if *input.SuggestionApplied {
			if _, err := s.db.ExecContext(ctx, `
UPDATE review_threads
SET suggestion_applied_by = $2, suggestion_applied_at = $3, updated_at = $3
WHERE id = $1;
`, threadID, userID, now); err != nil {
				return ReviewThread{}, fmt.Errorf("mark review suggestion applied: %w", err)
			}
		} else {
			if _, err := s.db.ExecContext(ctx, `
UPDATE review_threads
SET suggestion_applied_by = NULL, suggestion_applied_at = NULL, updated_at = $2
WHERE id = $1;
`, threadID, now); err != nil {
				return ReviewThread{}, fmt.Errorf("clear review suggestion applied state: %w", err)
			}
		}
	}
	if updateStatus && status == "resolved" {
		if _, err := s.db.ExecContext(ctx, `
UPDATE review_threads
SET status = 'resolved', resolved_by = $2, resolved_at = $3, updated_at = $3
WHERE id = $1;
`, threadID, userID, now); err != nil {
			return ReviewThread{}, fmt.Errorf("resolve review thread: %w", err)
		}
	} else if updateStatus && status == "open" {
		if _, err := s.db.ExecContext(ctx, `
UPDATE review_threads
SET status = 'open', resolved_by = NULL, resolved_at = NULL, updated_at = $2
WHERE id = $1;
`, threadID, now); err != nil {
			return ReviewThread{}, fmt.Errorf("reopen review thread: %w", err)
		}
	}

	return s.GetReviewThread(ctx, userID, spaceSlug, collectionName, entryID, threadID, role)
}

func validateReviewThreadInput(
	cc CollectionContext,
	roleDef permissions.RoleDefinition,
	fieldName,
	locale string,
	anchor *ReviewThreadAnchor,
	body,
	suggestionKind,
	suggestedText string,
	suggestionPayload *ReviewSuggestionPayload,
) (string, string, *ReviewThreadAnchor, string, string, string, *ReviewSuggestionPayload, error) {
	fieldName = strings.TrimSpace(fieldName)
	field := schema.FieldDefinition{}
	fieldFound := false
	if fieldName != "" {
		var ok bool
		field, ok = collectionFieldByName(cc.Collection, fieldName)
		if !ok {
			return "", "", nil, "", "", "", nil, fmt.Errorf("%w: unknown field %s", ErrInvalid, fieldName)
		}
		fieldFound = true
		if !fieldAllowsRead(field, cc.Collection.Name, roleDef) {
			return "", "", nil, "", "", "", nil, ErrForbidden
		}
	}
	body = strings.TrimSpace(body)
	suggestionKind = strings.TrimSpace(strings.ToLower(suggestionKind))
	var err error
	suggestionPayload, err = normalizeReviewSuggestionPayload(suggestionPayload)
	if err != nil {
		return "", "", nil, "", "", "", nil, err
	}
	if suggestionKind == "" {
		switch {
		case suggestionPayload != nil:
			suggestionKind = "format"
		case anchor != nil && suggestedText != "":
			if anchor.From == anchor.To {
				suggestionKind = "insert"
			} else {
				suggestionKind = "replace"
			}
		}
	}
	switch suggestionKind {
	case "", "insert", "replace", "delete", "format":
	default:
		return "", "", nil, "", "", "", nil, fmt.Errorf("%w: unsupported suggestion kind %s", ErrInvalid, suggestionKind)
	}
	if body == "" && suggestionKind == "" {
		return "", "", nil, "", "", "", nil, fmt.Errorf("%w: review thread body is required", ErrInvalid)
	}
	if suggestionKind != "" && body != "" {
		return "", "", nil, "", "", "", nil, fmt.Errorf("%w: suggestions and comments must be created separately", ErrInvalid)
	}
	if suggestedText != "" && suggestionPayload != nil {
		return "", "", nil, "", "", "", nil, fmt.Errorf("%w: suggestion threads can only include one suggestion payload", ErrInvalid)
	}
	if anchor != nil {
		if !fieldFound {
			return "", "", nil, "", "", "", nil, fmt.Errorf("%w: anchored review threads require a field", ErrInvalid)
		}
		if field.Type != "document" {
			return "", "", nil, "", "", "", nil, fmt.Errorf("%w: review anchors are only supported on document fields", ErrInvalid)
		}
		anchor, err = normalizeReviewThreadAnchor(anchor)
		if err != nil {
			return "", "", nil, "", "", "", nil, err
		}
	} else if suggestionKind != "" || suggestedText != "" || suggestionPayload != nil {
		return "", "", nil, "", "", "", nil, fmt.Errorf("%w: suggestions require an anchored selection", ErrInvalid)
	}
	switch suggestionKind {
	case "insert":
		if anchor == nil || anchor.From != anchor.To {
			return "", "", nil, "", "", "", nil, fmt.Errorf("%w: insert suggestions require a collapsed cursor position", ErrInvalid)
		}
		if suggestedText == "" {
			return "", "", nil, "", "", "", nil, fmt.Errorf("%w: insert suggestions require replacement text", ErrInvalid)
		}
	case "replace":
		if anchor == nil || anchor.To <= anchor.From {
			return "", "", nil, "", "", "", nil, fmt.Errorf("%w: replace suggestions require a text selection", ErrInvalid)
		}
		if suggestedText == "" {
			return "", "", nil, "", "", "", nil, fmt.Errorf("%w: replace suggestions require replacement text", ErrInvalid)
		}
	case "delete":
		if anchor == nil || anchor.To <= anchor.From {
			return "", "", nil, "", "", "", nil, fmt.Errorf("%w: delete suggestions require a text selection", ErrInvalid)
		}
		if suggestedText != "" {
			return "", "", nil, "", "", "", nil, fmt.Errorf("%w: delete suggestions cannot include replacement text", ErrInvalid)
		}
	case "format":
		if suggestionPayload == nil {
			return "", "", nil, "", "", "", nil, fmt.Errorf("%w: format suggestions require a payload", ErrInvalid)
		}
		if suggestedText != "" {
			return "", "", nil, "", "", "", nil, fmt.Errorf("%w: format suggestions cannot include replacement text", ErrInvalid)
		}
	case "":
		if suggestedText != "" || suggestionPayload != nil {
			return "", "", nil, "", "", "", nil, fmt.Errorf("%w: suggestions must declare a suggestion kind", ErrInvalid)
		}
	}
	if len([]rune(suggestedText)) > 2000 {
		return "", "", nil, "", "", "", nil, fmt.Errorf("%w: suggested replacement is too long", ErrInvalid)
	}
	locale = strings.TrimSpace(strings.ToLower(locale))
	if !fieldFound || !field.Localized {
		return fieldName, "", anchor, body, suggestionKind, suggestedText, suggestionPayload, nil
	}
	if !cc.Collection.Schema.Localized {
		return "", "", nil, "", "", "", nil, fmt.Errorf("%w: localized review threads require a localized collection", ErrInvalid)
	}
	if locale == "" {
		return "", "", nil, "", "", "", nil, fmt.Errorf("%w: localized review threads require a locale", ErrInvalid)
	}
	config := localizationConfig(cc.Space)
	for _, item := range config.Locales {
		if item.Code == locale {
			return fieldName, locale, anchor, body, suggestionKind, suggestedText, suggestionPayload, nil
		}
	}
	return "", "", nil, "", "", "", nil, fmt.Errorf("%w: unsupported locale %s", ErrInvalid, locale)
}

func collectionFieldByName(collection schema.Collection, fieldName string) (schema.FieldDefinition, bool) {
	for _, field := range collection.Schema.Fields {
		if field.Name == fieldName {
			return field, true
		}
	}
	return schema.FieldDefinition{}, false
}

func reviewThreadVisibleToRole(collection schema.Collection, roleDef permissions.RoleDefinition, fieldName string) bool {
	if strings.TrimSpace(fieldName) == "" {
		return true
	}
	field, ok := collectionFieldByName(collection, fieldName)
	if !ok {
		return false
	}
	return fieldAllowsRead(field, collection.Name, roleDef)
}

func (s *Service) reviewThreadRecord(ctx context.Context, cc CollectionContext, roleDef permissions.RoleDefinition, entryID, threadID string) (ReviewThread, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT t.id, t.space_id, t.collection_id, t.entry_id, COALESCE(t.field_name, ''), COALESCE(t.locale, ''), t.status,
       COALESCE(t.anchor_json::text, ''), COALESCE(t.suggestion_kind, ''), COALESCE(t.suggested_text, ''), COALESCE(t.suggestion_payload_json::text, ''), COALESCE(t.suggestion_applied_by, ''), COALESCE(suggestion_applier.name, ''), t.suggestion_applied_at, t.created_by, creator.name, COALESCE(t.resolved_by, ''), COALESCE(resolver.name, ''), t.resolved_at,
       t.created_at, t.updated_at
FROM review_threads t
JOIN users creator ON creator.id = t.created_by
LEFT JOIN users resolver ON resolver.id = t.resolved_by
LEFT JOIN users suggestion_applier ON suggestion_applier.id = t.suggestion_applied_by
WHERE t.id = $1 AND t.entry_id = $2 AND t.space_id = $3 AND t.collection_id = $4;
`, threadID, entryID, cc.Space.ID, cc.Collection.ID)

	var thread ReviewThread
	var anchorJSON string
	var suggestionPayloadJSON string
	if err := row.Scan(
		&thread.ID,
		&thread.SpaceID,
		&thread.CollectionID,
		&thread.EntryID,
		&thread.FieldName,
		&thread.Locale,
		&thread.Status,
		&anchorJSON,
		&thread.SuggestionKind,
		&thread.SuggestedText,
		&suggestionPayloadJSON,
		&thread.SuggestionAppliedBy,
		&thread.SuggestionAppliedByName,
		&thread.SuggestionAppliedAt,
		&thread.CreatedBy,
		&thread.CreatedByName,
		&thread.ResolvedBy,
		&thread.ResolvedByName,
		&thread.ResolvedAt,
		&thread.CreatedAt,
		&thread.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ReviewThread{}, ErrNotFound
		}
		return ReviewThread{}, fmt.Errorf("load review thread: %w", err)
	}
	anchor, parseErr := parseReviewThreadAnchorJSON(anchorJSON)
	if parseErr != nil {
		return ReviewThread{}, parseErr
	}
	thread.Anchor = anchor
	thread.SuggestionPayload, parseErr = parseReviewSuggestionPayloadJSON(suggestionPayloadJSON)
	if parseErr != nil {
		return ReviewThread{}, parseErr
	}
	if !reviewThreadVisibleToRole(cc.Collection, roleDef, thread.FieldName) {
		return ReviewThread{}, ErrForbidden
	}
	return thread, nil
}

func reviewThreadHasSuggestion(thread ReviewThread) bool {
	return strings.TrimSpace(thread.SuggestionKind) != "" || thread.SuggestionPayload != nil || thread.SuggestedText != ""
}

func (s *Service) reviewThreadMessages(ctx context.Context, threadIDs []string) (map[string][]ReviewThreadMessage, error) {
	if len(threadIDs) == 0 {
		return map[string][]ReviewThreadMessage{}, nil
	}

	args := make([]any, 0, len(threadIDs))
	placeholders := make([]string, 0, len(threadIDs))
	for i, id := range threadIDs {
		args = append(args, id)
		placeholders = append(placeholders, fmt.Sprintf("$%d", i+1))
	}

	rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`
SELECT m.id, m.thread_id, m.user_id, u.name, m.body, m.created_at, m.updated_at
FROM review_thread_messages m
JOIN users u ON u.id = m.user_id
WHERE m.thread_id IN (%s)
ORDER BY m.created_at ASC;
`, strings.Join(placeholders, ", ")), args...)
	if err != nil {
		return nil, fmt.Errorf("list review thread messages: %w", err)
	}
	defer rows.Close()

	out := map[string][]ReviewThreadMessage{}
	for rows.Next() {
		var message ReviewThreadMessage
		if err := rows.Scan(
			&message.ID,
			&message.ThreadID,
			&message.UserID,
			&message.UserName,
			&message.Body,
			&message.CreatedAt,
			&message.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan review thread message: %w", err)
		}
		out[message.ThreadID] = append(out[message.ThreadID], message)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate review thread messages: %w", err)
	}
	return out, nil
}

func normalizeReviewThreadAnchor(anchor *ReviewThreadAnchor) (*ReviewThreadAnchor, error) {
	if anchor == nil {
		return nil, nil
	}
	normalized := &ReviewThreadAnchor{
		Kind:  strings.TrimSpace(strings.ToLower(anchor.Kind)),
		From:  anchor.From,
		To:    anchor.To,
		Quote: strings.TrimSpace(anchor.Quote),
	}
	if normalized.Kind == "" {
		normalized.Kind = "text_selection"
	}
	if normalized.Kind != "text_selection" {
		return nil, fmt.Errorf("%w: unsupported review anchor kind %s", ErrInvalid, normalized.Kind)
	}
	if normalized.From < 1 {
		return nil, fmt.Errorf("%w: review anchor start must be at least 1", ErrInvalid)
	}
	if normalized.To < normalized.From {
		return nil, fmt.Errorf("%w: review anchor end must not be before start", ErrInvalid)
	}
	if normalized.To-normalized.From > 4000 {
		return nil, fmt.Errorf("%w: review anchor selection is too large", ErrInvalid)
	}
	if normalized.To > normalized.From && normalized.Quote == "" {
		return nil, fmt.Errorf("%w: review anchor quote is required", ErrInvalid)
	}
	if len([]rune(normalized.Quote)) > 500 {
		return nil, fmt.Errorf("%w: review anchor quote is too long", ErrInvalid)
	}
	return normalized, nil
}

func reviewThreadAnchorJSON(anchor *ReviewThreadAnchor) ([]byte, error) {
	normalized, err := normalizeReviewThreadAnchor(anchor)
	if err != nil {
		return nil, err
	}
	if normalized == nil {
		return nil, nil
	}
	payload, err := json.Marshal(normalized)
	if err != nil {
		return nil, fmt.Errorf("marshal review thread anchor: %w", err)
	}
	return payload, nil
}

func parseReviewThreadAnchorJSON(raw string) (*ReviewThreadAnchor, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	var anchor ReviewThreadAnchor
	if err := json.Unmarshal([]byte(raw), &anchor); err != nil {
		return nil, fmt.Errorf("parse review thread anchor: %w", err)
	}
	normalized, err := normalizeReviewThreadAnchor(&anchor)
	if err != nil {
		return nil, err
	}
	return normalized, nil
}

func normalizeReviewSuggestionPayload(payload *ReviewSuggestionPayload) (*ReviewSuggestionPayload, error) {
	if payload == nil {
		return nil, nil
	}
	normalized := &ReviewSuggestionPayload{
		Kind:  strings.TrimSpace(strings.ToLower(payload.Kind)),
		Scope: strings.TrimSpace(strings.ToLower(payload.Scope)),
		Style: strings.TrimSpace(strings.ToLower(payload.Style)),
		Level: payload.Level,
		Href:  strings.TrimSpace(payload.Href),
	}
	if payload.Enabled != nil {
		value := *payload.Enabled
		normalized.Enabled = &value
	}
	if normalized.Kind == "" {
		normalized.Kind = "format_change"
	}
	if normalized.Kind != "format_change" {
		return nil, fmt.Errorf("%w: unsupported suggestion payload kind %s", ErrInvalid, normalized.Kind)
	}
	switch normalized.Scope {
	case "inline":
		switch normalized.Style {
		case "bold", "italic", "underline", "strike", "inline_code", "link":
		default:
			return nil, fmt.Errorf("%w: unsupported inline suggestion style %s", ErrInvalid, normalized.Style)
		}
		if normalized.Enabled == nil {
			return nil, fmt.Errorf("%w: inline suggestions must declare whether the style is applied", ErrInvalid)
		}
		if normalized.Style == "link" {
			if *normalized.Enabled {
				if normalized.Href == "" {
					return nil, fmt.Errorf("%w: link suggestions require a URL", ErrInvalid)
				}
			} else {
				normalized.Href = ""
			}
		} else {
			normalized.Href = ""
		}
		normalized.Level = 0
	case "block":
		switch normalized.Style {
		case "paragraph", "heading", "bullet_list", "ordered_list", "task_list", "blockquote", "code_block":
		default:
			return nil, fmt.Errorf("%w: unsupported block suggestion style %s", ErrInvalid, normalized.Style)
		}
		if normalized.Style == "heading" {
			if normalized.Level < 1 || normalized.Level > 3 {
				return nil, fmt.Errorf("%w: heading suggestions require a level between 1 and 3", ErrInvalid)
			}
		} else {
			normalized.Level = 0
		}
		normalized.Enabled = nil
		normalized.Href = ""
	default:
		return nil, fmt.Errorf("%w: unsupported suggestion payload scope %s", ErrInvalid, normalized.Scope)
	}
	return normalized, nil
}

func reviewSuggestionPayloadJSON(payload *ReviewSuggestionPayload) ([]byte, error) {
	normalized, err := normalizeReviewSuggestionPayload(payload)
	if err != nil {
		return nil, err
	}
	if normalized == nil {
		return nil, nil
	}
	raw, err := json.Marshal(normalized)
	if err != nil {
		return nil, fmt.Errorf("marshal review suggestion payload: %w", err)
	}
	return raw, nil
}

func parseReviewSuggestionPayloadJSON(raw string) (*ReviewSuggestionPayload, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	var payload ReviewSuggestionPayload
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return nil, fmt.Errorf("parse review suggestion payload: %w", err)
	}
	normalized, err := normalizeReviewSuggestionPayload(&payload)
	if err != nil {
		return nil, err
	}
	return normalized, nil
}
