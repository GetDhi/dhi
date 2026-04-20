package content

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"dhi/internal/schema"
)

type EntryReviewState struct {
	EntryID             string                      `json:"entry_id"`
	SpaceID             string                      `json:"space_id"`
	CollectionID        string                      `json:"collection_id"`
	Status              string                      `json:"status"`
	OpenThreadCount     int                         `json:"open_thread_count"`
	OpenThreadTargets   []ReviewThreadTargetSummary `json:"open_thread_targets"`
	ApprovalCount       int                         `json:"approval_count"`
	RequiredApprovals   int                         `json:"required_approvals"`
	CurrentUserApproved bool                        `json:"current_user_approved"`
	Approvals           []ReviewApproval            `json:"approvals"`
	Decisions           []ReviewDecision            `json:"decisions,omitempty"`
	Assignees           []ReviewAssignee            `json:"assignees"`
	RequestedBy         string                      `json:"requested_by,omitempty"`
	RequestedByName     string                      `json:"requested_by_name,omitempty"`
	RequestedAt         *time.Time                  `json:"requested_at,omitempty"`
	ApprovedBy          string                      `json:"approved_by,omitempty"`
	ApprovedByName      string                      `json:"approved_by_name,omitempty"`
	ApprovedAt          *time.Time                  `json:"approved_at,omitempty"`
	UpdatedAt           time.Time                   `json:"updated_at"`
}

type ReviewThreadTargetSummary struct {
	ThreadID               string `json:"thread_id,omitempty"`
	FieldName              string `json:"field_name,omitempty"`
	Locale                 string `json:"locale,omitempty"`
	Count                  int    `json:"count"`
	AnchoredCount          int    `json:"anchored_count,omitempty"`
	SuggestedCount         int    `json:"suggested_count,omitempty"`
	AppliedSuggestionCount int    `json:"applied_suggestion_count,omitempty"`
	AnchorQuote            string `json:"anchor_quote,omitempty"`
	AnchorFrom             int    `json:"anchor_from,omitempty"`
	AnchorTo               int    `json:"anchor_to,omitempty"`
}

type UpdateEntryReviewStateInput struct {
	Status string `json:"status"`
	Note   string `json:"note,omitempty"`
}

type ReviewStateConflictError struct {
	CurrentStatus string `json:"current_status"`
}

func (e *ReviewStateConflictError) Error() string {
	return "entry must be approved before publishing"
}

func (e *ReviewStateConflictError) Is(target error) bool {
	return target == ErrConflict
}

type OpenReviewThreadsConflictError struct {
	OpenThreadCount   int                         `json:"open_thread_count"`
	OpenThreadTargets []ReviewThreadTargetSummary `json:"open_thread_targets,omitempty"`
}

func (e *OpenReviewThreadsConflictError) Error() string {
	return "resolve all open review threads before approving or sending content live"
}

func (e *OpenReviewThreadsConflictError) Is(target error) bool {
	return target == ErrConflict
}

type SelfApprovalConflictError struct{}

func (e *SelfApprovalConflictError) Error() string {
	return "another reviewer must approve the latest changes before this entry can be approved"
}

func (e *SelfApprovalConflictError) Is(target error) bool {
	return target == ErrConflict
}

type ReviewAssigneesRequiredError struct{}

func (e *ReviewAssigneesRequiredError) Error() string {
	return "assign at least one reviewer before moving this entry into review"
}

func (e *ReviewAssigneesRequiredError) Is(target error) bool {
	return target == ErrConflict
}

type ReviewApproversRequiredError struct {
	RequiredApprovals int `json:"required_approvals"`
	AssignedApprovers int `json:"assigned_approvers"`
}

func (e *ReviewApproversRequiredError) Error() string {
	return "assign enough approval-capable reviewers before moving this entry into review"
}

func (e *ReviewApproversRequiredError) Is(target error) bool {
	return target == ErrConflict
}

type ReviewAssignmentConflictError struct{}

func (e *ReviewAssignmentConflictError) Error() string {
	return "only assigned reviewers can approve or request changes for this entry"
}

