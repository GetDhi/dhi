package automation

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"dhi/internal/extensionspec"
	"dhi/internal/mail"
	"dhi/internal/regional"
)

var ErrNotFound = errors.New("not found")
var ErrInvalid = errors.New("invalid automation input")

type Service struct {
	disabled       bool
	db             *sql.DB
	mail           *mail.Service
	client         *http.Client
	extensions     ActionProvider
	mu             sync.RWMutex
	eventListeners []func(Event)
	auditListeners []func(AuditLog)
}

type ActionProvider interface {
	EnabledActionTypes(ctx context.Context, spaceSlug string) ([]extensionspec.ActionType, error)
}

var extensionActionTypes = map[string]extensionspec.ActionType{}

func RegisterExtensionActionTypes(definitions []extensionspec.ActionType) {
	next := map[string]extensionspec.ActionType{}
	for _, definition := range definitions {
		key := strings.TrimSpace(strings.ToLower(definition.Key))
		if key == "" {
			continue
		}
		next[key] = definition
	}
	extensionActionTypes = next
}

func RegisteredExtensionActionTypes() []extensionspec.ActionType {
	items := make([]extensionspec.ActionType, 0, len(extensionActionTypes))
	for _, definition := range extensionActionTypes {
		items = append(items, definition)
	}
	return items
}

type Event struct {
	Name      string         `json:"event"`
	Timestamp time.Time      `json:"timestamp"`
	SpaceID   string         `json:"space_id"`
	Data      map[string]any `json:"data"`
}

