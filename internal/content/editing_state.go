package content

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type EntryEditingState struct {
	EntryID        string     `json:"entry_id"`
	Active         bool       `json:"active"`
	CurrentUser    bool       `json:"current_user"`
	BlockedByOther bool       `json:"blocked_by_other"`
	UserID         string     `json:"user_id,omitempty"`
	UserName       string     `json:"user_name,omitempty"`
	UserEmail      string     `json:"user_email,omitempty"`
	AcquiredAt     *time.Time `json:"acquired_at,omitempty"`
	RenewedAt      *time.Time `json:"renewed_at,omitempty"`
	ExpiresAt      *time.Time `json:"expires_at,omitempty"`
}

type entryLeaseSummary struct {
	EntryID    string
	UserID     string
	UserName   string
	UserEmail  string
	AcquiredAt time.Time
	RenewedAt  time.Time
	ExpiresAt  time.Time
}

func buildEntryEditingState(currentUserID string, lease entryLeaseSummary) *EntryEditingState {
	isCurrentUser := strings.TrimSpace(currentUserID) != "" && lease.UserID == currentUserID
	acquiredAt := lease.AcquiredAt
	renewedAt := lease.RenewedAt
	expiresAt := lease.ExpiresAt
	return &EntryEditingState{
		EntryID:        lease.EntryID,
		Active:         true,
		CurrentUser:    isCurrentUser,
		BlockedByOther: !isCurrentUser,
		UserID:         lease.UserID,
		UserName:       lease.UserName,
		UserEmail:      lease.UserEmail,
		AcquiredAt:     &acquiredAt,
		RenewedAt:      &renewedAt,
		ExpiresAt:      &expiresAt,
	}
}

func (s *Service) attachEditingStates(ctx context.Context, currentUserID string, entries []Entry) error {
	if len(entries) == 0 {
		return nil
	}

	ids := make([]string, 0, len(entries))
	for i := range entries {
		entries[i].EditingState = nil
		if strings.TrimSpace(entries[i].ID) != "" {
			ids = append(ids, entries[i].ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}

	args := make([]any, 0, len(ids))
	placeholders := make([]string, 0, len(ids))
	for i, id := range ids {
		args = append(args, id)
		placeholders = append(placeholders, fmt.Sprintf("$%d", i+1))
	}

	rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`
SELECT el.entry_id, el.user_id, COALESCE(u.name, ''), COALESCE(u.email, ''), el.acquired_at, el.renewed_at, el.expires_at
FROM entry_leases el
LEFT JOIN users u ON u.id = el.user_id
WHERE el.entry_id IN (%s) AND el.expires_at > NOW();
`, strings.Join(placeholders, ", ")), args...)
	if err != nil {
		return fmt.Errorf("list entry editing states: %w", err)
	}
	defer rows.Close()

	stateByEntryID := make(map[string]*EntryEditingState, len(ids))
	for rows.Next() {
		var lease entryLeaseSummary
		if err := rows.Scan(
			&lease.EntryID,
			&lease.UserID,
			&lease.UserName,
			&lease.UserEmail,
			&lease.AcquiredAt,
			&lease.RenewedAt,
			&lease.ExpiresAt,
		); err != nil {
			return fmt.Errorf("scan entry editing state: %w", err)
		}
		stateByEntryID[lease.EntryID] = buildEntryEditingState(currentUserID, lease)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate entry editing states: %w", err)
	}

	for i := range entries {
		if state, ok := stateByEntryID[entries[i].ID]; ok {
			entries[i].EditingState = state
		}
	}
	return nil
}