func (e *ReviewAssignmentConflictError) Is(target error) bool {
	return target == ErrConflict
}

type MissingReviewDecisionNoteError struct{}

func (e *MissingReviewDecisionNoteError) Error() string {
	return "a review note is required when requesting changes"
}

func (e *MissingReviewDecisionNoteError) Is(target error) bool {
	return target == ErrInvalid
}

func normalizeReviewStateStatus(status string) (string, error) {
	switch strings.TrimSpace(strings.ToLower(status)) {
	case "", "drafting":
		return "drafting", nil
	case "in_review":
		return "in_review", nil
	case "approved":
		return "approved", nil
	case "changes_requested":
		return "changes_requested", nil
	default:
		return "", fmt.Errorf("%w: review state must be drafting, in_review, approved, or changes_requested", ErrInvalid)
	}
}

func reviewStateDefaultForEntry(entry Entry) string {
	if entry.Status == "published" || entry.Status == "scheduled" || entry.PublishedAt != nil {
		return "approved"
	}
	return "drafting"
}

func defaultEntryReviewState(entry Entry, requiredApprovals int) *EntryReviewState {
	return &EntryReviewState{
		EntryID:             entry.ID,
		SpaceID:             entry.SpaceID,
		CollectionID:        entry.CollectionID,
		Status:              reviewStateDefaultForEntry(entry),
		OpenThreadCount:     0,
		OpenThreadTargets:   []ReviewThreadTargetSummary{},
		ApprovalCount:       0,
		RequiredApprovals:   requiredApprovals,
		CurrentUserApproved: false,
		Approvals:           []ReviewApproval{},
		Decisions:           []ReviewDecision{},
		Assignees:           []ReviewAssignee{},
		UpdatedAt:           entry.UpdatedAt,
	}
}

func reviewStateStatusExpression(entryTable string) string {
	table := strings.TrimSpace(entryTable)
	if table == "" {
		table = "entries"
	}
	return fmt.Sprintf(
		`COALESCE((SELECT rs.status FROM entry_review_states rs WHERE rs.entry_id = %s.id), CASE WHEN %s.status IN ('published', 'scheduled') OR %s.published_at IS NOT NULL THEN 'approved' ELSE 'drafting' END)`,
		table,
		table,
		table,
	)
}

func reviewStateResetsForEntryChange(previous, next Entry) bool {
	if previous.Locale != next.Locale || previous.Slug != next.Slug {
		return true
	}
	return !reflect.DeepEqual(previous.Data, next.Data)
}

func selfApprovalPolicy(collection schema.Collection) string {
	policy := strings.TrimSpace(strings.ToLower(collection.Settings.Editor.SelfApprovalPolicy))
	switch policy {
	case "disallow":
		return "disallow"
	default:
		return "allow"
	}
}

func (s *Service) openReviewThreadCount(ctx context.Context, spaceID, collectionID, entryID string) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `
SELECT COUNT(*)
FROM review_threads
WHERE entry_id = $1 AND space_id = $2 AND collection_id = $3 AND status = 'open';
`, entryID, spaceID, collectionID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count open review threads: %w", err)
	}
	return count, nil
}

func (s *Service) openReviewThreadCounts(ctx context.Context, entryIDs []string) (map[string]int, error) {
	if len(entryIDs) == 0 {
		return map[string]int{}, nil
	}

	args := make([]any, 0, len(entryIDs))
	placeholders := make([]string, 0, len(entryIDs))
	for i, id := range entryIDs {
		args = append(args, id)
		placeholders = append(placeholders, fmt.Sprintf("$%d", i+1))
	}

	rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`
SELECT entry_id, COUNT(*)
FROM review_threads
WHERE entry_id IN (%s) AND status = 'open'
GROUP BY entry_id;
`, strings.Join(placeholders, ", ")), args...)
	if err != nil {
		return nil, fmt.Errorf("list open review thread counts: %w", err)
	}
	defer rows.Close()

	out := map[string]int{}
	for rows.Next() {
		var entryID string
		var count int
		if err := rows.Scan(&entryID, &count); err != nil {
			return nil, fmt.Errorf("scan open review thread count: %w", err)
		}
		out[entryID] = count
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate open review thread counts: %w", err)
	}
	return out, nil
}

