package collaboration

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

type DocumentState struct {
	Key            string    `json:"key"`
	CollectionName string    `json:"collection_name"`
	EntryID        string    `json:"entry_id"`
	FieldName      string    `json:"field_name"`
	Locale         string    `json:"locale,omitempty"`
	Shared         bool      `json:"shared"`
	Version        int       `json:"version"`
	Document       any       `json:"document"`
	UpdatedBy      string    `json:"updated_by,omitempty"`
	UpdatedByName  string    `json:"updated_by_name,omitempty"`
	UpdatedAt      time.Time `json:"updated_at"`
	CreatedAt      time.Time `json:"created_at"`
}

type DocumentStateNotice struct {
	Key            string    `json:"key"`
	CollectionName string    `json:"collection_name"`
	EntryID        string    `json:"entry_id"`
	FieldName      string    `json:"field_name"`
	Locale         string    `json:"locale,omitempty"`
	Shared         bool      `json:"shared"`
	Version        int       `json:"version"`
	UpdatedBy      string    `json:"updated_by,omitempty"`
	UpdatedByName  string    `json:"updated_by_name,omitempty"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type DocumentStateCollectionSummary struct {
	CollectionName string `json:"collection_name"`
	Count          int    `json:"count"`
}

type DocumentStateSummary struct {
	PersistedCount int                              `json:"persisted_count"`
	Collections    []DocumentStateCollectionSummary `json:"collections"`
	Recent         []DocumentStateNotice            `json:"recent"`
}

type PutDocumentStateInput struct {
	SpaceID        string
	CollectionName string
	EntryID        string
	FieldName      string
	Locale         string
	Document       any
	UpdatedBy      ActorSummary
}

func normalizeDocumentSessionLocale(locale string) string {
	return strings.TrimSpace(locale)
}

func documentSessionKey(entryID, fieldName, locale string) string {
	normalizedLocale := normalizeDocumentSessionLocale(locale)
	if normalizedLocale == "" {
		normalizedLocale = "shared"
	}
	return entryID + ":" + fieldName + ":" + normalizedLocale
}

func (state DocumentState) Notice() DocumentStateNotice {
	return DocumentStateNotice{
		Key:            state.Key,
		CollectionName: state.CollectionName,
		EntryID:        state.EntryID,
		FieldName:      state.FieldName,
		Locale:         state.Locale,
		Shared:         state.Shared,
		Version:        state.Version,
		UpdatedBy:      state.UpdatedBy,
		UpdatedByName:  state.UpdatedByName,
		UpdatedAt:      state.UpdatedAt,
	}
}

func (s *Service) GetDocumentState(ctx context.Context, spaceID, collectionName, entryID, fieldName, locale string) (DocumentState, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT dcs.collection_name,
       dcs.entry_id,
       dcs.field_name,
       dcs.locale,
       dcs.session_key,
       dcs.document,
       dcs.version,
       COALESCE(dcs.updated_by, ''),
       COALESCE(u.name, ''),
       dcs.updated_at,
       dcs.created_at
FROM document_collaboration_sessions dcs
LEFT JOIN users u ON u.id = dcs.updated_by
WHERE dcs.space_id = $1
  AND dcs.collection_name = $2
  AND dcs.entry_id = $3
  AND dcs.field_name = $4
  AND dcs.locale = $5
LIMIT 1;
`, spaceID, collectionName, entryID, fieldName, normalizeDocumentSessionLocale(locale))
	return scanDocumentState(row)
}

