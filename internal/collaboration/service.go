package collaboration

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"dhi/internal/automation"
	"dhi/internal/schema"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrLeaseConflict = errors.New("entry lease conflict")
)

type Settings = schema.CollaborationConfig

type ActorSummary struct {
	UserID string `json:"user_id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
}

type PresenceUser struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	Email           string    `json:"email"`
	Status          string    `json:"status"`
	Workspace       string    `json:"workspace,omitempty"`
	ActivityKind    string    `json:"activity_kind,omitempty"`
	Location        string    `json:"location"`
	LocationLabel   string    `json:"location_label"`
	Collection      string    `json:"collection,omitempty"`
	EntryID         string    `json:"entry_id,omitempty"`
	FieldName       string    `json:"field_name,omitempty"`
	Locale          string    `json:"locale,omitempty"`
	DocumentSession string    `json:"document_session,omitempty"`
	ThreadID        string    `json:"thread_id,omitempty"`
	LastSeen        time.Time `json:"last_seen"`
}

type DocumentSession struct {
	Key              string         `json:"key"`
	Collection       string         `json:"collection,omitempty"`
	EntryID          string         `json:"entry_id,omitempty"`
	EntryLabel       string         `json:"entry_label,omitempty"`
	FieldName        string         `json:"field_name,omitempty"`
	Locale           string         `json:"locale,omitempty"`
	Workspace        string         `json:"workspace,omitempty"`
	ActivityKind     string         `json:"activity_kind,omitempty"`
	Shared           bool           `json:"shared"`
	ParticipantCount int            `json:"participant_count"`
	LastSeen         time.Time      `json:"last_seen"`
	Users            []PresenceUser `json:"users"`
}

type ActivityItem struct {
	ID         string    `json:"id"`
	User       string    `json:"user"`
	Action     string    `json:"action"`
	Target     string    `json:"target"`
	TargetPath string    `json:"target_path,omitempty"`
	Collection string    `json:"collection,omitempty"`
	Timestamp  time.Time `json:"timestamp"`
	Type       string    `json:"type"`
}

type EntryLease struct {
	SpaceID        string     `json:"space_id"`
	CollectionName string     `json:"collection_name"`
	EntryID        string     `json:"entry_id"`
	EntryTitle     string     `json:"entry_title"`
	Slug           string     `json:"slug,omitempty"`
	UserID         string     `json:"user_id"`
	UserName       string     `json:"user_name"`
	UserEmail      string     `json:"user_email"`
	SessionID      string     `json:"session_id"`
	AcquiredAt     time.Time  `json:"acquired_at"`
	RenewedAt      time.Time  `json:"renewed_at"`
	ExpiresAt      time.Time  `json:"expires_at"`
	IsCurrent      bool       `json:"is_current,omitempty"`
	LockedBy       string     `json:"locked_by,omitempty"`
	LockedAt       *time.Time `json:"locked_at,omitempty"`
}

type Snapshot struct {
	Users            []PresenceUser          `json:"users"`
	DocumentSessions []DocumentSession       `json:"document_sessions"`
	DocumentStates   DocumentStateSummary    `json:"document_states"`
	DocumentRealtime DocumentRealtimeSummary `json:"document_realtime"`
	Leases           []EntryLease            `json:"leases"`
	Activity         []ActivityItem          `json:"activity"`
	Settings         Settings                `json:"settings"`
	Connection       string                  `json:"connection"`
}

func (s *Service) ListDocumentSessions(ctx context.Context, spaceID string, allowedCollections []string) ([]DocumentSession, error) {
	settings, err := s.loadSettingsBySpaceID(ctx, spaceID)
	if err != nil {
		return nil, err
	}
	users, err := s.listPresence(ctx, spaceID, settings, collectionSet(allowedCollections))
	if err != nil {
		return nil, err
	}
	return buildDocumentSessions(users), nil
}

func (s *Service) ListEntryDocumentSessions(ctx context.Context, spaceID, collectionName, entryID string) ([]DocumentSession, error) {
	sessions, err := s.ListDocumentSessions(ctx, spaceID, []string{collectionName})
	if err != nil {
		return nil, err
	}
	filtered := make([]DocumentSession, 0, len(sessions))
	for _, session := range sessions {
		if session.Collection == collectionName && session.EntryID == entryID {
			filtered = append(filtered, session)
		}
	}
	return filtered, nil
}

func (s *Service) GetSettingsBySpaceID(ctx context.Context, spaceID string) (Settings, error) {
	return s.loadSettingsBySpaceID(ctx, spaceID)
}

type EventEnvelope struct {
	Type       string         `json:"type"`
	SpaceID    string         `json:"space_id"`
	EntryID    string         `json:"entry_id,omitempty"`
	OccurredAt time.Time      `json:"occurred_at"`
	Actor      *ActorSummary  `json:"actor,omitempty"`
	Payload    map[string]any `json:"payload,omitempty"`
}

type LeaseConflictError struct {
	Lease EntryLease
}

func (e *LeaseConflictError) Error() string {
	if strings.TrimSpace(e.Lease.UserName) == "" {
		return "entry is already being edited"
	}
	return fmt.Sprintf("entry is currently being edited by %s", e.Lease.UserName)
}

type subscriber struct {
	id                 string
	ch                 chan EventEnvelope
	allowedCollections map[string]struct{}
}

type presenceSession struct {
	UserID          string
	Name            string
	Email           string
	Status          string
	Workspace       string
	ActivityKind    string
	Location        string
	LocationLabel   string
	EntryID         string
	Collection      string
	FieldName       string
	Locale          string
	DocumentSession string
	ThreadID        string
	LastSeen        time.Time
}

type Service struct {
	db    *sql.DB
	pgURL string

	mu                   sync.RWMutex
	subscribers          map[string]map[string]subscriber
	presence             map[string]map[string]*presenceSession
	documentSubscribers  map[string]map[string]documentSubscriber
	documentAwareness    map[string]map[uint64]documentAwarenessState
	documentListenerOnce sync.Once
}

type leaseQueryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func (s *Service) effectiveEntryLockingMode(ctx context.Context, spaceID, collectionName string, fallback Settings) (string, error) {
	mode := strings.TrimSpace(fallback.EntryLockingMode)
	if strings.TrimSpace(collectionName) == "" {
		return mode, nil
	}

	var settingsJSON []byte
	err := s.db.QueryRowContext(ctx, `
SELECT settings
FROM collections
WHERE space_id = $1 AND name = $2;
`, spaceID, collectionName).Scan(&settingsJSON)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return mode, nil
		}
		return "", fmt.Errorf("load collection collaboration override: %w", err)
	}

	settings := schema.DefaultCollectionSettings()
	if len(settingsJSON) > 0 {
		if err := json.Unmarshal(settingsJSON, &settings); err != nil {
			return "", fmt.Errorf("decode collection collaboration override: %w", err)
		}
	}

	override := strings.TrimSpace(settings.Editor.LockingPolicy)
	switch override {
	case "", "inherit":
		return mode, nil
	case "lease_takeover", "soft_warning", "hard_lock":
		return override, nil
	default:
		return mode, nil
	}
}

func NewService(db *sql.DB, pgURL string, automationService *automation.Service) *Service {
	svc := &Service{
		db:                  db,
		pgURL:               strings.TrimSpace(pgURL),
		subscribers:         map[string]map[string]subscriber{},
		presence:            map[string]map[string]*presenceSession{},
		documentSubscribers: map[string]map[string]documentSubscriber{},
		documentAwareness:   map[string]map[uint64]documentAwarenessState{},
	}
	if automationService != nil {
		automationService.SubscribeAuditLogs(svc.handleAuditLog)
		automationService.SubscribeEvents(svc.handleEvent)
	}
	svc.startDocumentRealtimeListener()
	return svc
}

func (s *Service) Snapshot(ctx context.Context, spaceSlug string, allowedCollections []string) (Snapshot, error) {
	spaceID, settings, err := s.loadSpace(ctx, spaceSlug)
	if err != nil {
		return Snapshot{}, err
	}
	visibleCollections := collectionSet(allowedCollections)
	users, err := s.listPresence(ctx, spaceID, settings, visibleCollections)
	if err != nil {
		return Snapshot{}, err
	}
	leases, err := s.ListLeases(ctx, spaceID, "", allowedCollections)
	if err != nil {
		return Snapshot{}, err
	}
	activity, err := s.listActivity(ctx, spaceID, settings, visibleCollections)
	if err != nil {
		return Snapshot{}, err
	}
	documentSessions := buildDocumentSessions(users)
	documentStateNotices, err := s.ListDocumentStateNotices(ctx, spaceID, allowedCollections)
	if err != nil {
		return Snapshot{}, err
	}
	entryIDs := make([]string, 0, len(documentSessions))
	for _, session := range documentSessions {
		if strings.TrimSpace(session.EntryID) == "" {
			continue
		}
		entryIDs = append(entryIDs, session.EntryID)
	}
	checkpoints, err := s.ListDocumentRealtimeCheckpointStates(ctx, spaceID, allowedCollections, entryIDs)
	if err != nil {
		return Snapshot{}, err
	}
	return Snapshot{
		Users:            users,
		DocumentSessions: documentSessions,
		DocumentStates:   summarizeDocumentStateNotices(documentStateNotices, 10),
		DocumentRealtime: SummarizeDocumentRealtimeSessions(documentSessions, checkpoints, time.Now().UTC()),
		Leases:           leases,
		Activity:         activity,
		Settings:         settings,
		Connection:       "websocket",
	}, nil
}

func (s *Service) Register(spaceID string, allowedCollections []string) (string, <-chan EventEnvelope, func()) {
	id := randomID("sub")
	ch := make(chan EventEnvelope, 32)
	s.mu.Lock()
	if s.subscribers[spaceID] == nil {
		s.subscribers[spaceID] = map[string]subscriber{}
	}
	s.subscribers[spaceID][id] = subscriber{id: id, ch: ch, allowedCollections: collectionSet(allowedCollections)}
	s.mu.Unlock()

	cancel := func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if items, ok := s.subscribers[spaceID]; ok {
			delete(items, id)
			if len(items) == 0 {
				delete(s.subscribers, spaceID)
			}
		}
		close(ch)
	}
	return id, ch, cancel
}

func (s *Service) UpdatePresence(ctx context.Context, spaceID, connectionID string, actor ActorSummary, status, workspace, activityKind, location, locationLabel, collectionName, entryID, fieldName, locale, documentSession, threadID string) error {
	if strings.TrimSpace(spaceID) == "" || strings.TrimSpace(connectionID) == "" {
		return nil
	}
	settings, err := s.loadSettingsBySpaceID(ctx, spaceID)
	if err != nil {
		return err
	}
	if !settings.RealtimeEnabled || !settings.PresenceEnabled {
		return nil
	}
	fieldName = strings.TrimSpace(fieldName)
	locale = strings.TrimSpace(locale)
	documentSession = strings.TrimSpace(documentSession)
	threadID = strings.TrimSpace(threadID)
	if fieldName == "" {
		locale = ""
		documentSession = ""
		threadID = ""
	}
	now := time.Now().UTC()
	s.mu.Lock()
	if s.presence[spaceID] == nil {
		s.presence[spaceID] = map[string]*presenceSession{}
	}
	s.presence[spaceID][connectionID] = &presenceSession{
		UserID:          actor.UserID,
		Name:            actor.Name,
		Email:           actor.Email,
		Status:          normalizePresenceStatus(status),
		Workspace:       strings.TrimSpace(workspace),
		ActivityKind:    strings.TrimSpace(activityKind),
		Location:        strings.TrimSpace(location),
		LocationLabel:   strings.TrimSpace(locationLabel),
		Collection:      strings.TrimSpace(collectionName),
		EntryID:         strings.TrimSpace(entryID),
		FieldName:       fieldName,
		Locale:          locale,
		DocumentSession: documentSession,
		ThreadID:        threadID,
		LastSeen:        now,
	}
	s.mu.Unlock()
	return s.broadcastPresence(ctx, spaceID)
}

func (s *Service) RemovePresence(ctx context.Context, spaceID, connectionID string) error {
	settings, err := s.loadSettingsBySpaceID(ctx, spaceID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return err
	}
	s.mu.Lock()
	if sessions, ok := s.presence[spaceID]; ok {
		delete(sessions, connectionID)
		if len(sessions) == 0 {
			delete(s.presence, spaceID)
		}
	}
	s.mu.Unlock()
	if err != nil || !settings.RealtimeEnabled || !settings.PresenceEnabled {
		return nil
	}
	return s.broadcastPresence(ctx, spaceID)
}

func (s *Service) GetSettings(ctx context.Context, spaceSlug string) (Settings, string, error) {
	spaceID, settings, err := s.loadSpace(ctx, spaceSlug)
	return settings, spaceID, err
}

func (s *Service) ListLeases(ctx context.Context, spaceID, sessionID string, allowedCollections []string) ([]EntryLease, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT el.space_id, el.collection_name, el.entry_id, el.user_id, u.name, u.email, el.session_id,
       el.acquired_at, el.renewed_at, el.expires_at, COALESCE(e.slug, ''), COALESCE(e.data->>'title', e.data->>'name', e.slug, el.entry_id)
FROM entry_leases el
JOIN users u ON u.id = el.user_id
LEFT JOIN entries e ON e.id = el.entry_id
WHERE el.space_id = $1
  AND el.expires_at > NOW()
ORDER BY el.renewed_at DESC;
`, spaceID)
	if err != nil {
		return nil, fmt.Errorf("list entry leases: %w", err)
	}
	defer rows.Close()

	visibleCollections := collectionSet(allowedCollections)
	items := make([]EntryLease, 0)
	for rows.Next() {
		var item EntryLease
		if err := rows.Scan(
			&item.SpaceID,
			&item.CollectionName,
			&item.EntryID,
			&item.UserID,
			&item.UserName,
			&item.UserEmail,
			&item.SessionID,
			&item.AcquiredAt,
			&item.RenewedAt,
			&item.ExpiresAt,
			&item.Slug,
			&item.EntryTitle,
		); err != nil {
			return nil, fmt.Errorf("scan entry lease: %w", err)
		}
		item.IsCurrent = sessionID != "" && item.SessionID == sessionID
		item.LockedBy = item.UserName
		item.LockedAt = &item.AcquiredAt
		if !collectionAllowed(visibleCollections, item.CollectionName) {
			continue
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Service) GetLease(ctx context.Context, spaceID, collectionName, entryID, sessionID string) (EntryLease, error) {
	settings, err := s.loadSettingsBySpaceID(ctx, spaceID)
	if err != nil {
		return EntryLease{}, err
	}
	lockingMode, err := s.effectiveEntryLockingMode(ctx, spaceID, collectionName, settings)
	if err != nil {
		return EntryLease{}, err
	}
	if lockingMode == "soft_warning" {
		return EntryLease{}, ErrNotFound
	}
	return s.getLease(ctx, s.db, spaceID, collectionName, entryID, sessionID)
}

func (s *Service) AcquireLease(ctx context.Context, spaceSlug, collectionName, entryID string, actor ActorSummary, sessionID string, force bool) (EntryLease, error) {
	spaceID, settings, err := s.loadSpace(ctx, spaceSlug)
	if err != nil {
		return EntryLease{}, err
	}
	lockingMode, err := s.effectiveEntryLockingMode(ctx, spaceID, collectionName, settings)
	if err != nil {
		return EntryLease{}, err
	}
	if lockingMode == "soft_warning" {
		return EntryLease{}, nil
	}
	timeout := time.Duration(settings.LeaseTimeoutSecs) * time.Second
	now := time.Now().UTC()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return EntryLease{}, fmt.Errorf("begin entry lease transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	result, err := tx.ExecContext(ctx, `
INSERT INTO entry_leases (space_id, collection_name, entry_id, user_id, session_id, acquired_at, renewed_at, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $6, $7)
ON CONFLICT DO NOTHING;
`, spaceID, collectionName, entryID, actor.UserID, sessionID, now, now.Add(timeout))
	if err != nil {
		return EntryLease{}, fmt.Errorf("insert entry lease: %w", err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		current, currentErr := s.getLeaseForUpdate(ctx, tx, spaceID, entryID, sessionID)
		if currentErr != nil && !errors.Is(currentErr, ErrNotFound) {
			return EntryLease{}, currentErr
		}
		if currentErr == nil && current.SessionID == sessionID {
			if _, err := tx.ExecContext(ctx, `
UPDATE entry_leases
SET collection_name = $4,
    renewed_at = $5,
    expires_at = $6
WHERE space_id = $1
  AND entry_id = $2
  AND session_id = $3;
`, spaceID, entryID, sessionID, collectionName, now, now.Add(timeout)); err != nil {
				return EntryLease{}, fmt.Errorf("renew owned entry lease: %w", err)
			}
		} else if currentErr == nil && current.ExpiresAt.After(now) && !force {
			return EntryLease{}, &LeaseConflictError{Lease: current}
		} else {
			if _, err := tx.ExecContext(ctx, `
UPDATE entry_leases
SET collection_name = $3,
    user_id = $4,
    session_id = $5,
    acquired_at = $6,
    renewed_at = $6,
    expires_at = $7
WHERE space_id = $1
  AND entry_id = $2;
`, spaceID, entryID, collectionName, actor.UserID, sessionID, now, now.Add(timeout)); err != nil {
				return EntryLease{}, fmt.Errorf("take over entry lease: %w", err)
			}
		}
	}

	lease, err := s.getLease(ctx, tx, spaceID, collectionName, entryID, sessionID)
	if err != nil {
		return EntryLease{}, err
	}
	if err := tx.Commit(); err != nil {
		return EntryLease{}, fmt.Errorf("commit entry lease transaction: %w", err)
	}
	eventType := "entry.lease_acquired"
	if force {
		eventType = "entry.lease_taken_over"
	}
	s.broadcast(spaceID, EventEnvelope{
		Type:       eventType,
		SpaceID:    spaceID,
		EntryID:    entryID,
		OccurredAt: now,
		Actor:      &actor,
		Payload:    map[string]any{"lease": lease},
	})
	s.broadcastActivity(spaceID, ActivityItem{
		ID:         randomID("act"),
		User:       actor.Name,
		Action:     map[bool]string{true: "took over editing", false: "started editing"}[force],
		Target:     lease.EntryTitle,
		TargetPath: fmt.Sprintf("/content/%s/%s", lease.CollectionName, lease.EntryID),
		Timestamp:  now,
		Type:       "update",
	})
	return lease, nil
}

func (s *Service) RenewLease(ctx context.Context, spaceSlug, collectionName, entryID, sessionID string) (EntryLease, error) {
	spaceID, settings, err := s.loadSpace(ctx, spaceSlug)
	if err != nil {
		return EntryLease{}, err
	}
	lockingMode, err := s.effectiveEntryLockingMode(ctx, spaceID, collectionName, settings)
	if err != nil {
		return EntryLease{}, err
	}
	if lockingMode == "soft_warning" {
		return EntryLease{}, ErrNotFound
	}
	now := time.Now().UTC()
	timeout := time.Duration(settings.LeaseTimeoutSecs) * time.Second
	result, err := s.db.ExecContext(ctx, `
UPDATE entry_leases
SET renewed_at = $4,
    expires_at = $5
WHERE space_id = $1
  AND entry_id = $2
  AND collection_name = $6
  AND session_id = $3
  AND expires_at > NOW();
`, spaceID, entryID, sessionID, now, now.Add(timeout), collectionName)
	if err != nil {
		return EntryLease{}, fmt.Errorf("renew entry lease: %w", err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		current, currentErr := s.getLease(ctx, s.db, spaceID, collectionName, entryID, sessionID)
		if currentErr == nil {
			return EntryLease{}, &LeaseConflictError{Lease: current}
		}
		return EntryLease{}, ErrNotFound
	}
	lease, err := s.getLease(ctx, s.db, spaceID, collectionName, entryID, sessionID)
	if err != nil {
		return EntryLease{}, err
	}
	s.broadcast(spaceID, EventEnvelope{
		Type:       "entry.lease_renewed",
		SpaceID:    spaceID,
		EntryID:    entryID,
		OccurredAt: now,
		Payload:    map[string]any{"lease": lease},
	})
	return lease, nil
}

func (s *Service) ReleaseLease(ctx context.Context, spaceSlug, collectionName, entryID, sessionID string) error {
	spaceID, _, err := s.loadSpace(ctx, spaceSlug)
	if err != nil {
		return err
	}
	lease, _ := s.getLease(ctx, s.db, spaceID, collectionName, entryID, sessionID)
	_, err = s.db.ExecContext(ctx, `
DELETE FROM entry_leases
WHERE space_id = $1
  AND entry_id = $2
  AND collection_name = $4
  AND session_id = $3;
`, spaceID, entryID, sessionID, collectionName)
	if err != nil {
		return fmt.Errorf("release entry lease: %w", err)
	}
	if lease.EntryID != "" {
		s.broadcast(spaceID, EventEnvelope{
			Type:       "entry.lease_released",
			SpaceID:    spaceID,
			EntryID:    entryID,
			OccurredAt: time.Now().UTC(),
			Payload:    map[string]any{"lease": lease},
		})
	}
	return nil
}

func (s *Service) AssertMutationAllowed(ctx context.Context, spaceSlug, collectionName, entryID, sessionID string) error {
	spaceID, settings, err := s.loadSpace(ctx, spaceSlug)
	if err != nil {
		return err
	}
	lockingMode, err := s.effectiveEntryLockingMode(ctx, spaceID, collectionName, settings)
	if err != nil {
		return err
	}
	if lockingMode == "soft_warning" {
		return nil
	}
	lease, err := s.getLease(ctx, s.db, spaceID, collectionName, entryID, sessionID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		return err
	}
	if lease.SessionID != sessionID {
		return &LeaseConflictError{Lease: lease}
	}
	return nil
}

func (s *Service) getLease(ctx context.Context, q leaseQueryer, spaceID, collectionName, entryID, sessionID string) (EntryLease, error) {
	query := `
SELECT el.space_id, el.collection_name, el.entry_id, el.user_id, u.name, u.email, el.session_id,
       el.acquired_at, el.renewed_at, el.expires_at, COALESCE(e.slug, ''), COALESCE(e.data->>'title', e.data->>'name', e.slug, el.entry_id)
FROM entry_leases el
JOIN users u ON u.id = el.user_id
LEFT JOIN entries e ON e.id = el.entry_id
WHERE el.space_id = $1
  AND el.entry_id = $2
  AND el.expires_at > NOW()`
	args := []any{spaceID, entryID}
	if strings.TrimSpace(collectionName) != "" {
		query += `
  AND el.collection_name = $3`
		args = append(args, collectionName)
	}
	query += `
LIMIT 1;`

	var item EntryLease
	err := q.QueryRowContext(ctx, query, args...).Scan(
		&item.SpaceID,
		&item.CollectionName,
		&item.EntryID,
		&item.UserID,
		&item.UserName,
		&item.UserEmail,
		&item.SessionID,
		&item.AcquiredAt,
		&item.RenewedAt,
		&item.ExpiresAt,
		&item.Slug,
		&item.EntryTitle,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return EntryLease{}, ErrNotFound
		}
		return EntryLease{}, fmt.Errorf("get entry lease: %w", err)
	}
	item.IsCurrent = sessionID != "" && item.SessionID == sessionID
	item.LockedBy = item.UserName
	item.LockedAt = &item.AcquiredAt
	return item, nil
}

func (s *Service) getLeaseForUpdate(ctx context.Context, tx *sql.Tx, spaceID, entryID, sessionID string) (EntryLease, error) {
	query := `
SELECT el.space_id, el.collection_name, el.entry_id, el.user_id, u.name, u.email, el.session_id,
       el.acquired_at, el.renewed_at, el.expires_at, COALESCE(e.slug, ''), COALESCE(e.data->>'title', e.data->>'name', e.slug, el.entry_id)
FROM entry_leases el
JOIN users u ON u.id = el.user_id
JOIN entries e ON e.id = el.entry_id
WHERE el.space_id = $1
  AND el.entry_id = $2
FOR UPDATE;`
	var item EntryLease
	err := tx.QueryRowContext(ctx, query, spaceID, entryID).Scan(
		&item.SpaceID,
		&item.CollectionName,
		&item.EntryID,
		&item.UserID,
		&item.UserName,
		&item.UserEmail,
		&item.SessionID,
		&item.AcquiredAt,
		&item.RenewedAt,
		&item.ExpiresAt,
		&item.Slug,
		&item.EntryTitle,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return EntryLease{}, ErrNotFound
		}
		return EntryLease{}, fmt.Errorf("lock entry lease: %w", err)
	}
	item.IsCurrent = sessionID != "" && item.SessionID == sessionID
	item.LockedBy = item.UserName
	item.LockedAt = &item.AcquiredAt
	return item, nil
}

func (s *Service) handleAuditLog(log automation.AuditLog) {
	settings, err := s.loadSettingsBySpaceID(context.Background(), log.SpaceID)
	if err != nil || !settings.RealtimeEnabled || !settings.ActivityEnabled {
		return
	}
	actor := s.lookupActorSummary(context.Background(), log.ActorID)
	item := ActivityItem{
		ID:         log.ID,
		User:       actor.Name,
		Action:     humanizeAuditAction(log.Action),
		Target:     auditTarget(log),
		Collection: activityCollection(log.ResourceType, log.Details, auditTargetPath(log)),
		Timestamp:  log.CreatedAt,
		Type:       activityTypeForAction(log.Action),
	}
	if path := auditTargetPath(log); path != "" {
		item.TargetPath = path
	}
	s.broadcastActivity(log.SpaceID, item)
}

func (s *Service) handleEvent(event automation.Event) {
	switch event.Name {
	case "comment.created", "comment.approved", "comment.rejected", "form.submission.created":
	default:
		return
	}
	settings, err := s.loadSettingsBySpaceID(context.Background(), event.SpaceID)
	if err != nil || !settings.RealtimeEnabled || !settings.ActivityEnabled {
		return
	}
	item := ActivityItem{
		ID:         randomID("act"),
		User:       "System",
		Action:     humanizeAuditAction(event.Name),
		Target:     eventTarget(event),
		Collection: activityCollection("", event.Data, ""),
		Timestamp:  event.Timestamp,
		Type:       activityTypeForAction(event.Name),
	}
	s.broadcastActivity(event.SpaceID, item)
}

func (s *Service) broadcastActivity(spaceID string, item ActivityItem) {
	if settings, err := s.loadSettingsBySpaceID(context.Background(), spaceID); err != nil || !settings.RealtimeEnabled || !settings.ActivityEnabled {
		return
	}
	s.broadcast(spaceID, EventEnvelope{
		Type:       "activity.created",
		SpaceID:    spaceID,
		OccurredAt: item.Timestamp,
		Payload:    map[string]any{"item": item},
	})
}

func (s *Service) broadcastPresence(ctx context.Context, spaceID string) error {
	settings, err := s.loadSettingsBySpaceID(ctx, spaceID)
	if err != nil {
		return err
	}
	if !settings.RealtimeEnabled || !settings.PresenceEnabled {
		s.broadcast(spaceID, EventEnvelope{
			Type:       "presence.updated",
			SpaceID:    spaceID,
			OccurredAt: time.Now().UTC(),
			Payload:    map[string]any{"users": []PresenceUser{}},
		})
		return nil
	}
	s.broadcast(spaceID, EventEnvelope{
		Type:       "presence.updated",
		SpaceID:    spaceID,
		OccurredAt: time.Now().UTC(),
		Payload:    map[string]any{"users": true},
	})
	return nil
}

func (s *Service) broadcast(spaceID string, envelope EventEnvelope) {
	s.mu.RLock()
	items := make([]subscriber, 0, len(s.subscribers[spaceID]))
	for _, sub := range s.subscribers[spaceID] {
		items = append(items, sub)
	}
	s.mu.RUnlock()
	for _, sub := range items {
		filtered, ok := s.filterEnvelopeForSubscriber(spaceID, sub, envelope)
		if !ok {
			continue
		}
		select {
		case sub.ch <- filtered:
		default:
		}
	}
}

func (s *Service) listPresence(ctx context.Context, spaceID string, settings Settings, allowedCollections map[string]struct{}) ([]PresenceUser, error) {
	if !settings.RealtimeEnabled || !settings.PresenceEnabled {
		return []PresenceUser{}, nil
	}
	s.mu.RLock()
	sessions := make([]*presenceSession, 0, len(s.presence[spaceID]))
	for _, session := range s.presence[spaceID] {
		copyItem := *session
		sessions = append(sessions, &copyItem)
	}
	s.mu.RUnlock()

	now := time.Now().UTC()
	items := map[string]PresenceUser{}
	for _, session := range sessions {
		if session == nil || strings.TrimSpace(session.UserID) == "" {
			continue
		}
		if !collectionAllowed(allowedCollections, session.Collection) {
			continue
		}
		status := session.Status
		if settings.IdleTimeoutSecs > 0 && now.Sub(session.LastSeen) > time.Duration(settings.IdleTimeoutSecs)*time.Second {
			status = "idle"
		}
		current, ok := items[session.UserID]
		if !ok || presencePriority(status, session.LastSeen).after(presencePriority(current.Status, current.LastSeen)) {
			items[session.UserID] = PresenceUser{
				ID:              session.UserID,
				Name:            session.Name,
				Email:           session.Email,
				Status:          status,
				Workspace:       session.Workspace,
				ActivityKind:    session.ActivityKind,
				Location:        session.Location,
				LocationLabel:   session.LocationLabel,
				Collection:      session.Collection,
				EntryID:         session.EntryID,
				FieldName:       session.FieldName,
				Locale:          session.Locale,
				DocumentSession: session.DocumentSession,
				ThreadID:        session.ThreadID,
				LastSeen:        session.LastSeen,
			}
		}
	}
	result := make([]PresenceUser, 0, len(items))
	for _, item := range items {
		result = append(result, item)
	}
	sortPresence(result)
	return result, nil
}

func buildDocumentSessions(users []PresenceUser) []DocumentSession {
	items := map[string]*DocumentSession{}
	for _, user := range users {
		if user.Status != "editing" || strings.TrimSpace(user.DocumentSession) == "" {
			continue
		}
		key := strings.TrimSpace(user.DocumentSession)
		current := items[key]
		if current == nil {
			current = &DocumentSession{
				Key:              key,
				Collection:       strings.TrimSpace(user.Collection),
				EntryID:          strings.TrimSpace(user.EntryID),
				EntryLabel:       strings.TrimSpace(user.LocationLabel),
				FieldName:        strings.TrimSpace(user.FieldName),
				Locale:           strings.TrimSpace(user.Locale),
				Workspace:        strings.TrimSpace(user.Workspace),
				ActivityKind:     strings.TrimSpace(user.ActivityKind),
				Shared:           false,
				ParticipantCount: 0,
				LastSeen:         user.LastSeen,
				Users:            []PresenceUser{},
			}
			items[key] = current
		}
		current.Users = append(current.Users, user)
		current.ParticipantCount++
		if user.LastSeen.After(current.LastSeen) {
			current.LastSeen = user.LastSeen
		}
	}

	result := make([]DocumentSession, 0, len(items))
	for _, item := range items {
		item.Shared = item.ParticipantCount > 1
		sortPresence(item.Users)
		if len(item.Users) > 0 {
			item.Workspace = strings.TrimSpace(item.Users[0].Workspace)
			item.ActivityKind = strings.TrimSpace(item.Users[0].ActivityKind)
		}
		result = append(result, *item)
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].ParticipantCount != result[j].ParticipantCount {
			return result[i].ParticipantCount > result[j].ParticipantCount
		}
		return result[i].LastSeen.After(result[j].LastSeen)
	})
	return result
}

func (s *Service) listActivity(ctx context.Context, spaceID string, settings Settings, allowedCollections map[string]struct{}) ([]ActivityItem, error) {
	if !settings.RealtimeEnabled || !settings.ActivityEnabled {
		return []ActivityItem{}, nil
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT al.id, COALESCE(u.name, ''), al.action, al.resource_type, al.resource_id, al.details, al.created_at
FROM audit_logs al
LEFT JOIN users u ON u.id = al.actor_id
WHERE al.space_id = $1
ORDER BY al.created_at DESC
LIMIT 50;
`, spaceID)
	if err != nil {
		return nil, fmt.Errorf("list collaboration activity: %w", err)
	}
	defer rows.Close()
	items := make([]ActivityItem, 0, 50)
	for rows.Next() {
		var (
			id           string
			userName     string
			action       string
			resourceType string
			resourceID   string
			detailsJSON  []byte
			createdAt    time.Time
		)
		if err := rows.Scan(&id, &userName, &action, &resourceType, &resourceID, &detailsJSON, &createdAt); err != nil {
			return nil, fmt.Errorf("scan collaboration activity: %w", err)
		}
		var details map[string]any
		_ = json.Unmarshal(detailsJSON, &details)
		item := ActivityItem{
			ID:         id,
			User:       fallbackUserName(userName),
			Action:     humanizeAuditAction(action),
			Target:     detailsTarget(resourceType, resourceID, details),
			Collection: activityCollection(resourceType, details, ""),
			Timestamp:  createdAt,
			Type:       activityTypeForAction(action),
		}
		if path := detailsTargetPath(resourceType, resourceID, details); path != "" {
			item.TargetPath = path
		}
		if !collectionAllowed(allowedCollections, activityCollection(resourceType, details, item.TargetPath)) {
			continue
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Service) loadSpace(ctx context.Context, spaceSlug string) (string, Settings, error) {
	var (
		spaceID  string
		siteJSON []byte
	)
	err := s.db.QueryRowContext(ctx, `
SELECT id, site_settings
FROM spaces
WHERE slug = $1;
`, spaceSlug).Scan(&spaceID, &siteJSON)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", Settings{}, ErrNotFound
		}
		return "", Settings{}, fmt.Errorf("load collaboration space: %w", err)
	}
	site := schema.DefaultSiteSettings("")
	if len(siteJSON) > 0 {
		if err := json.Unmarshal(siteJSON, &site); err != nil {
			return "", Settings{}, fmt.Errorf("decode space settings: %w", err)
		}
	}
	return spaceID, site.Collaboration, nil
}

func (s *Service) loadSettingsBySpaceID(ctx context.Context, spaceID string) (Settings, error) {
	var siteJSON []byte
	err := s.db.QueryRowContext(ctx, `
SELECT site_settings
FROM spaces
WHERE id = $1;
`, spaceID).Scan(&siteJSON)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Settings{}, ErrNotFound
		}
		return Settings{}, fmt.Errorf("load collaboration settings: %w", err)
	}
	site := schema.DefaultSiteSettings("")
	if len(siteJSON) > 0 {
		if err := json.Unmarshal(siteJSON, &site); err != nil {
			return Settings{}, fmt.Errorf("decode collaboration settings: %w", err)
		}
	}
	return site.Collaboration, nil
}