func (s *Service) openReviewThreadTargets(ctx context.Context, entryIDs []string) (map[string][]ReviewThreadTargetSummary, error) {
	if len(entryIDs) == 0 {
		return map[string][]ReviewThreadTargetSummary{}, nil
	}

	args := make([]any, 0, len(entryIDs))
	placeholders := make([]string, 0, len(entryIDs))
	for i, id := range entryIDs {
		args = append(args, id)
		placeholders = append(placeholders, fmt.Sprintf("$%d", i+1))
	}

	rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`
SELECT entry_id,
       COALESCE((ARRAY_AGG(id ORDER BY updated_at DESC))[1], ''),
       COALESCE(field_name, ''),
       COALESCE(locale, ''),
       COUNT(*),
       COUNT(*) FILTER (WHERE anchor_json IS NOT NULL),
       COUNT(*) FILTER (WHERE (COALESCE(suggestion_kind, '') <> '' OR suggestion_payload_json IS NOT NULL) AND suggestion_applied_at IS NULL),
       COUNT(*) FILTER (WHERE (COALESCE(suggestion_kind, '') <> '' OR suggestion_payload_json IS NOT NULL) AND suggestion_applied_at IS NOT NULL),
       COALESCE((ARRAY_REMOVE(ARRAY_AGG(CASE WHEN anchor_json IS NOT NULL THEN anchor_json->>'quote' END ORDER BY updated_at DESC), NULL))[1], ''),
       COALESCE(((ARRAY_REMOVE(ARRAY_AGG(CASE WHEN anchor_json IS NOT NULL THEN anchor_json->>'from' END ORDER BY updated_at DESC), NULL))[1])::int, 0),
       COALESCE(((ARRAY_REMOVE(ARRAY_AGG(CASE WHEN anchor_json IS NOT NULL THEN anchor_json->>'to' END ORDER BY updated_at DESC), NULL))[1])::int, 0)
FROM review_threads
WHERE entry_id IN (%s) AND status = 'open'
GROUP BY entry_id, COALESCE(field_name, ''), COALESCE(locale, '')
ORDER BY entry_id ASC, COUNT(*) DESC, COALESCE(field_name, '') ASC, COALESCE(locale, '') ASC;
`, strings.Join(placeholders, ", ")), args...)
	if err != nil {
		return nil, fmt.Errorf("list open review thread targets: %w", err)
	}
	defer rows.Close()

	out := map[string][]ReviewThreadTargetSummary{}
	for rows.Next() {
		var entryID string
		var target ReviewThreadTargetSummary
		if err := rows.Scan(
			&entryID,
			&target.ThreadID,
			&target.FieldName,
			&target.Locale,
			&target.Count,
			&target.AnchoredCount,
			&target.SuggestedCount,
			&target.AppliedSuggestionCount,
			&target.AnchorQuote,
			&target.AnchorFrom,
			&target.AnchorTo,
		); err != nil {
			return nil, fmt.Errorf("scan open review thread target: %w", err)
		}
		out[entryID] = append(out[entryID], target)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate open review thread targets: %w", err)
	}
	return out, nil
}