type Webhook struct {
	ID            string         `json:"id"`
	SpaceID       string         `json:"space_id"`
	Name          string         `json:"name"`
	URL           string         `json:"url"`
	Events        []string       `json:"events"`
	Secret        string         `json:"secret,omitempty"`
	Headers       map[string]any `json:"headers"`
	Enabled       bool           `json:"enabled"`
	RetryCount    int            `json:"retry_count"`
	LastTriggered *time.Time     `json:"last_triggered,omitempty"`
	LastStatus    string         `json:"last_status"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

type WebhookLog struct {
	ID           string    `json:"id"`
	WebhookID    string    `json:"webhook_id"`
	Event        string    `json:"event"`
	Status       string    `json:"status"`
	ResponseCode int       `json:"response_code"`
	ResponseBody string    `json:"response_body"`
	DurationMS   int       `json:"duration_ms"`
	CreatedAt    time.Time `json:"created_at"`
}

type Flow struct {
	ID            string         `json:"id"`
	SpaceID       string         `json:"space_id"`
	Name          string         `json:"name"`
	TriggerType   string         `json:"trigger_type"`
	TriggerConfig map[string]any `json:"trigger_config"`
	Steps         []FlowStep     `json:"steps"`
	Enabled       bool           `json:"enabled"`
	LastRun       *time.Time     `json:"last_run,omitempty"`
	RunCount      int            `json:"run_count"`
	NextRunAt     *time.Time     `json:"next_run_at,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

type FlowStep struct {
	Type       string         `json:"type"`
	Label      string         `json:"label"`
	Config     map[string]any `json:"config"`
	Conditions []Condition    `json:"conditions,omitempty"`
}

type Condition struct {
	Field string `json:"field"`
	Op    string `json:"op"`
	Value string `json:"value"`
}

type FlowRun struct {
	ID          string           `json:"id"`
	FlowID      string           `json:"flow_id"`
	SpaceID     string           `json:"space_id"`
	Status      string           `json:"status"`
	TriggerData map[string]any   `json:"trigger_data"`
	StepsLog    []map[string]any `json:"steps_log"`
	Error       string           `json:"error"`
	StartedAt   time.Time        `json:"started_at"`
	CompletedAt *time.Time       `json:"completed_at,omitempty"`
}

type AuditLog struct {
	ID           string         `json:"id"`
	SpaceID      string         `json:"space_id"`
	ActorID      string         `json:"actor_id"`
	Action       string         `json:"action"`
	ResourceType string         `json:"resource_type"`
	ResourceID   string         `json:"resource_id"`
	Details      map[string]any `json:"details"`
	CreatedAt    time.Time      `json:"created_at"`
}

type CreateWebhookInput struct {
	Name       string         `json:"name"`
	URL        string         `json:"url"`
	Events     []string       `json:"events"`
	Secret     string         `json:"secret"`
	Headers    map[string]any `json:"headers"`
	Enabled    bool           `json:"enabled"`
	RetryCount int            `json:"retry_count"`
}

type UpdateWebhookInput struct {
	Name       string         `json:"name"`
	URL        string         `json:"url"`
	Events     []string       `json:"events"`
	Secret     string         `json:"secret"`
	Headers    map[string]any `json:"headers"`
	Enabled    bool           `json:"enabled"`
	RetryCount int            `json:"retry_count"`
}

type CreateFlowInput struct {
	Name          string         `json:"name"`
	TriggerType   string         `json:"trigger_type"`
	TriggerConfig map[string]any `json:"trigger_config"`
	Steps         []FlowStep     `json:"steps"`
	Enabled       bool           `json:"enabled"`
}

func NewService(db *sql.DB, mailService *mail.Service, providers ...ActionProvider) *Service {
	var provider ActionProvider
	if len(providers) > 0 {
		provider = providers[0]
	}
	return &Service{
		db:         db,
		mail:       mailService,
		client:     &http.Client{Timeout: 10 * time.Second},
		extensions: provider,
	}
}

// DisableExecution prevents demo events and schedules from performing actions.
// Call before serving requests or starting workers.
func (s *Service) DisableExecution() { s.disabled = true }

func (s *Service) EnabledActionTypes(ctx context.Context, spaceSlug string) ([]extensionspec.ActionType, error) {
	if s.extensions == nil {
		return RegisteredExtensionActionTypes(), nil
	}
	return s.extensions.EnabledActionTypes(ctx, spaceSlug)
}

func (s *Service) ListWebhooks(ctx context.Context, spaceSlug string) ([]Webhook, error) {
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT id, space_id, name, url, events, secret, headers, enabled, retry_count, last_triggered, last_status, created_at, updated_at
FROM webhooks
WHERE space_id = $1
ORDER BY created_at DESC;
`, spaceID)
	if err != nil {
		return nil, fmt.Errorf("list webhooks: %w", err)
	}
	defer rows.Close()

	webhooks := []Webhook{}
	for rows.Next() {
		webhook, err := scanWebhook(rows)
		if err != nil {
			return nil, err
		}
		webhooks = append(webhooks, webhook)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate webhooks: %w", err)
	}
	return webhooks, nil
}

func (s *Service) CreateWebhook(ctx context.Context, spaceSlug string, input CreateWebhookInput) (Webhook, error) {
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return Webhook{}, err
	}
	input.Events = NormalizeEventNames(input.Events)
	if err := validateWebhookInput(input); err != nil {
		return Webhook{}, err
	}
	eventsJSON, _ := json.Marshal(input.Events)
	headersJSON, _ := json.Marshal(input.Headers)
	now := time.Now().UTC()
	id, _ := randomID("whk")
	webhook := Webhook{
		ID:         id,
		SpaceID:    spaceID,
		Name:       strings.TrimSpace(input.Name),
		URL:        strings.TrimSpace(input.URL),
		Events:     input.Events,
		Secret:     strings.TrimSpace(input.Secret),
		Headers:    input.Headers,
		Enabled:    input.Enabled,
		RetryCount: min(10, max(1, input.RetryCount)),
		LastStatus: "",
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	_, err = s.db.ExecContext(ctx, `
INSERT INTO webhooks (id, space_id, name, url, events, secret, headers, enabled, retry_count, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $10);
`, webhook.ID, webhook.SpaceID, webhook.Name, webhook.URL, eventsJSON, webhook.Secret, headersJSON, webhook.Enabled, webhook.RetryCount, now)
	if err != nil {
		return Webhook{}, fmt.Errorf("insert webhook: %w", err)
	}
	return webhook, nil
}

func (s *Service) UpdateWebhook(ctx context.Context, spaceSlug, webhookID string, input UpdateWebhookInput) (Webhook, error) {
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return Webhook{}, err
	}
	input.Events = NormalizeEventNames(input.Events)
	if err := validateWebhookFields(input.Name, input.URL, input.Events); err != nil {
		return Webhook{}, err
	}
	existing, err := s.getWebhook(ctx, spaceID, webhookID)
	if err != nil {
		return Webhook{}, err
	}
	eventsJSON, _ := json.Marshal(input.Events)
	headersJSON, _ := json.Marshal(input.Headers)
	now := time.Now().UTC()
	webhook := existing
	webhook.Name = strings.TrimSpace(input.Name)
	webhook.URL = strings.TrimSpace(input.URL)
	webhook.Events = append([]string(nil), input.Events...)
	webhook.Secret = strings.TrimSpace(input.Secret)
	webhook.Headers = cloneMap(input.Headers)
	webhook.Enabled = input.Enabled
	webhook.RetryCount = min(10, max(1, input.RetryCount))
	webhook.UpdatedAt = now

	_, err = s.db.ExecContext(ctx, `
UPDATE webhooks
SET name = $3,
    url = $4,
    events = $5,
    secret = $6,
    headers = $7,
    enabled = $8,
    retry_count = $9,
    updated_at = $10
WHERE id = $1 AND space_id = $2;
`, webhook.ID, spaceID, webhook.Name, webhook.URL, eventsJSON, webhook.Secret, headersJSON, webhook.Enabled, webhook.RetryCount, now)
	if err != nil {
		return Webhook{}, fmt.Errorf("update webhook: %w", err)
	}
	return webhook, nil
}

func (s *Service) DeleteWebhook(ctx context.Context, spaceSlug, webhookID string) error {
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return err
	}
	result, err := s.db.ExecContext(ctx, `
DELETE FROM webhooks
WHERE id = $1 AND space_id = $2;
`, webhookID, spaceID)
	if err != nil {
		return fmt.Errorf("delete webhook: %w", err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return nil
}

type HistoryQuery struct {
	Page, Limit int
}

type WebhookLogPage struct {
	Logs  []WebhookLog `json:"logs"`
	Total int          `json:"total"`
	Page  int          `json:"page"`
	Limit int          `json:"limit"`
}

type FlowRunPage struct {
	Runs  []FlowRun `json:"runs"`
	Total int       `json:"total"`
	Page  int       `json:"page"`
	Limit int       `json:"limit"`
}

func historyPage(query HistoryQuery, total int) HistoryQuery {
	if query.Limit == 0 {
		query.Limit = 25
	}
	query.Limit = min(100, max(1, query.Limit))
	query.Page = min(max(1, query.Page), max(1, (total+query.Limit-1)/query.Limit))
	return query
}

func (s *Service) ListWebhookLogs(ctx context.Context, spaceSlug, webhookID string, query HistoryQuery) (WebhookLogPage, error) {
	result := WebhookLogPage{Logs: []WebhookLog{}}
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return result, err
	}
	// Use one snapshot so counts and rows agree while deliveries arrive or are removed.
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	var exists bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM webhooks WHERE space_id=$1 AND id=$2)`, spaceID, webhookID).Scan(&exists); err != nil {
		return result, err
	}
	if !exists {
		return result, ErrNotFound
	}
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM webhook_logs WHERE space_id=$1 AND webhook_id=$2`, spaceID, webhookID).Scan(&result.Total); err != nil {
		return result, err
	}
	query = historyPage(query, result.Total)
	result.Page, result.Limit = query.Page, query.Limit
	rows, err := tx.QueryContext(ctx, `
SELECT id, webhook_id, event, status, response_code, response_body, duration_ms, created_at
FROM webhook_logs WHERE space_id=$1 AND webhook_id=$2
ORDER BY created_at DESC, id DESC LIMIT $3 OFFSET $4`, spaceID, webhookID, query.Limit, (query.Page-1)*query.Limit)
	if err != nil {
		return result, fmt.Errorf("list webhook logs: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var log WebhookLog
		if err := rows.Scan(&log.ID, &log.WebhookID, &log.Event, &log.Status, &log.ResponseCode, &log.ResponseBody, &log.DurationMS, &log.CreatedAt); err != nil {
			return result, err
		}
		result.Logs = append(result.Logs, log)
	}
	if err := rows.Err(); err != nil {
		return result, err
	}
	rows.Close()
	return result, tx.Commit()
}

func (s *Service) TestWebhook(ctx context.Context, spaceSlug, webhookID string) error {
	if s.disabled {
		return fmt.Errorf("webhook delivery is disabled in this demo")
	}
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return err
	}
	webhook, err := s.getWebhook(ctx, spaceID, webhookID)
	if err != nil {
		return err
	}
	event := Event{
		Name:      "webhook.test",
		Timestamp: time.Now().UTC(),
		SpaceID:   spaceID,
		Data: EventPayload("webhook", webhook.ID, map[string]any{
			"message": "test delivery",
			"webhook": map[string]any{
				"id":      webhook.ID,
				"name":    webhook.Name,
				"url":     webhook.URL,
				"enabled": webhook.Enabled,
			},
		}),
	}
	go s.deliverWebhook(context.Background(), webhook, event)
	return nil
}

func (s *Service) ListFlows(ctx context.Context, spaceSlug string) ([]Flow, error) {
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT id, space_id, name, trigger_type, trigger_config, steps, enabled, last_run, run_count, next_run_at, created_at, updated_at
FROM flows
WHERE space_id = $1
ORDER BY created_at DESC;
`, spaceID)
	if err != nil {
		return nil, fmt.Errorf("list flows: %w", err)
	}
	defer rows.Close()
	flows := []Flow{}
	for rows.Next() {
		flow, err := scanFlow(rows)
		if err != nil {
			return nil, err
		}
		flows = append(flows, flow)
	}
	return flows, rows.Err()
}

