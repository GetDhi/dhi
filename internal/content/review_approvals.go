package content

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"dhi/internal/schema"
)

type reviewApprovalSummary struct {
	Count               int
	CurrentUserApproved bool
}

func requiredApprovals(collection schema.Collection) int {
	if collection.Settings.Editor.RequiredApprovals > 1 {
		return collection.Settings.Editor.RequiredApprovals
	}
	return 1
}

func (s *Service) reviewApprovalSummaries(ctx context.Context, currentUserID string, entryIDs []string) (map[string]reviewApprovalSummary, error) {
	if len(entryIDs) == 0 {
		return map[string]reviewApprovalSummary{}, nil
	}

	args := make([]any, 0, len(entryIDs)+1)
	placeholders := make([]string, 0, len(entryIDs))
	args = append(args, strings.TrimSpace(currentUserID))
	for i, id := range entryIDs {
		args = append(args, id)
		placeholders = append(placeholders, fmt.Sprintf("$%d", i+2))
	}

	rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`
SELECT entry_id,
       COUNT(*) AS approval_count,
       MAX(CASE WHEN user_id = $1 THEN 1 ELSE 0 END) AS current_user_approved
FROM entry_review_approvals
WHERE entry_id IN (%s)
GROUP BY entry_id;
`, strings.Join(placeholders, ", ")), args...)
	if err != nil {
		return nil, fmt.Errorf("list review approval summaries: %w", err)
	}
	defer rows.Close()

	out := map[string]reviewApprovalSummary{}
	for rows.Next() {
		var (
			entryID              string
			approvalCount        int
			currentUserApprovedI int
		)
		if err := rows.Scan(&entryID, &approvalCount, &currentUserApprovedI); err != nil {
			return nil, fmt.Errorf("scan review approval summary: %w", err)
		}
		out[entryID] = reviewApprovalSummary{
			Count:               approvalCount,
			CurrentUserApproved: currentUserApprovedI > 0,
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate review approval summaries: %w", err)
	}
	return out, nil
}

func clearReviewApprovalsTx(ctx context.Context, tx *sql.Tx, entryID string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM entry_review_approvals WHERE entry_id = $1;`, entryID); err != nil {
		return fmt.Errorf("clear review approvals: %w", err)
	}
	return nil
}

func pruneReviewApprovalsTx(ctx context.Context, tx *sql.Tx, entryID string, allowedUserIDs []string) (int, error) {
	if len(allowedUserIDs) == 0 {
		if err := clearReviewApprovalsTx(ctx, tx, entryID); err != nil {
			return 0, err
		}
		return 0, nil
	}

	args := make([]any, 0, len(allowedUserIDs)+1)
	args = append(args, entryID)
	placeholders := make([]string, 0, len(allowedUserIDs))
	for i, userID := range allowedUserIDs {
		args = append(args, userID)
		placeholders = append(placeholders, fmt.Sprintf("$%d", i+2))
	}

	if _, err := tx.ExecContext(ctx, fmt.Sprintf(`
DELETE FROM entry_review_approvals
WHERE entry_id = $1 AND user_id NOT IN (%s);
`, strings.Join(placeholders, ", ")), args...); err != nil {
		return 0, fmt.Errorf("prune review approvals: %w", err)
	}

	var count int
	if err := tx.QueryRowContext(ctx, `
SELECT COUNT(*)
FROM entry_review_approvals
WHERE entry_id = $1;
`, entryID).Scan(&count); err != nil {
		return 0, fmt.Errorf("count review approvals: %w", err)
	}
	return count, nil
}

func recordReviewApprovalTx(ctx context.Context, tx *sql.Tx, entry Entry, userID string, approvedAt time.Time) (int, bool, error) {
	if _, err := tx.ExecContext(ctx, `
INSERT INTO entry_review_approvals (entry_id, space_id, collection_id, user_id, approved_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (entry_id, user_id) DO UPDATE SET
  approved_at = EXCLUDED.approved_at;
`, entry.ID, entry.SpaceID, entry.CollectionID, userID, approvedAt); err != nil {
		return 0, false, fmt.Errorf("record review approval: %w", err)
	}

	var count int
	if err := tx.QueryRowContext(ctx, `
SELECT COUNT(*)
FROM entry_review_approvals
WHERE entry_id = $1;
`, entry.ID).Scan(&count); err != nil {
		return 0, false, fmt.Errorf("count review approvals: %w", err)
	}
	return count, true, nil
}