func (s *Service) attachReviewStates(ctx context.Context, currentUserID string, collection schema.Collection, entries []Entry) error {
	if len(entries) == 0 {
		return nil
	}
	ids := make([]string, 0, len(entries))
	requiredApprovalCount := requiredApprovals(collection)
	for i := range entries {
		entries[i].ReviewState = defaultEntryReviewState(entries[i], requiredApprovalCount)
		if strings.TrimSpace(entries[i].ID) != "" {
			ids = append(ids, entries[i].ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	openThreadCounts, err := s.openReviewThreadCounts(ctx, ids)
	if err != nil {
		return err
	}
	openThreadTargets, err := s.openReviewThreadTargets(ctx, ids)
	if err != nil {
		return err
	}
	assigneesByEntryID, err := s.listReviewAssigneesMap(ctx, CollectionContext{
		Space:      schema.Space{ID: entries[0].SpaceID},
		Collection: collection,
	}, currentUserID, ids)
	if err != nil {
		return err
	}
	approvalSummaries, err := s.reviewApprovalSummaries(ctx, currentUserID, ids)
	if err != nil {
		return err
	}
	approvalsByEntryID, err := s.listReviewApprovalsMap(ctx, currentUserID, ids)
	if err != nil {
		return err
	}

	placeholders := make([]string, 0, len(ids))
	args := make([]any, 0, len(ids))
	for i, id := range ids {
		placeholders = append(placeholders, fmt.Sprintf("$%d", i+1))
		args = append(args, id)
	}

	rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`
SELECT s.entry_id, s.space_id, s.collection_id, s.status,
       COALESCE((SELECT COUNT(*) FROM review_threads rt WHERE rt.entry_id = s.entry_id AND rt.status = 'open'), 0),
       COALESCE(s.requested_by, ''), COALESCE(requester.name, ''), s.requested_at,
       COALESCE(s.approved_by, ''), COALESCE(approver.name, ''), s.approved_at,
       s.updated_at
FROM entry_review_states s
LEFT JOIN users requester ON requester.id = s.requested_by
LEFT JOIN users approver ON approver.id = s.approved_by
WHERE s.entry_id IN (%s);
`, strings.Join(placeholders, ", ")), args...)
	if err != nil {
		return fmt.Errorf("list entry review states: %w", err)
	}
	defer rows.Close()

	stateByEntryID := make(map[string]*EntryReviewState, len(ids))
	for rows.Next() {
		state := &EntryReviewState{}
		if err := rows.Scan(
			&state.EntryID,
			&state.SpaceID,
			&state.CollectionID,
			&state.Status,
			&state.OpenThreadCount,
			&state.RequestedBy,
			&state.RequestedByName,
			&state.RequestedAt,
			&state.ApprovedBy,
			&state.ApprovedByName,
			&state.ApprovedAt,
			&state.UpdatedAt,
		); err != nil {
			return fmt.Errorf("scan entry review state: %w", err)
		}
		stateByEntryID[state.EntryID] = state
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate entry review states: %w", err)
	}

	for i := range entries {
		if count, ok := openThreadCounts[entries[i].ID]; ok && entries[i].ReviewState != nil {
			entries[i].ReviewState.OpenThreadCount = count
		}
		if targets, ok := openThreadTargets[entries[i].ID]; ok && entries[i].ReviewState != nil {
			entries[i].ReviewState.OpenThreadTargets = targets
		}
		if summary, ok := approvalSummaries[entries[i].ID]; ok && entries[i].ReviewState != nil {
			entries[i].ReviewState.ApprovalCount = summary.Count
			entries[i].ReviewState.CurrentUserApproved = summary.CurrentUserApproved
		}
		if approvals, ok := approvalsByEntryID[entries[i].ID]; ok && entries[i].ReviewState != nil {
			entries[i].ReviewState.Approvals = approvals
		}
		if assignees, ok := assigneesByEntryID[entries[i].ID]; ok && entries[i].ReviewState != nil {
			entries[i].ReviewState.Assignees = assignees
		}
		if state, ok := stateByEntryID[entries[i].ID]; ok {
			if count, ok := openThreadCounts[entries[i].ID]; ok {
				state.OpenThreadCount = count
			}
			if targets, ok := openThreadTargets[entries[i].ID]; ok {
				state.OpenThreadTargets = targets
			} else if state.OpenThreadTargets == nil {
				state.OpenThreadTargets = []ReviewThreadTargetSummary{}
			}
			state.RequiredApprovals = requiredApprovalCount
			if summary, ok := approvalSummaries[entries[i].ID]; ok {
				state.ApprovalCount = summary.Count
				state.CurrentUserApproved = summary.CurrentUserApproved
			}
			if approvals, ok := approvalsByEntryID[entries[i].ID]; ok {
				state.Approvals = approvals
			} else if state.Approvals == nil {
				state.Approvals = []ReviewApproval{}
			}
			if assignees, ok := assigneesByEntryID[entries[i].ID]; ok {
				state.Assignees = assignees
			} else if state.Assignees == nil {
				state.Assignees = []ReviewAssignee{}
			}
			entries[i].ReviewState = state
		}
	}
	return nil
}

func (s *Service) RequireApprovedReviewState(ctx context.Context, userID, spaceSlug, collectionName, entryID, role, nextStatus string) error {
	switch strings.TrimSpace(strings.ToLower(nextStatus)) {
	case "published", "scheduled":
	default:
		return nil
	}

	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return err
	}
	if strings.TrimSpace(strings.ToLower(cc.Collection.Settings.Editor.ReviewPolicy)) != "required" {
		return nil
	}
	if strings.TrimSpace(entryID) == "" {
		return &ReviewStateConflictError{CurrentStatus: "drafting"}
	}

	state, err := s.GetEntryReviewState(ctx, userID, spaceSlug, collectionName, entryID, role)
	if err != nil {
		return err
	}
	if state.OpenThreadCount > 0 {
		return &OpenReviewThreadsConflictError{
			OpenThreadCount:   state.OpenThreadCount,
			OpenThreadTargets: state.OpenThreadTargets,
		}
	}
	if state.Status != "approved" {
		return &ReviewStateConflictError{CurrentStatus: state.Status}
	}
	return nil
}