func (s *Service) CreateFlow(ctx context.Context, spaceSlug string, input CreateFlowInput) (Flow, error) {
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return Flow{}, err
	}
	if err := s.validateFlowInput(ctx, spaceSlug, input); err != nil {
		return Flow{}, err
	}
	triggerJSON, _ := json.Marshal(input.TriggerConfig)
	stepsJSON, _ := json.Marshal(input.Steps)
	now := time.Now().UTC()
	id, _ := randomID("flw")
	flow := Flow{
		ID:            id,
		SpaceID:       spaceID,
		Name:          strings.TrimSpace(input.Name),
		TriggerType:   input.TriggerType,
		TriggerConfig: input.TriggerConfig,
		Steps:         input.Steps,
		Enabled:       input.Enabled,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if flow.TriggerType == "schedule" && flow.Enabled {
		region, err := regional.Load(ctx, s.db, spaceID)
		if err != nil {
			return Flow{}, err
		}
		next, err := nextScheduledTime(now, flow.TriggerConfig, region.Location())
		if err != nil {
			return Flow{}, err
		}
		flow.NextRunAt = &next
	}
	_, err = s.db.ExecContext(ctx, `
INSERT INTO flows (id, space_id, name, trigger_type, trigger_config, steps, enabled, last_run, run_count, next_run_at, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, NULL, 0, $8, $9, $9);
`, flow.ID, flow.SpaceID, flow.Name, flow.TriggerType, triggerJSON, stepsJSON, flow.Enabled, flow.NextRunAt, now)
	if err != nil {
		return Flow{}, fmt.Errorf("insert flow: %w", err)
	}
	return flow, nil
}

