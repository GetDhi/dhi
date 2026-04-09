package content

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"dhi/internal/schema"
)

type reviewApprovalSummary struct {
	Count               int
	CurrentUserApproved bool
}

type ReviewApproval struct {
	UserID     string    `json:"user_id"`
	Email      string    `json:"email"`
	Name       string    `json:"name"`
	Role       string    `json:"role"`
	IsCurrent  bool      `json:"is_current"`
	ApprovedAt time.Time `json:"approved_at"`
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

func (s *Service) listReviewApprovalsMap(ctx context.Context, currentUserID string, entryIDs []string) (map[string][]ReviewApproval, error) {
	if len(entryIDs) == 0 {
		return map[string][]ReviewApproval{}, nil
	}

	args := make([]any, 0, len(entryIDs))
	placeholders := make([]string, 0, len(entryIDs))
	for i, id := range entryIDs {
		args = append(args, id)
		placeholders = append(placeholders, fmt.Sprintf("$%d", i+1))
	}

	rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`
SELECT a.entry_id,
       a.user_id,
       COALESCE(u.email, ''),
       COALESCE(u.name, ''),
       COALESCE(sm.role, ''),
       a.approved_at
FROM entry_review_approvals a
LEFT JOIN users u ON u.id = a.user_id
LEFT JOIN space_members sm ON sm.space_id = a.space_id AND sm.user_id = a.user_id
WHERE a.entry_id IN (%s)
ORDER BY a.approved_at ASC, u.name ASC;
`, strings.Join(placeholders, ", ")), args...)
	if err != nil {
		return nil, fmt.Errorf("list review approvals: %w", err)
	}
	defer rows.Close()

	approvalsByEntryID := make(map[string][]ReviewApproval, len(entryIDs))
	for rows.Next() {
		var (
			entryID  string
			approval ReviewApproval
		)
		if err := rows.Scan(
			&entryID,
			&approval.UserID,
			&approval.Email,
			&approval.Name,
			&approval.Role,
			&approval.ApprovedAt,
		); err != nil {
			return nil, fmt.Errorf("scan review approval: %w", err)
		}
		approval.IsCurrent = approval.UserID == strings.TrimSpace(currentUserID)
		approvalsByEntryID[entryID] = append(approvalsByEntryID[entryID], approval)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate review approvals: %w", err)
	}
	return approvalsByEntryID, nil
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

func latestReviewApprovalTx(ctx context.Context, tx *sql.Tx, entryID string) (string, *time.Time, error) {
	var (
		userID     string
		approvedAt time.Time
	)
	if err := tx.QueryRowContext(ctx, `
SELECT user_id, approved_at
FROM entry_review_approvals
WHERE entry_id = $1
ORDER BY approved_at DESC
LIMIT 1;
`, entryID).Scan(&userID, &approvedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil, nil
		}
		return "", nil, fmt.Errorf("load latest review approval: %w", err)
	}
	return userID, &approvedAt, nil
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