func (s *Service) GetEntryReviewState(ctx context.Context, userID, spaceSlug, collectionName, entryID, role string) (EntryReviewState, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return EntryReviewState{}, err
	}
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	if !s.collectionActionAllowed(roleDef, cc.Collection.Name, "read") {
		return EntryReviewState{}, ErrForbidden
	}
	entry, err := s.GetEntry(ctx, userID, spaceSlug, collectionName, entryID, "")
	if err != nil {
		return EntryReviewState{}, err
	}

	row := s.db.QueryRowContext(ctx, `
SELECT s.entry_id, s.space_id, s.collection_id, s.status,
       COALESCE((SELECT COUNT(*) FROM review_threads rt WHERE rt.entry_id = s.entry_id AND rt.status = 'open'), 0),
       COALESCE(s.requested_by, ''), COALESCE(requester.name, ''), s.requested_at,
       COALESCE(s.approved_by, ''), COALESCE(approver.name, ''), s.approved_at,
       s.updated_at
FROM entry_review_states s
LEFT JOIN users requester ON requester.id = s.requested_by
LEFT JOIN users approver ON approver.id = s.approved_by
WHERE s.entry_id = $1 AND s.space_id = $2 AND s.collection_id = $3;
`, entryID, cc.Space.ID, cc.Collection.ID)

	var state EntryReviewState
	if err := row.Scan(
		&state.EntryID,
		&state.SpaceID,
		&state.CollectionID,
		&state.Status,
		&state.OpenThreadCount,
		&state.RequestedBy,
		&state.RequestedByName,
		&state.RequestedAt,
		&state.ApprovedBy,
		&state.ApprovedByName,
		&state.ApprovedAt,
		&state.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			openThreadCount, countErr := s.openReviewThreadCount(ctx, entry.SpaceID, entry.CollectionID, entry.ID)
			if countErr != nil {
				return EntryReviewState{}, countErr
			}
			assigneesByEntryID, assigneeErr := s.listReviewAssigneesMap(ctx, cc, userID, []string{entry.ID})
			if assigneeErr != nil {
				return EntryReviewState{}, assigneeErr
			}
			assignees := assigneesByEntryID[entry.ID]
			if assignees == nil {
				assignees = []ReviewAssignee{}
			}
			approvalSummaries, approvalErr := s.reviewApprovalSummaries(ctx, userID, []string{entry.ID})
			if approvalErr != nil {
				return EntryReviewState{}, approvalErr
			}
			approvalsByEntryID, approvalsErr := s.listReviewApprovalsMap(ctx, userID, []string{entry.ID})
			if approvalsErr != nil {
				return EntryReviewState{}, approvalsErr
			}
			summary := approvalSummaries[entry.ID]
			return EntryReviewState{
				EntryID:             entry.ID,
				SpaceID:             entry.SpaceID,
				CollectionID:        entry.CollectionID,
				Status:              reviewStateDefaultForEntry(entry),
				OpenThreadCount:     openThreadCount,
				ApprovalCount:       summary.Count,
				RequiredApprovals:   requiredApprovals(cc.Collection),
				CurrentUserApproved: summary.CurrentUserApproved,
				Approvals:           approvalsByEntryID[entry.ID],
				OpenThreadTargets:   []ReviewThreadTargetSummary{},
				Decisions:           []ReviewDecision{},
				Assignees:           assignees,
				UpdatedAt:           entry.UpdatedAt,
			}, nil
		}
		return EntryReviewState{}, fmt.Errorf("load entry review state: %w", err)
	}
	assigneesByEntryID, assigneeErr := s.listReviewAssigneesMap(ctx, cc, userID, []string{entry.ID})
	if assigneeErr == nil {
		state.Assignees = assigneesByEntryID[entry.ID]
	}
	openThreadTargets, targetsErr := s.openReviewThreadTargets(ctx, []string{entry.ID})
	if targetsErr == nil {
		state.OpenThreadTargets = openThreadTargets[entry.ID]
	}
	approvalSummaries, approvalErr := s.reviewApprovalSummaries(ctx, userID, []string{entry.ID})
	if approvalErr == nil {
		state.ApprovalCount = approvalSummaries[entry.ID].Count
		state.CurrentUserApproved = approvalSummaries[entry.ID].CurrentUserApproved
	}
	approvalsByEntryID, approvalsErr := s.listReviewApprovalsMap(ctx, userID, []string{entry.ID})
	if approvalsErr == nil {
		state.Approvals = approvalsByEntryID[entry.ID]
	}
	decisions, decisionsErr := s.listReviewDecisions(ctx, entry.ID, 20)
	if decisionsErr == nil {
		state.Decisions = decisions
	}
	state.RequiredApprovals = requiredApprovals(cc.Collection)
	if state.Approvals == nil {
		state.Approvals = []ReviewApproval{}
	}
	if state.OpenThreadTargets == nil {
		state.OpenThreadTargets = []ReviewThreadTargetSummary{}
	}
	if state.Decisions == nil {
		state.Decisions = []ReviewDecision{}
	}
	if state.Assignees == nil {
		state.Assignees = []ReviewAssignee{}
	}
	return state, nil
}