func (s *Service) UpdateFlow(ctx context.Context, spaceSlug, flowID string, input CreateFlowInput) (Flow, error) {
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return Flow{}, err
	}
	if err := s.validateFlowInput(ctx, spaceSlug, input); err != nil {
		return Flow{}, err
	}
	var next *time.Time
	if input.TriggerType == "schedule" && input.Enabled {
		region, err := regional.Load(ctx, s.db, spaceID)
		if err != nil {
			return Flow{}, err
		}
		value, err := nextScheduledTime(time.Now().UTC(), input.TriggerConfig, region.Location())
		if err != nil {
			return Flow{}, err
		}
		next = &value
	}
	triggerJSON, _ := json.Marshal(input.TriggerConfig)
	stepsJSON, _ := json.Marshal(input.Steps)
	flow, err := scanFlow(s.db.QueryRowContext(ctx, `UPDATE flows SET name=$3, trigger_type=$4, trigger_config=$5, steps=$6, enabled=$7, next_run_at=$8, updated_at=NOW() WHERE id=$1 AND space_id=$2 RETURNING id, space_id, name, trigger_type, trigger_config, steps, enabled, last_run, run_count, next_run_at, created_at, updated_at`, flowID, spaceID, strings.TrimSpace(input.Name), input.TriggerType, triggerJSON, stepsJSON, input.Enabled, next))
	if errors.Is(err, sql.ErrNoRows) {
		return Flow{}, ErrNotFound
	}
	return flow, err
}

func (s *Service) DeleteFlow(ctx context.Context, spaceSlug, flowID string) error {
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return err
	}
	result, err := s.db.ExecContext(ctx, `DELETE FROM flows WHERE id=$1 AND space_id=$2`, flowID, spaceID)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err == nil && count == 0 {
		return ErrNotFound
	}
	return err
}

func (s *Service) ListFlowRuns(ctx context.Context, spaceSlug, flowID string, query HistoryQuery) (FlowRunPage, error) {
	result := FlowRunPage{Runs: []FlowRun{}}
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return result, err
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	var exists bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM flows WHERE space_id=$1 AND id=$2)`, spaceID, flowID).Scan(&exists); err != nil {
		return result, err
	}
	if !exists {
		return result, ErrNotFound
	}
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM flow_runs WHERE space_id=$1 AND flow_id=$2`, spaceID, flowID).Scan(&result.Total); err != nil {
		return result, err
	}
	query = historyPage(query, result.Total)
	result.Page, result.Limit = query.Page, query.Limit
	rows, err := tx.QueryContext(ctx, `
SELECT id, flow_id, space_id, status, trigger_data, steps_log, error, started_at, completed_at
FROM flow_runs WHERE space_id=$1 AND flow_id=$2
ORDER BY started_at DESC, id DESC LIMIT $3 OFFSET $4`, spaceID, flowID, query.Limit, (query.Page-1)*query.Limit)
	if err != nil {
		return result, fmt.Errorf("list flow runs: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		run, err := scanFlowRun(rows)
		if err != nil {
			return result, err
		}
		result.Runs = append(result.Runs, run)
	}
	if err := rows.Err(); err != nil {
		return result, err
	}
	rows.Close()
	return result, tx.Commit()
}

type AuditLogQuery struct {
	Page, Limit              int
	Search, Action, Resource string
}

type AuditLogPage struct {
	Logs      []AuditLog `json:"logs"`
	Total     int        `json:"total"`
	Page      int        `json:"page"`
	Limit     int        `json:"limit"`
	Actions   []string   `json:"actions"`
	Resources []string   `json:"resources"`
}

func (s *Service) ListAuditLogs(ctx context.Context, spaceSlug string, query AuditLogQuery) (AuditLogPage, error) {
	result := AuditLogPage{Logs: []AuditLog{}, Actions: []string{}, Resources: []string{}}
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return result, err
	}
	query.Limit = min(100, max(1, query.Limit))
	query.Page = max(1, query.Page)
	const filter = ` WHERE space_id = $1 AND ($2 = '' OR action = $2) AND ($3 = '' OR resource_type = $3)
 AND ($4 = '' OR strpos(lower(action || ' ' || resource_type || ' ' || resource_id || ' ' || actor_id), lower($4)) > 0)`
	args := []any{spaceID, query.Action, query.Resource, strings.TrimSpace(query.Search)}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM audit_logs`+filter, args...).Scan(&result.Total); err != nil {
		return result, err
	}
	query.Page = min(query.Page, max(1, (result.Total+query.Limit-1)/query.Limit))
	result.Page, result.Limit = query.Page, query.Limit
	args = append(args, query.Limit, (query.Page-1)*query.Limit)
	rows, err := s.db.QueryContext(ctx, `SELECT id, space_id, actor_id, action, resource_type, resource_id, details, created_at FROM audit_logs`+filter+` ORDER BY created_at DESC, id DESC LIMIT $5 OFFSET $6`, args...)
	if err != nil {
		return result, fmt.Errorf("list audit logs: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		log, err := scanAuditLog(rows)
		if err != nil {
			return result, err
		}
		result.Logs = append(result.Logs, log)
	}
	if err := rows.Err(); err != nil {
		return result, err
	}
	rows.Close()
	facets, err := s.db.QueryContext(ctx, `SELECT DISTINCT action, resource_type FROM audit_logs WHERE space_id = $1 ORDER BY action, resource_type`, spaceID)
	if err != nil {
		return result, err
	}
	defer facets.Close()
	actions, resources := map[string]bool{}, map[string]bool{}
	for facets.Next() {
		var action, resource string
		if err := facets.Scan(&action, &resource); err != nil {
			return result, err
		}
		if !actions[action] {
			result.Actions = append(result.Actions, action)
			actions[action] = true
		}
		if !resources[resource] {
			result.Resources = append(result.Resources, resource)
			resources[resource] = true
		}
	}
	sort.Strings(result.Resources)
	return result, facets.Err()
}

func (s *Service) LogAudit(ctx context.Context, spaceID, actorID, action, resourceType, resourceID string, details map[string]any) error {
	detailsJSON, _ := json.Marshal(details)
	id, _ := randomID("aud")
	createdAt := time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `
INSERT INTO audit_logs (id, space_id, actor_id, action, resource_type, resource_id, details, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, NOW());
`, id, spaceID, actorID, action, resourceType, resourceID, detailsJSON)
	if err != nil {
		return fmt.Errorf("insert audit log: %w", err)
	}
	s.notifyAuditListeners(AuditLog{
		ID:           id,
		SpaceID:      spaceID,
		ActorID:      actorID,
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Details:      details,
		CreatedAt:    createdAt,
	})
	return nil
}

func (s *Service) EmitEvent(ctx context.Context, event Event) {
	if s.disabled {
		return
	}
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now().UTC()
	}
	s.notifyEventListeners(event)
	go s.dispatchEvent(context.Background(), event)
}

func (s *Service) SubscribeEvents(listener func(Event)) {
	if listener == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.eventListeners = append(s.eventListeners, listener)
}

func (s *Service) SubscribeAuditLogs(listener func(AuditLog)) {
	if listener == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.auditListeners = append(s.auditListeners, listener)
}

func (s *Service) notifyEventListeners(event Event) {
	s.mu.RLock()
	listeners := append([]func(Event){}, s.eventListeners...)
	s.mu.RUnlock()
	for _, listener := range listeners {
		go listener(event)
	}
}

func (s *Service) notifyAuditListeners(log AuditLog) {
	s.mu.RLock()
	listeners := append([]func(AuditLog){}, s.auditListeners...)
	s.mu.RUnlock()
	for _, listener := range listeners {
		go listener(log)
	}
}

func (s *Service) RunDueScheduledFlows(ctx context.Context) (int, error) {
	if s.disabled {
		return 0, nil
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT id, space_id, name, trigger_type, trigger_config, steps, enabled, last_run, run_count, next_run_at, created_at, updated_at
FROM flows
WHERE enabled = TRUE AND trigger_type = 'schedule' AND (next_run_at IS NULL OR next_run_at <= NOW())
ORDER BY next_run_at ASC;
`)
	if err != nil {
		return 0, fmt.Errorf("list due scheduled flows: %w", err)
	}
	defer rows.Close()
	flows := []Flow{}
	for rows.Next() {
		flow, err := scanFlow(rows)
		if err != nil {
			return 0, err
		}
		flows = append(flows, flow)
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	rows.Close()
	count := 0
	for _, flow := range flows {
		region, err := regional.Load(ctx, s.db, flow.SpaceID)
		if err != nil {
			return count, err
		}
		next, err := nextScheduledTime(time.Now().UTC(), flow.TriggerConfig, region.Location())
		if err != nil {
			return count, err
		}
		_, err = s.db.ExecContext(ctx, `
UPDATE flows
SET next_run_at = $2, updated_at = NOW()
WHERE id = $1;
`, flow.ID, next)
		if err != nil {
			return count, fmt.Errorf("update next scheduled flow run: %w", err)
		}
		if flow.NextRunAt != nil {
			s.runFlow(context.Background(), flow, map[string]any{"trigger": "schedule"})
			count++
		}
	}
	return count, rows.Err()
}

func (s *Service) dispatchEvent(ctx context.Context, event Event) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, space_id, name, url, events, secret, headers, enabled, retry_count, last_triggered, last_status, created_at, updated_at
FROM webhooks
WHERE space_id = $1 AND enabled = TRUE;
`, event.SpaceID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			webhook, err := scanWebhook(rows)
			if err != nil {
				continue
			}
			if contains(webhook.Events, event.Name) {
				go s.deliverWebhook(context.Background(), webhook, event)
			}
		}
	}

	flowRows, err := s.db.QueryContext(ctx, `
SELECT id, space_id, name, trigger_type, trigger_config, steps, enabled, last_run, run_count, next_run_at, created_at, updated_at
FROM flows
WHERE space_id = $1 AND enabled = TRUE AND trigger_type = 'event';
`, event.SpaceID)
	if err == nil {
		defer flowRows.Close()
		for flowRows.Next() {
			flow, err := scanFlow(flowRows)
			if err != nil {
				continue
			}
			if strings.TrimSpace(fmt.Sprint(flow.TriggerConfig["event"])) == event.Name {
				go s.runFlow(context.Background(), flow, event.Data)
			}
		}
	}
}

func (s *Service) deliverWebhook(ctx context.Context, webhook Webhook, event Event) {
	if s.disabled {
		return
	}
	payload, _ := json.Marshal(event)
	status := "failed"
	responseCode := 0
	responseBody := ""
	start := time.Now()
	for attempt := 0; attempt < max(1, webhook.RetryCount); attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhook.URL, bytes.NewReader(payload))
		if err != nil {
			responseBody = err.Error()
			break
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Dhi-Event", event.Name)
		if webhook.Secret != "" {
			mac := hmac.New(sha256.New, []byte(webhook.Secret))
			mac.Write(payload)
			req.Header.Set("X-Signature", hex.EncodeToString(mac.Sum(nil)))
		}
		for key, value := range webhook.Headers {
			req.Header.Set(key, fmt.Sprint(value))
		}
		resp, err := s.client.Do(req)
		if err != nil {
			responseBody = err.Error()
			time.Sleep(time.Duration(attempt+1) * 200 * time.Millisecond)
			continue
		}
		responseCode = resp.StatusCode
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		resp.Body.Close()
		responseBody = string(body)
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			status = "success"
			break
		}
		time.Sleep(time.Duration(attempt+1) * 200 * time.Millisecond)
	}
	now := time.Now().UTC()
	logID, _ := randomID("whl")
	_, _ = s.db.ExecContext(ctx, `