func (s *Service) lookupActorSummary(ctx context.Context, userID string) ActorSummary {
	if strings.TrimSpace(userID) == "" {
		return ActorSummary{Name: "System"}
	}
	var actor ActorSummary
	err := s.db.QueryRowContext(ctx, `
SELECT id, name, email
FROM users
WHERE id = $1;
`, userID).Scan(&actor.UserID, &actor.Name, &actor.Email)
	if err != nil {
		return ActorSummary{UserID: userID, Name: "System"}
	}
	return actor
}

func normalizePresenceStatus(value string) string {
	switch strings.TrimSpace(value) {
	case "editing", "idle":
		return strings.TrimSpace(value)
	default:
		return "online"
	}
}

type presenceRank struct {
	priority int
	lastSeen time.Time
}

func (p presenceRank) after(other presenceRank) bool {
	if p.priority != other.priority {
		return p.priority > other.priority
	}
	return p.lastSeen.After(other.lastSeen)
}

func presencePriority(status string, lastSeen time.Time) presenceRank {
	priority := 1
	switch status {
	case "editing":
		priority = 3
	case "online":
		priority = 2
	case "idle":
		priority = 1
	}
	return presenceRank{priority: priority, lastSeen: lastSeen}
}

func sortPresence(items []PresenceUser) {
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if presencePriority(items[j].Status, items[j].LastSeen).after(presencePriority(items[i].Status, items[i].LastSeen)) {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
}

func fallbackUserName(name string) string {
	if strings.TrimSpace(name) == "" {
		return "System"
	}
	return name
}

func humanizeAuditAction(action string) string {
	switch action {
	case "entry.created":
		return "created"
	case "entry.updated":
		return "updated"
	case "entry.deleted":
		return "deleted"
	case "entry.published":
		return "published"
	case "entry.unpublished":
		return "unpublished"
	case "entry.version_restored":
		return "restored a version of"
	case "entry.scheduled":
		return "scheduled"
	case "comment.created":
		return "received a comment on"
	case "comment.approved":
		return "approved a comment on"
	case "comment.rejected":
		return "rejected a comment on"
	default:
		action = strings.ReplaceAll(action, ".", " ")
		return strings.TrimSpace(action)
	}
}

func activityTypeForAction(action string) string {
	switch {
	case strings.Contains(action, "created"):
		return "create"
	case strings.Contains(action, "deleted"), strings.Contains(action, "rejected"):
		return "delete"
	case strings.Contains(action, "published"), strings.Contains(action, "approved"):
		return "publish"
	default:
		return "update"
	}
}

func auditTarget(log automation.AuditLog) string {
	return detailsTarget(log.ResourceType, log.ResourceID, log.Details)
}

func auditTargetPath(log automation.AuditLog) string {
	return detailsTargetPath(log.ResourceType, log.ResourceID, log.Details)
}

func detailsTarget(resourceType, resourceID string, details map[string]any) string {
	if slug, _ := details["slug"].(string); strings.TrimSpace(slug) != "" {
		return slug
	}
	return resourceID
}

func detailsTargetPath(resourceType, resourceID string, details map[string]any) string {
	switch resourceType {
	case "entry":
		collection := ""
		if value, ok := details["collection"].(string); ok {
			collection = value
		}
		if collection != "" && resourceID != "" {
			return fmt.Sprintf("/content/%s/%s", collection, resourceID)
		}
	}
	return ""
}

func activityCollection(resourceType string, details map[string]any, targetPath string) string {
	if value, ok := details["collection"].(string); ok && strings.TrimSpace(value) != "" {
		return strings.TrimSpace(value)
	}
	if resourceType == "collection" {
		if value, ok := details["name"].(string); ok && strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	if strings.HasPrefix(targetPath, "/content/") {
		parts := strings.Split(strings.TrimPrefix(targetPath, "/content/"), "/")
		if len(parts) > 0 {
			return strings.TrimSpace(parts[0])
		}
	}
	return ""
}

func eventTarget(event automation.Event) string {
	if comment, ok := event.Data["comment"].(map[string]any); ok {
		if value, ok := comment["entry_title"].(string); ok && strings.TrimSpace(value) != "" {
			return value
		}
	}
	meta, _ := event.Data["meta"].(map[string]any)
	if resourceID, ok := meta["resource_id"].(string); ok {
		return resourceID
	}
	return event.Name
}

func randomID(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}

func firstNonEmptyString(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func collectionSet(names []string) map[string]struct{} {
	if len(names) == 0 {
		return nil
	}
	allowed := make(map[string]struct{}, len(names))
	for _, name := range names {
		trimmed := strings.TrimSpace(name)
		if trimmed == "" {
			continue
		}
		allowed[trimmed] = struct{}{}
	}
	if len(allowed) == 0 {
		return nil
	}
	return allowed
}

func collectionAllowed(allowed map[string]struct{}, name string) bool {
	if len(allowed) == 0 {
		return true
	}
	_, ok := allowed[strings.TrimSpace(name)]
	return ok
}

func (s *Service) filterEnvelopeForSubscriber(spaceID string, sub subscriber, envelope EventEnvelope) (EventEnvelope, bool) {
	switch envelope.Type {
	case "presence.updated":
		settings, err := s.loadSettingsBySpaceID(context.Background(), spaceID)
		if err != nil {
			return EventEnvelope{}, false
		}
		users, err := s.listPresence(context.Background(), spaceID, settings, sub.allowedCollections)
		if err != nil {
			return EventEnvelope{}, false
		}
		envelope.Payload = map[string]any{
			"users":             users,
			"document_sessions": buildDocumentSessions(users),
		}
		return envelope, true
	case "activity.created":
		if item, ok := envelope.Payload["item"].(ActivityItem); ok {
			if !collectionAllowed(sub.allowedCollections, firstNonEmptyString(item.Collection, activityCollection("", map[string]any{}, item.TargetPath))) {
				return EventEnvelope{}, false
			}
			return envelope, true
		}
		if raw, ok := envelope.Payload["item"].(map[string]any); ok {
			path, _ := raw["target_path"].(string)
			collectionName, _ := raw["collection"].(string)
			if !collectionAllowed(sub.allowedCollections, firstNonEmptyString(collectionName, activityCollection("", raw, path))) {
				return EventEnvelope{}, false
			}
			return envelope, true
		}
		return EventEnvelope{}, false
	case "entry.lease_acquired", "entry.lease_renewed", "entry.lease_taken_over", "entry.lease_released":
		if lease, ok := envelope.Payload["lease"].(EntryLease); ok {
			if !collectionAllowed(sub.allowedCollections, lease.CollectionName) {
				return EventEnvelope{}, false
			}
			return envelope, true
		}
		if raw, ok := envelope.Payload["lease"].(map[string]any); ok {
			collectionName, _ := raw["collection_name"].(string)
			if !collectionAllowed(sub.allowedCollections, collectionName) {
				return EventEnvelope{}, false
			}
			return envelope, true
		}
		return EventEnvelope{}, false
	case "document.session.updated":
		if state, ok := envelope.Payload["state"].(DocumentStateNotice); ok {
			if !collectionAllowed(sub.allowedCollections, state.CollectionName) {
				return EventEnvelope{}, false
			}
			return envelope, true
		}
		if raw, ok := envelope.Payload["state"].(map[string]any); ok {
			collectionName, _ := raw["collection_name"].(string)
			if !collectionAllowed(sub.allowedCollections, collectionName) {
				return EventEnvelope{}, false
			}
			return envelope, true
		}
		return EventEnvelope{}, false
	default:
		return envelope, true
	}
}