func (s *Service) UpdateEntryReviewState(ctx context.Context, userID, spaceSlug, collectionName, entryID string, input UpdateEntryReviewStateInput, role string) (EntryReviewState, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return EntryReviewState{}, err
	}
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	if !s.collectionActionAllowed(roleDef, cc.Collection.Name, "read") {
		return EntryReviewState{}, ErrForbidden
	}
	entry, err := s.GetEntry(ctx, userID, spaceSlug, collectionName, entryID, "")
	if err != nil {
		return EntryReviewState{}, err
	}
	status, err := normalizeReviewStateStatus(input.Status)
	if err != nil {
		return EntryReviewState{}, err
	}
	note, err := normalizeReviewDecisionNote(input.Note)
	if err != nil {
		return EntryReviewState{}, err
	}
	if status == "changes_requested" && note == "" {
		return EntryReviewState{}, &MissingReviewDecisionNoteError{}
	}
	switch status {
	case "drafting", "in_review":
		if !roleDef.Capabilities.ReviewEntries {
			return EntryReviewState{}, ErrForbidden
		}
	case "approved", "changes_requested":
		if !roleDef.Capabilities.ApproveEntries {
			return EntryReviewState{}, ErrForbidden
		}
	}
	openThreadCount, err := s.openReviewThreadCount(ctx, entry.SpaceID, entry.CollectionID, entry.ID)
	if err != nil {
		return EntryReviewState{}, err
	}
	if status == "approved" && selfApprovalPolicy(cc.Collection) == "disallow" && strings.TrimSpace(entry.UpdatedBy) == strings.TrimSpace(userID) {
		return EntryReviewState{}, &SelfApprovalConflictError{}
	}
	if status == "approved" && openThreadCount > 0 {
		openThreadTargets, targetsErr := s.openReviewThreadTargets(ctx, []string{entry.ID})
		if targetsErr != nil {
			return EntryReviewState{}, targetsErr
		}
		return EntryReviewState{}, &OpenReviewThreadsConflictError{
			OpenThreadCount:   openThreadCount,
			OpenThreadTargets: openThreadTargets[entry.ID],
		}
	}

	now := time.Now().UTC()
	requiredApprovalCount := requiredApprovals(cc.Collection)
	state := EntryReviewState{
		EntryID:             entry.ID,
		SpaceID:             entry.SpaceID,
		CollectionID:        entry.CollectionID,
		Status:              status,
		OpenThreadCount:     openThreadCount,
		ApprovalCount:       0,
		RequiredApprovals:   requiredApprovalCount,
		CurrentUserApproved: false,
		UpdatedAt:           now,
	}

	existing, err := s.GetEntryReviewState(ctx, userID, spaceSlug, collectionName, entryID, role)
	if err == nil {
		state.Decisions = existing.Decisions
		state.RequestedBy = existing.RequestedBy
		state.RequestedByName = existing.RequestedByName
		state.RequestedAt = existing.RequestedAt
		state.ApprovedBy = existing.ApprovedBy
		state.ApprovedByName = existing.ApprovedByName
		state.ApprovedAt = existing.ApprovedAt
		state.Assignees = existing.Assignees
	} else if !errors.Is(err, ErrNotFound) {
		return EntryReviewState{}, err
	}
	assigneeIDs := reviewAssigneeUserIDs(state.Assignees)
	assignmentPolicy := reviewAssignmentPolicy(cc.Collection)
	if assignmentPolicy == "required" {
		approvalCapableAssignees := approvalCapableReviewAssigneeCount(state.Assignees)
		switch status {
		case "in_review":
			if len(assigneeIDs) == 0 {
				return EntryReviewState{}, &ReviewAssigneesRequiredError{}
			}
			if approvalCapableAssignees < requiredApprovalCount {
				return EntryReviewState{}, &ReviewApproversRequiredError{
					RequiredApprovals: requiredApprovalCount,
					AssignedApprovers: approvalCapableAssignees,
				}
			}
		case "approved", "changes_requested":
			if len(assigneeIDs) == 0 {
				return EntryReviewState{}, &ReviewAssigneesRequiredError{}
			}
			if !slices.Contains(assigneeIDs, strings.TrimSpace(userID)) {
				return EntryReviewState{}, &ReviewAssignmentConflictError{}
			}
		}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return EntryReviewState{}, fmt.Errorf("begin review state transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	switch status {
	case "drafting":
		if err := clearReviewApprovalsTx(ctx, tx, entry.ID); err != nil {
			return EntryReviewState{}, err
		}
		state.RequestedBy = ""
		state.RequestedByName = ""
		state.RequestedAt = nil
		state.ApprovedBy = ""
		state.ApprovedByName = ""
		state.ApprovedAt = nil
	case "in_review":
		if err := clearReviewApprovalsTx(ctx, tx, entry.ID); err != nil {
			return EntryReviewState{}, err
		}
		state.RequestedBy = userID
		state.RequestedByName = ""
		state.RequestedAt = &now
		state.ApprovedBy = ""
		state.ApprovedByName = ""
		state.ApprovedAt = nil
	case "approved":
		if state.RequestedAt == nil {
			state.RequestedBy = userID
			state.RequestedAt = &now
		}
		count, currentUserApproved, approvalErr := recordReviewApprovalTx(ctx, tx, entry, userID, now)
		if approvalErr != nil {
			return EntryReviewState{}, approvalErr
		}
		state.ApprovalCount = count
		state.CurrentUserApproved = currentUserApproved
		if count >= requiredApprovalCount {
			state.ApprovedBy = userID
			state.ApprovedByName = ""
			state.ApprovedAt = &now
		} else {
			state.Status = "in_review"
			state.ApprovedBy = ""
			state.ApprovedByName = ""
			state.ApprovedAt = nil
		}
	case "changes_requested":
		if err := clearReviewApprovalsTx(ctx, tx, entry.ID); err != nil {
			return EntryReviewState{}, err
		}
		state.ApprovedBy = ""
		state.ApprovedByName = ""
		state.ApprovedAt = nil
	}

	if err := upsertEntryReviewStateTx(ctx, tx, state); err != nil {
		return EntryReviewState{}, err
	}
	if err := insertReviewDecisionTx(ctx, tx, ReviewDecision{
		EntryID:      entry.ID,
		SpaceID:      entry.SpaceID,
		CollectionID: entry.CollectionID,
		ActorUserID:  userID,
		FromStatus:   existing.Status,
		ToStatus:     state.Status,
		Note:         note,
		CreatedAt:    now,
	}); err != nil {
		return EntryReviewState{}, err
	}
	if err := tx.Commit(); err != nil {
		return EntryReviewState{}, fmt.Errorf("commit review state transaction: %w", err)
	}
	return s.GetEntryReviewState(ctx, userID, spaceSlug, collectionName, entryID, role)
}