INSERT INTO webhook_logs (id, space_id, webhook_id, event, status, response_code, response_body, duration_ms, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);
`, logID, webhook.SpaceID, webhook.ID, event.Name, status, responseCode, truncate(responseBody, 2000), int(time.Since(start).Milliseconds()), now)
	_, _ = s.db.ExecContext(ctx, `
UPDATE webhooks
SET last_triggered = $2, last_status = $3, updated_at = $2
WHERE id = $1;
`, webhook.ID, now, status)
}

func (s *Service) runFlow(ctx context.Context, flow Flow, triggerData map[string]any) {
	if s.disabled {
		return
	}
	runID, _ := randomID("frn")
	stepsLog := []map[string]any{}
	startedAt := time.Now().UTC()
	status := "success"
	errorText := ""

	for _, step := range flow.Steps {
		if !matchesConditions(triggerData, step.Conditions) {
			stepsLog = append(stepsLog, map[string]any{"type": step.Type, "status": "skipped"})
			continue
		}

		stepStatus := "success"
		stepError := ""
		switch step.Type {
		case "log":
			if err := s.LogAudit(ctx, flow.SpaceID, "", "flow.log", "flow", flow.ID, map[string]any{"message": interpolate(configText(step.Config, "message"), triggerData), "flow_name": flow.Name}); err != nil {
				stepStatus = "failed"
				stepError = err.Error()
			}
		case "send_email":
			if s.mail == nil {
				stepStatus = "failed"
				stepError = "mail service is not configured"
			} else {
				err := s.mail.Send(ctx, mail.Message{
					ToEmail:  configString(step.Config, "to"),
					Subject:  configString(step.Config, "subject"),
					TextBody: interpolate(configText(step.Config, "text"), triggerData),
					HTMLBody: interpolate(configText(step.Config, "html"), triggerData),
				})
				if err != nil {
					stepStatus = "failed"
					stepError = err.Error()
				}
			}
		case "http_request":
			err := s.runFlowHTTPRequest(ctx, step, triggerData)
			if err != nil {
				stepStatus = "failed"
				stepError = err.Error()
			}
		default:
			if definition, ok := extensionActionTypes[step.Type]; ok {
				err := s.runExtensionFlowStep(ctx, flow.SpaceID, flow.ID, definition, step, triggerData)
				if err != nil {
					stepStatus = "failed"
					stepError = err.Error()
				}
			} else {
				stepStatus = "failed"
				stepError = "unsupported flow step"
			}
		}

		stepsLog = append(stepsLog, map[string]any{
			"type":   step.Type,
			"label":  step.Label,
			"status": stepStatus,
			"error":  stepError,
		})
		if stepStatus == "failed" {
			status = "failed"
			errorText = stepError
			break
		}
	}

	completedAt := time.Now().UTC()
	triggerJSON, _ := json.Marshal(triggerData)
	stepsJSON, _ := json.Marshal(stepsLog)
	_, _ = s.db.ExecContext(ctx, `
INSERT INTO flow_runs (id, flow_id, space_id, status, trigger_data, steps_log, error, started_at, completed_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);
`, runID, flow.ID, flow.SpaceID, status, triggerJSON, stepsJSON, errorText, startedAt, completedAt)
	_, _ = s.db.ExecContext(ctx, `
