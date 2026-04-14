package collaboration

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const documentRealtimeNotifyChannel = "document_collab_events"

const documentAwarenessTTL = 90 * time.Second

type DocumentRealtimeEnvelope struct {
	Type       string                      `json:"type"`
	SessionKey string                      `json:"session_key,omitempty"`
	Status     string                      `json:"status,omitempty"`
	Reason     string                      `json:"reason,omitempty"`
	Writable   bool                        `json:"writable,omitempty"`
	Degraded   bool                        `json:"degraded,omitempty"`
	LastSeq    int64                       `json:"last_seq,omitempty"`
	Checkpoint *DocumentRealtimeCheckpoint `json:"checkpoint,omitempty"`
	Updates    []DocumentRealtimeUpdate    `json:"updates,omitempty"`
	Awareness  *DocumentRealtimeAwareness  `json:"awareness,omitempty"`
	OccurredAt time.Time                   `json:"occurred_at,omitempty"`
}

type DocumentRealtimeCheckpoint struct {
	SessionKey    string    `json:"session_key"`
	Snapshot      []byte    `json:"snapshot"`
	LastSeq       int64     `json:"last_seq"`
	UpdatedBy     string    `json:"updated_by,omitempty"`
	UpdatedByName string    `json:"updated_by_name,omitempty"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type DocumentRealtimeUpdate struct {
	Seq        int64     `json:"seq"`
	SessionKey string    `json:"session_key"`
	ClientID   uint64    `json:"client_id"`
	UserID     string    `json:"user_id,omitempty"`
	UserName   string    `json:"user_name,omitempty"`
	Update     []byte    `json:"update"`
	CreatedAt  time.Time `json:"created_at"`
}

type DocumentRealtimeAwareness struct {
	SessionKey string    `json:"session_key"`
	ClientID   uint64    `json:"client_id"`
	Update     []byte    `json:"update,omitempty"`
	Removed    bool      `json:"removed,omitempty"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type PutDocumentRealtimeCheckpointInput struct {
	SpaceID        string
	CollectionName string
	EntryID        string
	FieldName      string
	Locale         string
	SessionKey     string
	Snapshot       []byte
	LastSeq        int64
	UpdatedBy      ActorSummary
}

type AppendDocumentRealtimeUpdateInput struct {
	SpaceID        string
	CollectionName string
	EntryID        string
	FieldName      string
	Locale         string
	SessionKey     string
	ClientID       uint64
	Actor          ActorSummary
	Update         []byte
}

type documentSubscriber struct {
	id string
	ch chan DocumentRealtimeEnvelope
}

type documentAwarenessState struct {
	ClientID  uint64
	Update    []byte
	UpdatedAt time.Time
}

type documentRealtimeEvent struct {
	Type       string                      `json:"type"`
	SessionKey string                      `json:"session_key"`
	Update     *DocumentRealtimeUpdate     `json:"update,omitempty"`
	Checkpoint *DocumentRealtimeCheckpoint `json:"checkpoint,omitempty"`
	Awareness  *DocumentRealtimeAwareness  `json:"awareness,omitempty"`
}

func NormalizeDocumentRealtimeLocale(locale string) string {
	return strings.TrimSpace(locale)
}

func DocumentRealtimeSessionKey(entryID, fieldName, locale string) string {
	normalizedLocale := NormalizeDocumentRealtimeLocale(locale)
	if normalizedLocale == "" {
		normalizedLocale = "shared"
	}
	return strings.TrimSpace(entryID) + ":" + strings.TrimSpace(fieldName) + ":" + normalizedLocale
}

func (s *Service) RegisterDocumentSession(sessionKey string) (string, <-chan DocumentRealtimeEnvelope, func()) {
	sessionKey = strings.TrimSpace(sessionKey)
	id := randomID("docsub")
	ch := make(chan DocumentRealtimeEnvelope, 64)

	s.mu.Lock()
	if s.documentSubscribers[sessionKey] == nil {
		s.documentSubscribers[sessionKey] = map[string]documentSubscriber{}
	}
	s.documentSubscribers[sessionKey][id] = documentSubscriber{id: id, ch: ch}
	s.mu.Unlock()

	cancel := func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if items, ok := s.documentSubscribers[sessionKey]; ok {
			delete(items, id)
			if len(items) == 0 {
				delete(s.documentSubscribers, sessionKey)
			}
		}
		close(ch)
	}

	return id, ch, cancel
}