func (s *Service) SaveDocumentState(ctx context.Context, input PutDocumentStateInput) (DocumentState, error) {
	documentJSON, err := json.Marshal(input.Document)
	if err != nil {
		return DocumentState{}, fmt.Errorf("marshal document session state: %w", err)
	}
	locale := normalizeDocumentSessionLocale(input.Locale)
	sessionKey := documentSessionKey(input.EntryID, input.FieldName, locale)
	now := time.Now().UTC()
	row := s.db.QueryRowContext(ctx, `
INSERT INTO document_collaboration_sessions (
  space_id,
  collection_name,
  entry_id,
  field_name,
  locale,
  session_key,
  document,
  version,
  updated_by,
  updated_at,
  created_at
) VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, 1, $8, $9, $9)
ON CONFLICT (space_id, collection_name, entry_id, field_name, locale)
DO UPDATE SET
  session_key = EXCLUDED.session_key,
  document = EXCLUDED.document,
  version = document_collaboration_sessions.version + 1,
  updated_by = EXCLUDED.updated_by,
  updated_at = EXCLUDED.updated_at
RETURNING collection_name,
          entry_id,
          field_name,
          locale,
          session_key,
          document,
          version,
          COALESCE(updated_by, ''),
          COALESCE((SELECT name FROM users WHERE id = updated_by), ''),
          updated_at,
          created_at;
`, input.SpaceID, input.CollectionName, input.EntryID, input.FieldName, locale, sessionKey, string(documentJSON), input.UpdatedBy.UserID, now)
	state, err := scanDocumentState(row)
	if err != nil {
		return DocumentState{}, err
	}
	settings, settingsErr := s.loadSettingsBySpaceID(ctx, input.SpaceID)
	if settingsErr == nil && settings.RealtimeEnabled {
		s.broadcast(input.SpaceID, EventEnvelope{
			Type:       "document.session.updated",
			SpaceID:    input.SpaceID,
			EntryID:    input.EntryID,
			OccurredAt: state.UpdatedAt,
			Actor:      &input.UpdatedBy,
			Payload: map[string]any{
				"state": state.Notice(),
			},
		})
	}
	return state, nil
}

func (s *Service) ListDocumentStates(ctx context.Context, spaceID, collectionName string, entryIDs []string) ([]DocumentState, error) {
	if strings.TrimSpace(spaceID) == "" || strings.TrimSpace(collectionName) == "" || len(entryIDs) == 0 {
		return []DocumentState{}, nil
	}

	placeholders := make([]string, 0, len(entryIDs))
	args := make([]any, 0, len(entryIDs)+2)
	args = append(args, spaceID, collectionName)
	for _, entryID := range entryIDs {
		trimmed := strings.TrimSpace(entryID)
		if trimmed == "" {
			continue
		}
		args = append(args, trimmed)
		placeholders = append(placeholders, fmt.Sprintf("$%d", len(args)))
	}
	if len(placeholders) == 0 {
		return []DocumentState{}, nil
	}

	rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`
SELECT dcs.collection_name,
       dcs.entry_id,
       dcs.field_name,
       dcs.locale,
       dcs.session_key,
       dcs.document,
       dcs.version,
       COALESCE(dcs.updated_by, ''),
       COALESCE(u.name, ''),
       dcs.updated_at,
       dcs.created_at
FROM document_collaboration_sessions dcs
LEFT JOIN users u ON u.id = dcs.updated_by
WHERE dcs.space_id = $1
  AND dcs.collection_name = $2
  AND dcs.entry_id IN (%s)
ORDER BY dcs.updated_at DESC;
`, strings.Join(placeholders, ", ")), args...)
	if err != nil {
		return nil, fmt.Errorf("list document session states: %w", err)
	}
	defer rows.Close()

	states := make([]DocumentState, 0)
	for rows.Next() {
		state, err := scanDocumentState(rows)
		if err != nil {
			return nil, err
		}
		states = append(states, state)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate document session states: %w", err)
	}
	return states, nil
}