UPDATE flows
SET last_run = $2, run_count = run_count + 1, updated_at = $2
WHERE id = $1;
`, flow.ID, completedAt)
}

func (s *Service) runFlowHTTPRequest(ctx context.Context, step FlowStep, data map[string]any) error {
	method := strings.ToUpper(configString(step.Config, "method"))
	if method == "" {
		method = http.MethodPost
	}
	target := interpolate(configString(step.Config, "url"), data)
	if target == "" {
		return fmt.Errorf("url is required")
	}
	body := interpolate(configText(step.Config, "body"), data)
	req, err := http.NewRequestWithContext(ctx, method, target, strings.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if headers, ok := step.Config["headers"].(map[string]any); ok {
		for key, value := range headers {
			req.Header.Set(key, interpolate(fmt.Sprint(value), data))
		}
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("received %d from target", resp.StatusCode)
	}
	return nil
}

func validateWebhookInput(input CreateWebhookInput) error {
	return validateWebhookFields(input.Name, input.URL, input.Events)
}

func (s *Service) validateFlowInput(ctx context.Context, spaceSlug string, input CreateFlowInput) error {
	if strings.TrimSpace(input.Name) == "" {
		return fmt.Errorf("%w: flow name is required", ErrInvalid)
	}
	if input.TriggerType != "event" && input.TriggerType != "schedule" {
		return fmt.Errorf("%w: unsupported trigger type", ErrInvalid)
	}
	if len(input.Steps) == 0 {
		return fmt.Errorf("%w: at least one flow step is required", ErrInvalid)
	}
	if input.TriggerType == "event" && strings.TrimSpace(fmt.Sprint(input.TriggerConfig["event"])) == "" {
		return fmt.Errorf("%w: event trigger requires an event name", ErrInvalid)
	}
	if input.TriggerType == "event" && !IsSupportedEvent(fmt.Sprint(input.TriggerConfig["event"])) {
		return fmt.Errorf("%w: unsupported event trigger", ErrInvalid)
	}
	if input.TriggerType == "schedule" {
		if _, err := nextScheduledTime(time.Now().UTC(), input.TriggerConfig); err != nil {
			return err
		}
	}
	enabledActions, err := s.EnabledActionTypes(ctx, spaceSlug)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	enabledByKey := make(map[string]extensionspec.ActionType, len(enabledActions))
	for _, definition := range enabledActions {
		enabledByKey[strings.TrimSpace(strings.ToLower(definition.Key))] = definition
	}
	for _, step := range input.Steps {
		if err := validateFlowStep(step, enabledByKey); err != nil {
			return err
		}
	}
	return nil
}

func validateWebhookFields(name, target string, events []string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("%w: webhook name is required", ErrInvalid)
	}
	if parsed, err := url.ParseRequestURI(strings.TrimSpace(target)); err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf("%w: valid webhook url is required", ErrInvalid)
	}
	if len(events) == 0 {
		return fmt.Errorf("%w: at least one event is required", ErrInvalid)
	}
	for _, event := range events {
		if !IsSupportedEvent(event) {
			return fmt.Errorf("%w: unsupported event %s", ErrInvalid, event)
		}
	}
	return nil
}

func configText(config map[string]any, key string) string {
	value, _ := config[key].(string)
	return value
}

func configString(config map[string]any, key string) string {
	return strings.TrimSpace(configText(config, key))
}

func validateFlowStep(step FlowStep, enabledActions map[string]extensionspec.ActionType) error {
	switch step.Type {
	case "log":
		if configString(step.Config, "message") == "" {
			return fmt.Errorf("%w: log step requires message", ErrInvalid)
		}
	case "send_email":
		if configString(step.Config, "to") == "" {
			return fmt.Errorf("%w: send_email step requires recipient", ErrInvalid)
		}
		if configString(step.Config, "subject") == "" {
			return fmt.Errorf("%w: send_email step requires subject", ErrInvalid)
		}
		if configString(step.Config, "text") == "" &&
			configString(step.Config, "html") == "" {
			return fmt.Errorf("%w: send_email step requires text or html content", ErrInvalid)
		}
	case "http_request":
		if configString(step.Config, "url") == "" {
			return fmt.Errorf("%w: http_request step requires url", ErrInvalid)
		}
	default:
		if definition, ok := enabledActions[strings.TrimSpace(strings.ToLower(step.Type))]; ok {
			_, err := extensionspec.ValidateFields(step.Config, definition.ConfigFields, definition.Defaults)
			if err != nil {
				return fmt.Errorf("%w: %v", ErrInvalid, err)
			}
			return nil
		}
		return fmt.Errorf("%w: unsupported flow step", ErrInvalid)
	}
	return nil
}

func (s *Service) runExtensionFlowStep(ctx context.Context, spaceID, flowID string, definition extensionspec.ActionType, step FlowStep, data map[string]any) error {
	values, err := extensionspec.ValidateFields(step.Config, definition.ConfigFields, definition.Defaults)
	if err != nil {
		return err
	}
	// Handler defaults (method, headers, etc.) need not be editable setting fields.
	config := cloneMap(definition.Defaults)
	for key, value := range values {
		config[key] = value
	}
	switch definition.Handler {
	case "http_request":
		next := step
		next.Config = config
		return s.runFlowHTTPRequest(ctx, next, data)
	case "log":
		return s.LogAudit(ctx, spaceID, "", "flow.log", "flow", flowID, map[string]any{
			"message": interpolate(configText(config, "message"), data), "action": definition.Key,
		})
	default:
		return fmt.Errorf("unsupported extension action handler %s", definition.Handler)
	}
}

func cloneMap(input map[string]any) map[string]any {
	if len(input) == 0 {
		return map[string]any{}
	}
	out := make(map[string]any, len(input))
	for key, value := range input {
		out[key] = value
	}
	return out
}

func nextScheduledTime(now time.Time, trigger map[string]any, locations ...*time.Location) (time.Time, error) {
	expr := strings.TrimSpace(fmt.Sprint(trigger["cron"]))
	if expr == "" {
		return time.Time{}, fmt.Errorf("%w: schedule trigger requires cron", ErrInvalid)
	}
	parts := strings.Fields(expr)
	if len(parts) != 5 {
		return time.Time{}, fmt.Errorf("%w: cron must have 5 fields", ErrInvalid)
	}
	loc := time.UTC
	if len(locations) > 0 {
		loc = locations[0]
	}
	currentWallMinute := now.In(loc).Format("2006-01-02T15:04")
	for i := 1; i <= 366*1440; i++ {
		candidate := now.Add(time.Duration(i) * time.Minute).Truncate(time.Minute).In(loc)
		if candidate.Format("2006-01-02T15:04") == currentWallMinute {
			continue
		}
		if cronMatches(parts[0], candidate.Minute()) && cronMatches(parts[1], candidate.Hour()) && cronMatches(parts[2], candidate.Day()) && cronMatches(parts[3], int(candidate.Month())) && cronMatches(parts[4], int(candidate.Weekday())) {
			return candidate.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("%w: could not resolve next run time", ErrInvalid)
}

func cronMatches(field string, value int) bool {
	field = strings.TrimSpace(field)
	switch {
	case field == "*":
		return true
	case strings.HasPrefix(field, "*/"):
		step, err := strconv.Atoi(strings.TrimPrefix(field, "*/"))
		return err == nil && step > 0 && value%step == 0
	default:
		expected, err := strconv.Atoi(field)
		return err == nil && expected == value
	}
}

func matchesConditions(data map[string]any, conditions []Condition) bool {
	for _, condition := range conditions {
		actual := fmt.Sprint(resolveField(data, condition.Field))
		switch condition.Op {
		case "!=", "ne":
			if actual == condition.Value {
				return false
			}
		default:
			if actual != condition.Value {
				return false
			}
		}
	}
	return true
}

func resolveField(data map[string]any, path string) any {
	current := any(data)
	for _, segment := range strings.Split(strings.TrimSpace(path), ".") {
		obj, ok := current.(map[string]any)
		if !ok {
			return nil
		}
		current = obj[segment]
	}
	return current
}

func interpolate(template string, data map[string]any) string {
	result := template
	for key, value := range flattenMap("", data) {
		result = strings.ReplaceAll(result, "{{"+key+"}}", fmt.Sprint(value))
	}
	return result
}

func flattenMap(prefix string, data map[string]any) map[string]any {
	out := map[string]any{}
	for key, value := range data {
		name := key
		if prefix != "" {
			name = prefix + "." + key
		}
		if nested, ok := value.(map[string]any); ok {
			for nestedKey, nestedValue := range flattenMap(name, nested) {
				out[nestedKey] = nestedValue
			}
			continue
		}
		out[name] = value
	}
	return out
}

func scanWebhook(row interface{ Scan(dest ...any) error }) (Webhook, error) {
	var webhook Webhook
	var eventsJSON []byte
	var headersJSON []byte
	if err := row.Scan(&webhook.ID, &webhook.SpaceID, &webhook.Name, &webhook.URL, &eventsJSON, &webhook.Secret, &headersJSON, &webhook.Enabled, &webhook.RetryCount, &webhook.LastTriggered, &webhook.LastStatus, &webhook.CreatedAt, &webhook.UpdatedAt); err != nil {
		return Webhook{}, err
	}
	json.Unmarshal(eventsJSON, &webhook.Events)
	json.Unmarshal(headersJSON, &webhook.Headers)
	if webhook.Headers == nil {
		webhook.Headers = map[string]any{}
	}
	return webhook, nil
}

func scanFlow(row interface{ Scan(dest ...any) error }) (Flow, error) {
	var flow Flow
	var triggerJSON []byte
	var stepsJSON []byte
	if err := row.Scan(&flow.ID, &flow.SpaceID, &flow.Name, &flow.TriggerType, &triggerJSON, &stepsJSON, &flow.Enabled, &flow.LastRun, &flow.RunCount, &flow.NextRunAt, &flow.CreatedAt, &flow.UpdatedAt); err != nil {
		return Flow{}, err
	}
	json.Unmarshal(triggerJSON, &flow.TriggerConfig)
	json.Unmarshal(stepsJSON, &flow.Steps)
	if flow.TriggerConfig == nil {
		flow.TriggerConfig = map[string]any{}
	}
	return flow, nil
}

func scanFlowRun(row interface{ Scan(dest ...any) error }) (FlowRun, error) {
	var run FlowRun
	var triggerJSON []byte
	var stepsJSON []byte
	if err := row.Scan(&run.ID, &run.FlowID, &run.SpaceID, &run.Status, &triggerJSON, &stepsJSON, &run.Error, &run.StartedAt, &run.CompletedAt); err != nil {
		return FlowRun{}, err
	}
	json.Unmarshal(triggerJSON, &run.TriggerData)
	json.Unmarshal(stepsJSON, &run.StepsLog)
	return run, nil
}

func scanAuditLog(row interface{ Scan(dest ...any) error }) (AuditLog, error) {
	var log AuditLog
	var detailsJSON []byte
	if err := row.Scan(&log.ID, &log.SpaceID, &log.ActorID, &log.Action, &log.ResourceType, &log.ResourceID, &detailsJSON, &log.CreatedAt); err != nil {
		return AuditLog{}, err
	}
	json.Unmarshal(detailsJSON, &log.Details)
	if log.Details == nil {
		log.Details = map[string]any{}
	}
	return log, nil
}

func (s *Service) lookupSpaceID(ctx context.Context, slug string) (string, error) {
	var spaceID string
	if err := s.db.QueryRowContext(ctx, `SELECT id FROM spaces WHERE slug = $1;`, slug).Scan(&spaceID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("lookup automation space: %w", err)
	}
	return spaceID, nil
}

func (s *Service) getWebhook(ctx context.Context, spaceID, webhookID string) (Webhook, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT id, space_id, name, url, events, secret, headers, enabled, retry_count, last_triggered, last_status, created_at, updated_at
FROM webhooks
WHERE id = $1 AND space_id = $2;
`, webhookID, spaceID)
	webhook, err := scanWebhook(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Webhook{}, ErrNotFound
		}
		return Webhook{}, err
	}
	return webhook, nil
}

func contains(values []string, needle string) bool {
	for _, value := range values {
		if strings.TrimSpace(value) == needle {
			return true
		}
	}
	return false
}

func randomID(prefix string) (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate %s id: %w", prefix, err)
	}
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(buf)), nil
}

func truncate(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max]
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