func (s *Service) GetDocumentRealtimeCheckpoint(ctx context.Context, sessionKey string) (DocumentRealtimeCheckpoint, error) {
	var checkpoint DocumentRealtimeCheckpoint
	err := s.db.QueryRowContext(ctx, `
SELECT session_key, snapshot, last_seq, COALESCE(updated_by, ''), updated_by_name, updated_at
FROM document_collab_checkpoints
WHERE session_key = $1
LIMIT 1;
`, strings.TrimSpace(sessionKey)).Scan(
		&checkpoint.SessionKey,
		&checkpoint.Snapshot,
		&checkpoint.LastSeq,
		&checkpoint.UpdatedBy,
		&checkpoint.UpdatedByName,
		&checkpoint.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return DocumentRealtimeCheckpoint{}, ErrNotFound
		}
		return DocumentRealtimeCheckpoint{}, fmt.Errorf("get document collaboration checkpoint: %w", err)
	}
	return checkpoint, nil
}

func (s *Service) ListDocumentRealtimeUpdates(ctx context.Context, sessionKey string, afterSeq int64) ([]DocumentRealtimeUpdate, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, session_key, client_id, user_id, user_name, update_data, created_at
FROM document_collab_updates
WHERE session_key = $1
  AND id > $2
ORDER BY id ASC;
`, strings.TrimSpace(sessionKey), afterSeq)
	if err != nil {
		return nil, fmt.Errorf("list document collaboration updates: %w", err)
	}
	defer rows.Close()

	updates := make([]DocumentRealtimeUpdate, 0)
	for rows.Next() {
		var item DocumentRealtimeUpdate
		if err := rows.Scan(
			&item.Seq,
			&item.SessionKey,
			&item.ClientID,
			&item.UserID,
			&item.UserName,
			&item.Update,
			&item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan document collaboration update: %w", err)
		}
		updates = append(updates, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate document collaboration updates: %w", err)
	}
	return updates, nil
}

func (s *Service) LoadDocumentRealtimeSession(ctx context.Context, sessionKey string, afterSeq int64) (*DocumentRealtimeCheckpoint, []DocumentRealtimeUpdate, error) {
	var checkpoint *DocumentRealtimeCheckpoint
	item, err := s.GetDocumentRealtimeCheckpoint(ctx, sessionKey)
	if err == nil {
		checkpoint = &item
	} else if !errors.Is(err, ErrNotFound) {
		return nil, nil, err
	}
	updates, err := s.ListDocumentRealtimeUpdates(ctx, sessionKey, afterSeq)
	if err != nil {
		return nil, nil, err
	}
	return checkpoint, updates, nil
}

func (s *Service) AppendDocumentRealtimeUpdate(ctx context.Context, input AppendDocumentRealtimeUpdateInput) (DocumentRealtimeUpdate, error) {
	var item DocumentRealtimeUpdate
	err := s.db.QueryRowContext(ctx, `
INSERT INTO document_collab_updates (
  space_id,
  collection_name,
  entry_id,
  field_name,
  locale,
  session_key,
  client_id,
  user_id,
  user_name,
  update_data
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id, session_key, client_id, user_id, user_name, update_data, created_at;
`,
		input.SpaceID,
		input.CollectionName,
		input.EntryID,
		input.FieldName,
		NormalizeDocumentRealtimeLocale(input.Locale),
		strings.TrimSpace(input.SessionKey),
		input.ClientID,
		input.Actor.UserID,
		input.Actor.Name,
		input.Update,
	).Scan(
		&item.Seq,
		&item.SessionKey,
		&item.ClientID,
		&item.UserID,
		&item.UserName,
		&item.Update,
		&item.CreatedAt,
	)
	if err != nil {
		return DocumentRealtimeUpdate{}, fmt.Errorf("append document collaboration update: %w", err)
	}

	s.publishDocumentRealtimeEvent(ctx, documentRealtimeEvent{
		Type:       "update",
		SessionKey: item.SessionKey,
		Update:     &item,
	})
	return item, nil
}

func (s *Service) SaveDocumentRealtimeCheckpoint(ctx context.Context, input PutDocumentRealtimeCheckpointInput) (DocumentRealtimeCheckpoint, error) {
	var checkpoint DocumentRealtimeCheckpoint
	err := s.db.QueryRowContext(ctx, `
INSERT INTO document_collab_checkpoints (
  space_id,
  collection_name,
  entry_id,
  field_name,
  locale,
  session_key,
  snapshot,
  last_seq,
  updated_by,
  updated_by_name
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (space_id, collection_name, entry_id, field_name, locale)
DO UPDATE SET
  session_key = EXCLUDED.session_key,
  snapshot = EXCLUDED.snapshot,
  last_seq = EXCLUDED.last_seq,
  updated_by = EXCLUDED.updated_by,
  updated_by_name = EXCLUDED.updated_by_name,
  updated_at = NOW()
RETURNING session_key, snapshot, last_seq, COALESCE(updated_by, ''), updated_by_name, updated_at;
`,
		input.SpaceID,
		input.CollectionName,
		input.EntryID,
		input.FieldName,
		NormalizeDocumentRealtimeLocale(input.Locale),
		strings.TrimSpace(input.SessionKey),
		input.Snapshot,
		input.LastSeq,
		input.UpdatedBy.UserID,
		input.UpdatedBy.Name,
	).Scan(
		&checkpoint.SessionKey,
		&checkpoint.Snapshot,
		&checkpoint.LastSeq,
		&checkpoint.UpdatedBy,
		&checkpoint.UpdatedByName,
		&checkpoint.UpdatedAt,
	)
	if err != nil {
		return DocumentRealtimeCheckpoint{}, fmt.Errorf("save document collaboration checkpoint: %w", err)
	}

	s.publishDocumentRealtimeEvent(ctx, documentRealtimeEvent{
		Type:       "checkpoint",
		SessionKey: checkpoint.SessionKey,
		Checkpoint: &checkpoint,
	})
	if checkpoint.LastSeq > 0 {
		_ = s.CompactDocumentRealtimeUpdates(ctx, checkpoint.SessionKey, checkpoint.LastSeq)
	}
	return checkpoint, nil
}

func (s *Service) CompactDocumentRealtimeUpdates(ctx context.Context, sessionKey string, lastSeq int64) error {
	if strings.TrimSpace(sessionKey) == "" || lastSeq <= 0 {
		return nil
	}
	if _, err := s.db.ExecContext(ctx, `
DELETE FROM document_collab_updates
WHERE session_key = $1
  AND id <= $2;
`, strings.TrimSpace(sessionKey), lastSeq); err != nil {
		return fmt.Errorf("compact document collaboration updates: %w", err)
	}
	return nil
}

func (s *Service) UpsertDocumentAwareness(ctx context.Context, sessionKey string, clientID uint64, update []byte) {
	if strings.TrimSpace(sessionKey) == "" || clientID == 0 || len(update) == 0 {
		return
	}
	event := documentRealtimeEvent{
		Type:       "awareness",
		SessionKey: strings.TrimSpace(sessionKey),
		Awareness: &DocumentRealtimeAwareness{
			SessionKey: strings.TrimSpace(sessionKey),
			ClientID:   clientID,
			Update:     update,
			UpdatedAt:  time.Now().UTC(),
		},
	}
	s.publishDocumentRealtimeEvent(ctx, event)
}

func (s *Service) RemoveDocumentAwareness(ctx context.Context, sessionKey string, clientID uint64) {
	if strings.TrimSpace(sessionKey) == "" || clientID == 0 {
		return
	}
	event := documentRealtimeEvent{
		Type:       "awareness",
		SessionKey: strings.TrimSpace(sessionKey),
		Awareness: &DocumentRealtimeAwareness{
			SessionKey: strings.TrimSpace(sessionKey),
			ClientID:   clientID,
			Removed:    true,
			UpdatedAt:  time.Now().UTC(),
		},
	}
	s.publishDocumentRealtimeEvent(ctx, event)
}

func (s *Service) ListDocumentAwareness(sessionKey string) []DocumentRealtimeAwareness {
	sessionKey = strings.TrimSpace(sessionKey)
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]DocumentRealtimeAwareness, 0, len(s.documentAwareness[sessionKey]))
	for _, state := range s.documentAwareness[sessionKey] {
		items = append(items, DocumentRealtimeAwareness{
			SessionKey: sessionKey,
			ClientID:   state.ClientID,
			Update:     append([]byte(nil), state.Update...),
			UpdatedAt:  state.UpdatedAt,
		})
	}
	return items
}

func (s *Service) publishDocumentRealtimeEvent(ctx context.Context, event documentRealtimeEvent) {
	if handled := s.notifyDocumentRealtime(ctx, event); handled {
		return
	}
	s.handleDocumentRealtimeEvent(event)
}

func (s *Service) notifyDocumentRealtime(ctx context.Context, event documentRealtimeEvent) bool {
	if strings.TrimSpace(s.pgURL) == "" {
		return false
	}
	payload, err := json.Marshal(event)
	if err != nil {
		return false
	}
	if _, err := s.db.ExecContext(ctx, `SELECT pg_notify($1, $2);`, documentRealtimeNotifyChannel, string(payload)); err != nil {
		return false
	}
	return true
}

func (s *Service) startDocumentRealtimeListener() {
	s.documentListenerOnce.Do(func() {
		if strings.TrimSpace(s.pgURL) == "" {
			return
		}
		go s.runDocumentRealtimeListener()
		go s.runDocumentAwarenessCleanup()
	})
}

func (s *Service) runDocumentAwarenessCleanup() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		s.pruneExpiredDocumentAwareness(time.Now().UTC())
	}
}

func (s *Service) pruneExpiredDocumentAwareness(now time.Time) {
	expired := make([]documentRealtimeEvent, 0)
	s.mu.Lock()
	for sessionKey, items := range s.documentAwareness {
		for clientID, state := range items {
			if now.Sub(state.UpdatedAt) <= documentAwarenessTTL {
				continue
			}
			delete(items, clientID)
			expired = append(expired, documentRealtimeEvent{
				Type:       "awareness",
				SessionKey: sessionKey,
				Awareness: &DocumentRealtimeAwareness{
					SessionKey: sessionKey,
					ClientID:   clientID,
					Removed:    true,
					UpdatedAt:  now,
				},
			})
		}
		if len(items) == 0 {
			delete(s.documentAwareness, sessionKey)
		}
	}
	s.mu.Unlock()

	for _, event := range expired {
		s.publishDocumentRealtimeEvent(context.Background(), event)
	}
}

func (s *Service) runDocumentRealtimeListener() {
	for {
		if err := s.listenDocumentRealtime(context.Background()); err != nil {
			time.Sleep(2 * time.Second)
		}
	}
}

func (s *Service) listenDocumentRealtime(ctx context.Context) error {
	conn, err := pgx.Connect(ctx, s.pgURL)
	if err != nil {
		return fmt.Errorf("connect document collaboration listener: %w", err)
	}
	defer conn.Close(ctx)

	if _, err := conn.Exec(ctx, `LISTEN `+documentRealtimeNotifyChannel); err != nil {
		return fmt.Errorf("listen document collaboration channel: %w", err)
	}

	for {
		notification, err := conn.WaitForNotification(ctx)
		if err != nil {
			return fmt.Errorf("wait for document collaboration notification: %w", err)
		}
		if strings.TrimSpace(notification.Payload) == "" {
			continue
		}
		var event documentRealtimeEvent
		if err := json.Unmarshal([]byte(notification.Payload), &event); err != nil {
			continue
		}
		s.handleDocumentRealtimeEvent(event)
	}
}

func (s *Service) handleDocumentRealtimeEvent(event documentRealtimeEvent) {
	sessionKey := strings.TrimSpace(event.SessionKey)
	if sessionKey == "" {
		return
	}

	switch event.Type {
	case "update":
		if event.Update == nil {
			return
		}
		s.broadcastDocumentEnvelope(sessionKey, DocumentRealtimeEnvelope{
			Type:       "updates",
			SessionKey: sessionKey,
			Updates:    []DocumentRealtimeUpdate{*event.Update},
			OccurredAt: event.Update.CreatedAt,
		})
	case "checkpoint":
		if event.Checkpoint == nil {
			return
		}
		s.broadcastDocumentEnvelope(sessionKey, DocumentRealtimeEnvelope{
			Type:       "checkpoint",
			SessionKey: sessionKey,
			Checkpoint: event.Checkpoint,
			LastSeq:    event.Checkpoint.LastSeq,
			OccurredAt: event.Checkpoint.UpdatedAt,
		})
	case "awareness":
		if event.Awareness == nil {
			return
		}
		s.mu.Lock()
		if s.documentAwareness[sessionKey] == nil {
			s.documentAwareness[sessionKey] = map[uint64]documentAwarenessState{}
		}
		if event.Awareness.Removed {
			delete(s.documentAwareness[sessionKey], event.Awareness.ClientID)
			if len(s.documentAwareness[sessionKey]) == 0 {
				delete(s.documentAwareness, sessionKey)
			}
		} else {
			s.documentAwareness[sessionKey][event.Awareness.ClientID] = documentAwarenessState{
				ClientID:  event.Awareness.ClientID,
				Update:    append([]byte(nil), event.Awareness.Update...),
				UpdatedAt: event.Awareness.UpdatedAt,
			}
		}
		s.mu.Unlock()

		s.broadcastDocumentEnvelope(sessionKey, DocumentRealtimeEnvelope{
			Type:       "awareness",
			SessionKey: sessionKey,
			Awareness:  event.Awareness,
			OccurredAt: event.Awareness.UpdatedAt,
		})
	}
}

func (s *Service) broadcastDocumentEnvelope(sessionKey string, envelope DocumentRealtimeEnvelope) {
	sessionKey = strings.TrimSpace(sessionKey)
	s.mu.RLock()
	items := make([]documentSubscriber, 0, len(s.documentSubscribers[sessionKey]))
	for _, sub := range s.documentSubscribers[sessionKey] {
		items = append(items, sub)
	}
	s.mu.RUnlock()

	for _, sub := range items {
		select {
		case sub.ch <- envelope:
		default:
		}
	}
}
