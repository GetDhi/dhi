package content

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type ContributionDecision struct {
	ID           string    `json:"id"`
	EntryID      string    `json:"entry_id"`
	SpaceID      string    `json:"space_id"`
	CollectionID string    `json:"collection_id"`
	ActorUserID  string    `json:"actor_user_id"`
	ActorName    string    `json:"actor_name,omitempty"`
	FromStatus   string    `json:"from_status,omitempty"`
	ToStatus     string    `json:"to_status"`
	Merge        *ContributionMergeSummary `json:"merge,omitempty"`
	Note         string    `json:"note,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

func normalizeContributionDecisionNote(note string) (string, error) {
	trimmed := strings.TrimSpace(note)
	if len(trimmed) > 2000 {
		return "", fmt.Errorf("%w: contribution note must be 2000 characters or fewer", ErrInvalid)
	}
	return trimmed, nil
}

func insertContributionDecisionTx(ctx context.Context, tx *sql.Tx, decision ContributionDecision) error {
	var err error
	if strings.TrimSpace(decision.ID) == "" {
		decision.ID, err = randomID("cdec")
		if err != nil {
			return fmt.Errorf("generate contribution decision id: %w", err)
		}
	}
	_, err = tx.ExecContext(ctx, `
INSERT INTO entry_contribution_decisions (
  id,
  entry_id,
  space_id,
  collection_id,
  actor_user_id,
  from_status,
  to_status,
  merge_json,
  note,
  created_at
)
VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7, $8, NULLIF($9, ''), $10);
`, decision.ID, decision.EntryID, decision.SpaceID, decision.CollectionID, decision.ActorUserID, decision.FromStatus, decision.ToStatus, marshalNullableJSON(decision.Merge), decision.Note, decision.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert contribution decision: %w", err)
	}
	return nil
}

func (s *Service) listContributionDecisions(ctx context.Context, entryID string, limit int) ([]ContributionDecision, error) {
	decisionMap, err := s.listContributionDecisionsMap(ctx, []string{entryID}, limit)
	if err != nil {
		return nil, err
	}
	if decisions, ok := decisionMap[entryID]; ok {
		return decisions, nil
	}
	return []ContributionDecision{}, nil
}

func (s *Service) listContributionDecisionsMap(ctx context.Context, entryIDs []string, perEntryLimit int) (map[string][]ContributionDecision, error) {
	if len(entryIDs) == 0 {
		return map[string][]ContributionDecision{}, nil
	}
	if perEntryLimit <= 0 {
		perEntryLimit = 10
	}

	args := make([]any, 0, len(entryIDs))
	placeholders := make([]string, 0, len(entryIDs))
	for i, id := range entryIDs {
		args = append(args, id)
		placeholders = append(placeholders, fmt.Sprintf("$%d", i+1))
	}

	rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`
SELECT d.id,
       d.entry_id,
       d.space_id,
       d.collection_id,
       d.actor_user_id,
       COALESCE(u.name, ''),
       COALESCE(d.from_status, ''),
       d.to_status,
       d.merge_json,
       COALESCE(d.note, ''),
       d.created_at
FROM entry_contribution_decisions d
LEFT JOIN users u ON u.id = d.actor_user_id
WHERE d.entry_id IN (%s)
ORDER BY d.created_at DESC;
`, strings.Join(placeholders, ", ")), args...)
	if err != nil {
		return nil, fmt.Errorf("list contribution decisions: %w", err)
	}
	defer rows.Close()

	out := make(map[string][]ContributionDecision, len(entryIDs))
	for rows.Next() {
		var item ContributionDecision
		if err := rows.Scan(
			&item.ID,
			&item.EntryID,
			&item.SpaceID,
			&item.CollectionID,
			&item.ActorUserID,
			&item.ActorName,
			&item.FromStatus,
			&item.ToStatus,
			&sqlJSON{dest: &item.Merge},
			&item.Note,
			&item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan contribution decision: %w", err)
		}
		if len(out[item.EntryID]) >= perEntryLimit {
			continue
		}
		out[item.EntryID] = append(out[item.EntryID], item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate contribution decisions: %w", err)
	}

	return out, nil
}
