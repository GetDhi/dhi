package content

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type ReviewDecision struct {
	ID           string    `json:"id"`
	EntryID      string    `json:"entry_id"`
	SpaceID      string    `json:"space_id"`
	CollectionID string    `json:"collection_id"`
	ActorUserID  string    `json:"actor_user_id"`
	ActorName    string    `json:"actor_name,omitempty"`
	FromStatus   string    `json:"from_status,omitempty"`
	ToStatus     string    `json:"to_status"`
	Note         string    `json:"note,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

func normalizeReviewDecisionNote(note string) (string, error) {
	trimmed := strings.TrimSpace(note)
	if len(trimmed) > 2000 {
		return "", fmt.Errorf("%w: review note must be 2000 characters or fewer", ErrInvalid)
	}
	return trimmed, nil
}

func insertReviewDecisionTx(ctx context.Context, tx *sql.Tx, decision ReviewDecision) error {
	var err error
	if strings.TrimSpace(decision.ID) == "" {
		decision.ID, err = randomID("rdec")
		if err != nil {
			return fmt.Errorf("generate review decision id: %w", err)
		}
	}
	_, err = tx.ExecContext(ctx, `
INSERT INTO entry_review_decisions (
  id,
  entry_id,
  space_id,
  collection_id,
  actor_user_id,
  from_status,
  to_status,
  note,
  created_at
)
VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7, NULLIF($8, ''), $9);
`, decision.ID, decision.EntryID, decision.SpaceID, decision.CollectionID, decision.ActorUserID, decision.FromStatus, decision.ToStatus, decision.Note, decision.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert review decision: %w", err)
	}
	return nil
}

func (s *Service) listReviewDecisions(ctx context.Context, entryID string, limit int) ([]ReviewDecision, error) {
	if strings.TrimSpace(entryID) == "" {
		return []ReviewDecision{}, nil
	}
	if limit <= 0 {
		limit = 20
	}

	rows, err := s.db.QueryContext(ctx, `
SELECT d.id,
       d.entry_id,
       d.space_id,
       d.collection_id,
       d.actor_user_id,
       COALESCE(u.name, ''),
       COALESCE(d.from_status, ''),
       d.to_status,
       COALESCE(d.note, ''),
       d.created_at
FROM entry_review_decisions d
LEFT JOIN users u ON u.id = d.actor_user_id
WHERE d.entry_id = $1
ORDER BY d.created_at DESC
LIMIT $2;
`, entryID, limit)
	if err != nil {
		return nil, fmt.Errorf("list review decisions: %w", err)
	}
	defer rows.Close()

	out := make([]ReviewDecision, 0, limit)
	for rows.Next() {
		var item ReviewDecision
		if err := rows.Scan(
			&item.ID,
			&item.EntryID,
			&item.SpaceID,
			&item.CollectionID,
			&item.ActorUserID,
			&item.ActorName,
			&item.FromStatus,
			&item.ToStatus,
			&item.Note,
			&item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan review decision: %w", err)
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate review decisions: %w", err)
	}
	return out, nil
}