func upsertEntryReviewStateTx(ctx context.Context, tx *sql.Tx, state EntryReviewState) error {
	_, err := tx.ExecContext(ctx, `
INSERT INTO entry_review_states (entry_id, space_id, collection_id, status, requested_by, requested_at, approved_by, approved_at, updated_at)
VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6, NULLIF($7, ''), $8, $9)
ON CONFLICT (entry_id) DO UPDATE SET
  status = EXCLUDED.status,
  requested_by = EXCLUDED.requested_by,
  requested_at = EXCLUDED.requested_at,
  approved_by = EXCLUDED.approved_by,
  approved_at = EXCLUDED.approved_at,
  updated_at = EXCLUDED.updated_at;
`, state.EntryID, state.SpaceID, state.CollectionID, state.Status, state.RequestedBy, state.RequestedAt, state.ApprovedBy, state.ApprovedAt, state.UpdatedAt)
	if err != nil {
		return fmt.Errorf("upsert entry review state: %w", err)
	}
	return nil
}

func ensureEntryReviewStateTx(ctx context.Context, tx *sql.Tx, entry Entry) error {
	status := reviewStateDefaultForEntry(entry)
	var approvedBy any
	var approvedAt any
	if status == "approved" {
		approvedBy = entry.UpdatedBy
		approvedAt = entry.UpdatedAt
	}
	_, err := tx.ExecContext(ctx, `
INSERT INTO entry_review_states (entry_id, space_id, collection_id, status, approved_by, approved_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (entry_id) DO NOTHING;
`, entry.ID, entry.SpaceID, entry.CollectionID, status, approvedBy, approvedAt, entry.UpdatedAt)
	if err != nil {
		return fmt.Errorf("ensure entry review state: %w", err)
	}
	return nil
}

func resetEntryReviewStateForContentChangeTx(ctx context.Context, tx *sql.Tx, previous, next Entry) error {
	if !reviewStateResetsForEntryChange(previous, next) {
		return nil
	}
	_, err := tx.ExecContext(ctx, `
INSERT INTO entry_review_states (entry_id, space_id, collection_id, status, requested_by, requested_at, approved_by, approved_at, updated_at)
VALUES ($1, $2, $3, 'drafting', NULL, NULL, NULL, NULL, $4)
ON CONFLICT (entry_id) DO UPDATE SET
  status = 'drafting',
  requested_by = NULL,
  requested_at = NULL,
  approved_by = NULL,
  approved_at = NULL,
  updated_at = EXCLUDED.updated_at;
`, next.ID, next.SpaceID, next.CollectionID, next.UpdatedAt)
	if err != nil {
		return fmt.Errorf("reset entry review state: %w", err)
	}
	if err := clearReviewApprovalsTx(ctx, tx, next.ID); err != nil {
		return err
	}
	return nil
}
