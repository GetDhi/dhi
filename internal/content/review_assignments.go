package content

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"dhi/internal/permissions"
	"dhi/internal/schema"
)

type ReviewParticipant struct {
	UserID     string `json:"user_id"`
	Email      string `json:"email"`
	Name       string `json:"name"`
	Role       string `json:"role"`
	CanReview  bool   `json:"can_review"`
	CanApprove bool   `json:"can_approve"`
	IsCurrent  bool   `json:"is_current"`
}

type ReviewAssignee struct {
	UserID         string    `json:"user_id"`
	Email          string    `json:"email"`
	Name           string    `json:"name"`
	Role           string    `json:"role"`
	CanReview      bool      `json:"can_review"`
	CanApprove     bool      `json:"can_approve"`
	IsCurrent      bool      `json:"is_current"`
	AssignedAt     time.Time `json:"assigned_at"`
	AssignedBy     string    `json:"assigned_by,omitempty"`
	AssignedByName string    `json:"assigned_by_name,omitempty"`
}

type UpdateEntryReviewAssigneesInput struct {
	UserIDs []string `json:"user_ids"`
}

func normalizeReviewAssigneeIDs(ids []string) []string {
	seen := make(map[string]struct{}, len(ids))
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

func reviewAssignmentPolicy(collection schema.Collection) string {
	policy := strings.TrimSpace(strings.ToLower(collection.Settings.Editor.ReviewAssignmentPolicy))
	switch policy {
	case "required":
		return "required"
	default:
		return "optional"
	}
}

func reviewAssigneeUserIDs(assignees []ReviewAssignee) []string {
	ids := make([]string, 0, len(assignees))
	for _, assignee := range assignees {
		if userID := strings.TrimSpace(assignee.UserID); userID != "" {
			ids = append(ids, userID)
		}
	}
	return normalizeReviewAssigneeIDs(ids)
}

func approvalCapableReviewAssigneeCount(assignees []ReviewAssignee) int {
	count := 0
	for _, assignee := range assignees {
		if assignee.CanApprove {
			count++
		}
	}
	return count
}

func shouldDowngradeApprovedReviewState(status string, approvalCount, requiredApprovals int) bool {
	if requiredApprovals <= 0 {
		requiredApprovals = 1
	}
	return strings.TrimSpace(strings.ToLower(status)) == "approved" && approvalCount < requiredApprovals
}

func (s *Service) reviewParticipantsForCollection(ctx context.Context, cc CollectionContext, currentUserID string) ([]ReviewParticipant, error) {
	if s.permissions == nil {
		return []ReviewParticipant{}, nil
	}

	members, err := s.permissions.ListMembers(ctx, cc.Space.ID, currentUserID)
	if err != nil {
		return nil, err
	}

	roleCache := make(map[string]permissions.RoleDefinition)
	participants := make([]ReviewParticipant, 0, len(members))
	for _, member := range members {
		roleDef, ok := roleCache[member.Role]
		if !ok {
			roleDef, err = s.permissions.ResolveRoleDefinition(ctx, cc.Space.ID, member.Role)
			if err != nil {
				continue
			}
			roleCache[member.Role] = roleDef
		}
		if !s.collectionActionAllowed(roleDef, cc.Collection.Name, "read") {
			continue
		}
		if !roleDef.Capabilities.ReviewEntries && !roleDef.Capabilities.ApproveEntries {
			continue
		}
		participants = append(participants, ReviewParticipant{
			UserID:     member.UserID,
			Email:      member.Email,
			Name:       member.Name,
			Role:       member.Role,
			CanReview:  roleDef.Capabilities.ReviewEntries,
			CanApprove: roleDef.Capabilities.ApproveEntries,
			IsCurrent:  member.IsCurrent,
		})
	}
	slices.SortFunc(participants, func(a, b ReviewParticipant) int {
		if a.IsCurrent != b.IsCurrent {
			if a.IsCurrent {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return participants, nil
}

func (s *Service) ListReviewParticipants(ctx context.Context, userID, spaceSlug, collectionName, role string) ([]ReviewParticipant, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return nil, err
	}
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	if !s.collectionActionAllowed(roleDef, cc.Collection.Name, "read") {
		return nil, ErrForbidden
	}
	if !roleDef.Capabilities.ReviewEntries && !roleDef.Capabilities.ApproveEntries {
		return nil, ErrForbidden
	}
	return s.reviewParticipantsForCollection(ctx, cc, userID)
}

func (s *Service) listReviewAssigneesMap(ctx context.Context, cc CollectionContext, currentUserID string, entryIDs []string) (map[string][]ReviewAssignee, error) {
	if len(entryIDs) == 0 || s.permissions == nil {
		return map[string][]ReviewAssignee{}, nil
	}

	participants, err := s.reviewParticipantsForCollection(ctx, cc, currentUserID)
	if err != nil {
		return nil, err
	}
	participantByUserID := make(map[string]ReviewParticipant, len(participants))
	for _, participant := range participants {
		participantByUserID[participant.UserID] = participant
	}

	args := make([]any, 0, len(entryIDs))
	placeholders := make([]string, 0, len(entryIDs))
	for i, id := range entryIDs {
		args = append(args, id)
		placeholders = append(placeholders, fmt.Sprintf("$%d", i+1))
	}

	rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`
SELECT a.entry_id, a.user_id, COALESCE(u.email, ''), COALESCE(u.name, ''), COALESCE(sm.role, ''),
       a.assigned_at, COALESCE(a.assigned_by, ''), COALESCE(assigner.name, '')
FROM entry_review_assignees a
LEFT JOIN users u ON u.id = a.user_id
LEFT JOIN space_members sm ON sm.space_id = a.space_id AND sm.user_id = a.user_id
LEFT JOIN users assigner ON assigner.id = a.assigned_by
WHERE a.entry_id IN (%s)
ORDER BY a.assigned_at ASC, u.name ASC;
`, strings.Join(placeholders, ", ")), args...)
	if err != nil {
		return nil, fmt.Errorf("list review assignees: %w", err)
	}
	defer rows.Close()

	assigneesByEntryID := make(map[string][]ReviewAssignee, len(entryIDs))
	for rows.Next() {
		var (
			entryID  string
			assignee ReviewAssignee
		)
		if err := rows.Scan(
			&entryID,
			&assignee.UserID,
			&assignee.Email,
			&assignee.Name,
			&assignee.Role,
			&assignee.AssignedAt,
			&assignee.AssignedBy,
			&assignee.AssignedByName,
		); err != nil {
			return nil, fmt.Errorf("scan review assignee: %w", err)
		}
		if participant, ok := participantByUserID[assignee.UserID]; ok {
			assignee.CanReview = participant.CanReview
			assignee.CanApprove = participant.CanApprove
			assignee.IsCurrent = participant.IsCurrent
			if strings.TrimSpace(assignee.Name) == "" {
				assignee.Name = participant.Name
			}
			if strings.TrimSpace(assignee.Email) == "" {
				assignee.Email = participant.Email
			}
			if strings.TrimSpace(assignee.Role) == "" {
				assignee.Role = participant.Role
			}
		} else {
			assignee.IsCurrent = assignee.UserID == currentUserID
		}
		assigneesByEntryID[entryID] = append(assigneesByEntryID[entryID], assignee)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate review assignees: %w", err)
	}
	return assigneesByEntryID, nil
}

func (s *Service) UpdateEntryReviewAssignees(ctx context.Context, userID, spaceSlug, collectionName, entryID string, input UpdateEntryReviewAssigneesInput, role string) ([]ReviewAssignee, EntryReviewState, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return nil, EntryReviewState{}, err
	}
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	if !s.collectionActionAllowed(roleDef, cc.Collection.Name, "read") {
		return nil, EntryReviewState{}, ErrForbidden
	}
	if !roleDef.Capabilities.ReviewEntries && !roleDef.Capabilities.ApproveEntries {
		return nil, EntryReviewState{}, ErrForbidden
	}

	entry, err := s.GetEntry(ctx, userID, spaceSlug, collectionName, entryID, "")
	if err != nil {
		return nil, EntryReviewState{}, err
	}

	allowedParticipants, err := s.reviewParticipantsForCollection(ctx, cc, userID)
	if err != nil {
		return nil, EntryReviewState{}, err
	}
	allowedIDs := make(map[string]struct{}, len(allowedParticipants))
	approverIDs := make(map[string]struct{}, len(allowedParticipants))
	for _, participant := range allowedParticipants {
		allowedIDs[participant.UserID] = struct{}{}
		if participant.CanApprove {
			approverIDs[participant.UserID] = struct{}{}
		}
	}

	userIDs := normalizeReviewAssigneeIDs(input.UserIDs)
	for _, reviewerID := range userIDs {
		if _, ok := allowedIDs[reviewerID]; !ok {
			return nil, EntryReviewState{}, fmt.Errorf("%w: selected reviewer is not eligible for this collection", ErrInvalid)
		}
	}
	assignedApproverIDs := make([]string, 0, len(userIDs))
	for _, reviewerID := range userIDs {
		if _, ok := approverIDs[reviewerID]; ok {
			assignedApproverIDs = append(assignedApproverIDs, reviewerID)
		}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, EntryReviewState{}, fmt.Errorf("begin review assignee transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
DELETE FROM entry_review_assignees
WHERE entry_id = $1 AND space_id = $2 AND collection_id = $3;
`, entry.ID, entry.SpaceID, entry.CollectionID); err != nil {
		return nil, EntryReviewState{}, fmt.Errorf("clear review assignees: %w", err)
	}

	now := time.Now().UTC()
	if err := ensureEntryReviewStateTx(ctx, tx, entry); err != nil {
		return nil, EntryReviewState{}, err
	}
	for _, reviewerID := range userIDs {
		if _, err := tx.ExecContext(ctx, `
INSERT INTO entry_review_assignees (entry_id, space_id, collection_id, user_id, assigned_by, assigned_at)
VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6);
`, entry.ID, entry.SpaceID, entry.CollectionID, reviewerID, userID, now); err != nil {
			return nil, EntryReviewState{}, fmt.Errorf("insert review assignee: %w", err)
		}
	}

	if reviewAssignmentPolicy(cc.Collection) == "required" {
		approvalCount, err := pruneReviewApprovalsTx(ctx, tx, entry.ID, assignedApproverIDs)
		if err != nil {
			return nil, EntryReviewState{}, err
		}
		currentReviewStatus := reviewStateDefaultForEntry(entry)
		if entry.ReviewState != nil {
			currentReviewStatus = entry.ReviewState.Status
		}
		if shouldDowngradeApprovedReviewState(currentReviewStatus, approvalCount, requiredApprovals(cc.Collection)) {
			if _, err := tx.ExecContext(ctx, `
UPDATE entry_review_states
SET status = 'in_review',
    approved_by = NULL,
    approved_at = NULL,
    updated_at = $2
	WHERE entry_id = $1;
`, entry.ID, now); err != nil {
				return nil, EntryReviewState{}, fmt.Errorf("downgrade review state after assignee update: %w", err)
			}
		} else if strings.TrimSpace(strings.ToLower(currentReviewStatus)) == "approved" {
			latestApprovedBy, latestApprovedAt, err := latestReviewApprovalTx(ctx, tx, entry.ID)
			if err != nil {
				return nil, EntryReviewState{}, err
			}
			if _, err := tx.ExecContext(ctx, `
UPDATE entry_review_states
SET approved_by = NULLIF($2, ''),
    approved_at = $3,
    updated_at = $4
WHERE entry_id = $1;
`, entry.ID, latestApprovedBy, latestApprovedAt, now); err != nil {
				return nil, EntryReviewState{}, fmt.Errorf("refresh review approval metadata after assignee update: %w", err)
			}
		}
	}

	if _, err := tx.ExecContext(ctx, `
UPDATE entry_review_states
SET updated_at = $2
WHERE entry_id = $1;
`, entry.ID, now); err != nil {
		return nil, EntryReviewState{}, fmt.Errorf("touch review state after assignee update: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, EntryReviewState{}, fmt.Errorf("commit review assignee transaction: %w", err)
	}

	assigneesByEntryID, err := s.listReviewAssigneesMap(ctx, cc, userID, []string{entry.ID})
	if err != nil {
		return nil, EntryReviewState{}, err
	}
	state, err := s.GetEntryReviewState(ctx, userID, spaceSlug, collectionName, entryID, role)
	if err != nil {
		return nil, EntryReviewState{}, err
	}
	return assigneesByEntryID[entry.ID], state, nil
}
