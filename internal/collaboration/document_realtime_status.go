package collaboration

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
)

type DocumentRealtimeCheckpointState struct {
	SessionKey     string    `json:"session_key"`
	CollectionName string    `json:"collection_name"`
	EntryID        string    `json:"entry_id"`
	FieldName      string    `json:"field_name"`
	Locale         string    `json:"locale,omitempty"`
	LastSeq        int64     `json:"last_seq"`
	UpdatedBy      string    `json:"updated_by,omitempty"`
	UpdatedByName  string    `json:"updated_by_name,omitempty"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type DocumentRealtimeSessionHealth struct {
	SessionKey          string     `json:"session_key"`
	CollectionName      string     `json:"collection_name,omitempty"`
	EntryID             string     `json:"entry_id,omitempty"`
	FieldName           string     `json:"field_name,omitempty"`
	Locale              string     `json:"locale,omitempty"`
	Shared              bool       `json:"shared"`
	ParticipantCount    int        `json:"participant_count"`
	LastSeen            time.Time  `json:"last_seen"`
	CheckpointLastSeq   int64      `json:"checkpoint_last_seq,omitempty"`
	CheckpointUpdatedAt *time.Time `json:"checkpoint_updated_at,omitempty"`
	HealthStatus        string     `json:"health_status"`
	HealthMessage       string     `json:"health_message,omitempty"`
}

type DocumentRealtimeSummary struct {
	ActiveCount   int                             `json:"active_count"`
	HealthyCount  int                             `json:"healthy_count"`
	PendingCount  int                             `json:"pending_count"`
	StaleCount    int                             `json:"stale_count"`
	DegradedCount int                             `json:"degraded_count"`
	Sessions      []DocumentRealtimeSessionHealth `json:"sessions"`
}

func (s *Service) ListDocumentRealtimeCheckpointStates(ctx context.Context, spaceID string, allowedCollections []string, entryIDs []string) ([]DocumentRealtimeCheckpointState, error) {
	args := []any{spaceID}
	query := strings.Builder{}
	query.WriteString(`
SELECT session_key,
       collection_name,
       entry_id,
       field_name,
       locale,
       last_seq,
       COALESCE(updated_by, ''),
       updated_by_name,
       updated_at
FROM document_collab_checkpoints
WHERE space_id = $1`)
	appendStringInClause(&query, "collection_name", allowedCollections, &args)
	appendStringInClause(&query, "entry_id", entryIDs, &args)
	query.WriteString(`
ORDER BY updated_at DESC;
`)

	rows, err := s.db.QueryContext(ctx, query.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("list document collaboration checkpoints: %w", err)
	}
	defer rows.Close()

	items := make([]DocumentRealtimeCheckpointState, 0)
	for rows.Next() {
		var item DocumentRealtimeCheckpointState
		if err := rows.Scan(
			&item.SessionKey,
			&item.CollectionName,
			&item.EntryID,
			&item.FieldName,
			&item.Locale,
			&item.LastSeq,
			&item.UpdatedBy,
			&item.UpdatedByName,
			&item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan document collaboration checkpoint state: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate document collaboration checkpoints: %w", err)
	}
	return items, nil
}

func appendStringInClause(query *strings.Builder, column string, values []string, args *[]any) {
	normalized := make([]string, 0, len(values))
	seen := map[string]struct{}{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		normalized = append(normalized, value)
	}
	if len(normalized) == 0 {
		return
	}
	query.WriteString("\n  AND ")
	query.WriteString(column)
	query.WriteString(" IN (")
	for index, value := range normalized {
		if index > 0 {
			query.WriteString(", ")
		}
		*args = append(*args, value)
		query.WriteString(fmt.Sprintf("$%d", len(*args)))
	}
	query.WriteString(")")
}

func DocumentRealtimeHealth(active bool, checkpoint *DocumentRealtimeCheckpointState, now time.Time) (string, string) {
	now = now.UTC()
	if checkpoint == nil {
		if active {
			return "pending", "Active collaborators have not written the first realtime checkpoint yet."
		}
		return "idle", "No live realtime checkpoint has been stored for this field yet."
	}
	age := now.Sub(checkpoint.UpdatedAt)
	if age < 0 {
		age = 0
	}
	if !active {
		return "idle", fmt.Sprintf("Latest realtime checkpoint saved %s.", formatRealtimeAge(age))
	}
	switch {
	case age <= 2*time.Minute:
		return "healthy", fmt.Sprintf("Realtime checkpoint refreshed %s.", formatRealtimeAge(age))
	case age <= 10*time.Minute:
		return "stale", fmt.Sprintf("Checkpoint last refreshed %s while collaborators are still active.", formatRealtimeAge(age))
	default:
		return "degraded", fmt.Sprintf("Checkpoint is %s old while the session is still active. Fallback recovery may be safer until sync stabilizes.", formatRealtimeAge(age))
	}
}

func SummarizeDocumentRealtimeSessions(sessions []DocumentSession, checkpoints []DocumentRealtimeCheckpointState, now time.Time) DocumentRealtimeSummary {
	checkpointsByKey := make(map[string]DocumentRealtimeCheckpointState, len(checkpoints))
	for _, checkpoint := range checkpoints {
		checkpointsByKey[checkpoint.SessionKey] = checkpoint
	}

	summary := DocumentRealtimeSummary{
		ActiveCount: len(sessions),
		Sessions:    make([]DocumentRealtimeSessionHealth, 0, len(sessions)),
	}
	for _, session := range sessions {
		checkpoint, hasCheckpoint := checkpointsByKey[session.Key]
		var checkpointRef *DocumentRealtimeCheckpointState
		if hasCheckpoint {
			checkpointRef = &checkpoint
		}
		status, message := DocumentRealtimeHealth(true, checkpointRef, now)
		item := DocumentRealtimeSessionHealth{
			SessionKey:       session.Key,
			CollectionName:   session.Collection,
			EntryID:          session.EntryID,
			FieldName:        session.FieldName,
			Locale:           session.Locale,
			Shared:           session.Shared,
			ParticipantCount: session.ParticipantCount,
			LastSeen:         session.LastSeen,
			HealthStatus:     status,
			HealthMessage:    message,
		}
		if hasCheckpoint {
			item.CheckpointLastSeq = checkpoint.LastSeq
			item.CheckpointUpdatedAt = &checkpoint.UpdatedAt
		}
		switch status {
		case "healthy":
			summary.HealthyCount++
		case "pending":
			summary.PendingCount++
		case "stale":
			summary.StaleCount++
		case "degraded":
			summary.DegradedCount++
		}
		summary.Sessions = append(summary.Sessions, item)
	}
	sort.Slice(summary.Sessions, func(left, right int) bool {
		return summary.Sessions[left].LastSeen.After(summary.Sessions[right].LastSeen)
	})
	return summary
}

func formatRealtimeAge(age time.Duration) string {
	switch {
	case age < 30*time.Second:
		return "just now"
	case age < 90*time.Second:
		return "about a minute ago"
	case age < time.Hour:
		return fmt.Sprintf("%d minutes ago", int(age.Round(time.Minute)/time.Minute))
	case age < 2*time.Hour:
		return "about an hour ago"
	case age < 24*time.Hour:
		return fmt.Sprintf("%d hours ago", int(age.Round(time.Hour)/time.Hour))
	default:
		days := int(age.Hours() / 24)
		if days <= 1 {
			return "about a day ago"
		}
		return fmt.Sprintf("%d days ago", days)
	}
}