func (s *Service) ListDocumentStateNotices(ctx context.Context, spaceID string, allowedCollections []string) ([]DocumentStateNotice, error) {
	if strings.TrimSpace(spaceID) == "" {
		return []DocumentStateNotice{}, nil
	}

	args := []any{spaceID}
	clauses := []string{"dcs.space_id = $1"}
	if len(allowedCollections) > 0 {
		placeholders := make([]string, 0, len(allowedCollections))
		for _, collectionName := range allowedCollections {
			trimmed := strings.TrimSpace(collectionName)
			if trimmed == "" {
				continue
			}
			args = append(args, trimmed)
			placeholders = append(placeholders, fmt.Sprintf("$%d", len(args)))
		}
		if len(placeholders) == 0 {
			return []DocumentStateNotice{}, nil
		}
		clauses = append(clauses, fmt.Sprintf("dcs.collection_name IN (%s)", strings.Join(placeholders, ", ")))
	}

	rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`
SELECT dcs.collection_name,
       dcs.entry_id,
       dcs.field_name,
       dcs.locale,
       dcs.session_key,
       dcs.version,
       COALESCE(dcs.updated_by, ''),
       COALESCE(u.name, ''),
       dcs.updated_at
FROM document_collaboration_sessions dcs
LEFT JOIN users u ON u.id = dcs.updated_by
WHERE %s
ORDER BY dcs.updated_at DESC;
`, strings.Join(clauses, " AND ")), args...)
	if err != nil {
		return nil, fmt.Errorf("list document session state notices: %w", err)
	}
	defer rows.Close()

	notices := make([]DocumentStateNotice, 0)
	for rows.Next() {
		notice, err := scanDocumentStateNotice(rows)
		if err != nil {
			return nil, err
		}
		notices = append(notices, notice)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate document session state notices: %w", err)
	}
	return notices, nil
}

func summarizeDocumentStateNotices(notices []DocumentStateNotice, limit int) DocumentStateSummary {
	summary := DocumentStateSummary{
		PersistedCount: len(notices),
		Collections:    []DocumentStateCollectionSummary{},
		Recent:         []DocumentStateNotice{},
	}
	if len(notices) == 0 {
		return summary
	}

	if limit <= 0 || limit > len(notices) {
		limit = len(notices)
	}
	summary.Recent = append(summary.Recent, notices[:limit]...)

	counts := map[string]int{}
	for _, notice := range notices {
		counts[notice.CollectionName]++
	}
	collections := make([]DocumentStateCollectionSummary, 0, len(counts))
	for collectionName, count := range counts {
		collections = append(collections, DocumentStateCollectionSummary{
			CollectionName: collectionName,
			Count:          count,
		})
	}
	sort.Slice(collections, func(left, right int) bool {
		if collections[left].Count != collections[right].Count {
			return collections[left].Count > collections[right].Count
		}
		return collections[left].CollectionName < collections[right].CollectionName
	})
	summary.Collections = collections
	return summary
}

type documentStateScanner interface {
	Scan(dest ...any) error
}

func scanDocumentState(scanner documentStateScanner) (DocumentState, error) {
	var (
		state       DocumentState
		locale      string
		sessionKey  string
		documentRaw []byte
	)
	err := scanner.Scan(
		&state.CollectionName,
		&state.EntryID,
		&state.FieldName,
		&locale,
		&sessionKey,
		&documentRaw,
		&state.Version,
		&state.UpdatedBy,
		&state.UpdatedByName,
		&state.UpdatedAt,
		&state.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return DocumentState{}, ErrNotFound
		}
		return DocumentState{}, fmt.Errorf("scan document session state: %w", err)
	}
	state.Locale = normalizeDocumentSessionLocale(locale)
	state.Shared = state.Locale == ""
	state.Key = strings.TrimSpace(sessionKey)
	if len(documentRaw) > 0 {
		if err := json.Unmarshal(documentRaw, &state.Document); err != nil {
			return DocumentState{}, fmt.Errorf("decode document session state: %w", err)
		}
	}
	if state.Document == nil {
		state.Document = map[string]any{}
	}
	return state, nil
}

func scanDocumentStateNotice(scanner documentStateScanner) (DocumentStateNotice, error) {
	var (
		notice     DocumentStateNotice
		locale     string
		sessionKey string
	)
	err := scanner.Scan(
		&notice.CollectionName,
		&notice.EntryID,
		&notice.FieldName,
		&locale,
		&sessionKey,
		&notice.Version,
		&notice.UpdatedBy,
		&notice.UpdatedByName,
		&notice.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return DocumentStateNotice{}, ErrNotFound
		}
		return DocumentStateNotice{}, fmt.Errorf("scan document session state notice: %w", err)
	}
	notice.Locale = normalizeDocumentSessionLocale(locale)
	notice.Shared = notice.Locale == ""
	notice.Key = strings.TrimSpace(sessionKey)
	return notice, nil
}
