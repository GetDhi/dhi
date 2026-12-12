package communications

import (
	"context"
	"fmt"
	"strings"
)

type ModerationCounts struct {
	All      int `json:"all"`
	Pending  int `json:"pending"`
	Approved int `json:"approved"`
	Rejected int `json:"rejected"`
}
type ModerationPage struct {
	Comments []ModerationComment `json:"comments"`
	Total    int                 `json:"total"`
	Page     int                 `json:"page"`
	Limit    int                 `json:"limit"`
	Counts   ModerationCounts    `json:"counts"`
}

func (s *Service) ListCommentsForModeration(ctx context.Context, spaceSlug, status, search string, page, limit int) (ModerationPage, error) {
	result := ModerationPage{Comments: []ModerationComment{}}
	status = strings.TrimSpace(strings.ToLower(status))
	if status != "" && status != "all" && status != "pending" && status != "approved" && status != "rejected" {
		return result, fmt.Errorf("%w: invalid comment status", ErrInvalid)
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if page < 1 {
		page = 1
	}
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return result, err
	}
	from := `
FROM comments c
JOIN entries e ON e.id = c.entry_id
JOIN collections col ON col.id = e.collection_id`
	where := ` WHERE c.space_id = $1`
	args := []any{spaceID}
	if search = strings.TrimSpace(strings.ToLower(search)); search != "" {
		where += ` AND (
LOWER(c.author_name) LIKE $2 OR LOWER(c.author_email) LIKE $2 OR
LOWER(c.body) LIKE $2 OR LOWER(COALESCE(e.slug, '')) LIKE $2 OR
LOWER(col.label) LIKE $2 OR LOWER(col.name) LIKE $2 OR
LOWER(COALESCE(e.data->>'title', '')) LIKE $2)`
		args = append(args, "%"+search+"%")
	}
	err = s.db.QueryRowContext(ctx, `SELECT COUNT(*),
COUNT(*) FILTER (WHERE c.status = 'pending'),
COUNT(*) FILTER (WHERE c.status = 'approved'),
COUNT(*) FILTER (WHERE c.status = 'rejected')`+from+where, args...).Scan(&result.Counts.All, &result.Counts.Pending, &result.Counts.Approved, &result.Counts.Rejected)
	if err != nil {
		return result, fmt.Errorf("count moderation comments: %w", err)
	}
	result.Total = result.Counts.All
	switch status {
	case "pending":
		result.Total = result.Counts.Pending
	case "approved":
		result.Total = result.Counts.Approved
	case "rejected":
		result.Total = result.Counts.Rejected
	}
	lastPage := max(1, (result.Total+limit-1)/limit)
	page = min(page, lastPage)
	result.Page = page
	result.Limit = limit
	if status != "" && status != "all" {
		args = append(args, status)
		where += fmt.Sprintf(" AND c.status = $%d", len(args))
	}
	// Pagination counts individual matching comments. Parent context is returned even
	// when the parent is on another page or excluded by the search/status filter.
	query := `SELECT c.id, c.space_id, c.entry_id, COALESCE(c.parent_id, ''),
c.author_name, c.author_email, c.body, c.status, c.approved_at, c.created_at, c.updated_at,
col.name, col.label, COALESCE(e.slug, ''), e.data,
COALESCE(parent.author_name, ''), COALESCE(parent.body, '')` + from + `
LEFT JOIN comments parent ON parent.id = c.parent_id
 AND parent.space_id = c.space_id AND parent.entry_id = c.entry_id` + where
	args = append(args, limit, (page-1)*limit)
	query += fmt.Sprintf(" ORDER BY c.created_at DESC,c.id DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args))
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return result, fmt.Errorf("list moderation comments: %w", err)
	}
	defer rows.Close()
	comments := []ModerationComment{}
	for rows.Next() {
		var comment ModerationComment
		var parentID string
		var entryDataJSON []byte
		if err := rows.Scan(
			&comment.ID,
			&comment.SpaceID,
			&comment.EntryID,
			&parentID,
			&comment.AuthorName,
			&comment.AuthorEmail,
			&comment.Body,
			&comment.Status,
			&comment.ApprovedAt,
			&comment.CreatedAt,
			&comment.UpdatedAt,
			&comment.Collection,
			&comment.CollectionLabel,
			&comment.EntrySlug,
			&entryDataJSON,
			&comment.ParentAuthorName,
			&comment.ParentBody,
		); err != nil {
			return result, fmt.Errorf("scan moderation comment: %w", err)
		}
		comment.ParentID = parentID
		comment.EntryTitle = extractEntryTitle(comment.EntrySlug, entryDataJSON)
		comments = append(comments, comment)
	}
	if err := rows.Err(); err != nil {
		return result, fmt.Errorf("iterate moderation comments: %w", err)
	}
	result.Comments = nestModerationComments(comments)
	return result, nil
}

// All IDs must belong to this space. A missing or foreign ID rolls back the batch.
func (s *Service) BulkModerateComments(ctx context.Context, spaceSlug string, ids []string, status string) ([]Comment, error) {
	status = strings.TrimSpace(strings.ToLower(status))
	if status != "approved" && status != "rejected" {
		return nil, fmt.Errorf("%w: moderation status must be approved or rejected", ErrInvalid)
	}
	if len(ids) == 0 || len(ids) > 100 {
		return nil, fmt.Errorf("%w: select between 1 and 100 comments", ErrInvalid)
	}
	unique := make([]string, 0, len(ids))
	seen := map[string]bool{}
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			return nil, fmt.Errorf("%w: empty comment ID", ErrInvalid)
		}
		if !seen[id] {
			unique = append(unique, id)
			seen[id] = true
		}
	}
	spaceID, err := s.lookupSpaceID(ctx, spaceSlug)
	if err != nil {
		return nil, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `UPDATE comments
SET status = $3,
    approved_at = CASE WHEN $3 = 'approved' THEN NOW() ELSE NULL END,
    updated_at = NOW()
WHERE space_id = $1 AND id = ANY($2)
RETURNING id, space_id, entry_id, COALESCE(parent_id, ''), COALESCE(author_user_id, ''),
          author_name, author_email, body, status, approved_at, created_at, updated_at`, spaceID, unique, status)
	if err != nil {
		return nil, err
	}
	updated := []Comment{}
	for rows.Next() {
		comment, scanErr := scanComment(rows)
		if scanErr != nil {
			rows.Close()
			return nil, scanErr
		}
		updated = append(updated, comment)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	if len(updated) != len(unique) {
		return nil, fmt.Errorf("%w: one or more comments are unavailable", ErrInvalid)
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return updated, nil
}
