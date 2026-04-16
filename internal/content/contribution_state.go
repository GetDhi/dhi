package content

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"dhi/internal/permissions"
	"dhi/internal/schema"
)

type EntryContributionState struct {
	EntryID         string                 `json:"entry_id"`
	SpaceID         string                 `json:"space_id"`
	CollectionID    string                 `json:"collection_id"`
	Status          string                 `json:"status"`
	Merge           *ContributionMergeSummary `json:"merge,omitempty"`
	Decisions       []ContributionDecision `json:"decisions,omitempty"`
	SubmittedBy     string                 `json:"submitted_by,omitempty"`
	SubmittedByName string                 `json:"submitted_by_name,omitempty"`
	SubmittedAt     *time.Time             `json:"submitted_at,omitempty"`
	DecidedBy       string                 `json:"decided_by,omitempty"`
	DecidedByName   string                 `json:"decided_by_name,omitempty"`
	DecidedAt       *time.Time             `json:"decided_at,omitempty"`
	DecisionNote    string                 `json:"decision_note,omitempty"`
	UpdatedAt       time.Time              `json:"updated_at"`
}

type UpdateEntryContributionStateInput struct {
	Status     string   `json:"status"`
	Note       string   `json:"note,omitempty"`
	MergeFields []string `json:"merge_fields,omitempty"`
}

type ContributionStateConflictError struct {
	CurrentStatus string `json:"current_status"`
}

func (e *ContributionStateConflictError) Error() string {
	return "entry contribution must be accepted before it can go live"
}

func (e *ContributionStateConflictError) Is(target error) bool {
	return target == ErrConflict
}

type MissingContributionDecisionNoteError struct{}

func (e *MissingContributionDecisionNoteError) Error() string {
	return "a contribution decision note is required when rejecting a contribution"
}

func (e *MissingContributionDecisionNoteError) Is(target error) bool {
	return target == ErrInvalid
}

func normalizeContributionStateStatus(status string) (string, error) {
	switch strings.TrimSpace(strings.ToLower(status)) {
	case "", "accepted":
		return "accepted", nil
	case "proposed":
		return "proposed", nil
	case "rejected":
		return "rejected", nil
	default:
		return "", fmt.Errorf("%w: contribution state must be proposed, accepted, or rejected", ErrInvalid)
	}
}

func contributionMode(collection schema.Collection) string {
	switch strings.TrimSpace(strings.ToLower(collection.Settings.Editor.ContributionMode)) {
	case "inbox":
		return "inbox"
	case "open":
		return "open"
	default:
		return "closed"
	}
}

func defaultEntryContributionState(collection schema.Collection, entry Entry) *EntryContributionState {
	if contributionMode(collection) == "closed" {
		return nil
	}
	return &EntryContributionState{
		EntryID:      entry.ID,
		SpaceID:      entry.SpaceID,
		CollectionID: entry.CollectionID,
		Status:       "accepted",
		Decisions:    []ContributionDecision{},
		UpdatedAt:    entry.UpdatedAt,
	}
}

func contributionStateExpression(entryTable string, collection schema.Collection) string {
	if contributionMode(collection) == "closed" {
		return "'accepted'"
	}
	table := strings.TrimSpace(entryTable)
	if table == "" {
		table = "entries"
	}
	return fmt.Sprintf(`COALESCE((SELECT cs.status FROM entry_contribution_states cs WHERE cs.entry_id = %s.id), 'accepted')`, table)
}

func contributionSubmissionAllowed(collection schema.Collection, role permissions.RoleDefinition) bool {
	return contributionMode(collection) != "closed" && role.Capabilities.SubmitContributions
}

func contributionManagementAllowed(collection schema.Collection, role permissions.RoleDefinition) bool {
	return contributionMode(collection) != "closed" && role.Capabilities.ManageContributions
}

func contributionEditableBySubmitter(collection schema.Collection, role permissions.RoleDefinition, currentUserID string, entry Entry, state *EntryContributionState) bool {
	if !contributionSubmissionAllowed(collection, role) {
		return false
	}
	if strings.TrimSpace(currentUserID) == "" || entry.CreatedBy != currentUserID {
		return false
	}
	if state == nil {
		return false
	}
	return state.Status == "proposed" || state.Status == "rejected"
}

func contributionStateResetsForEntryChange(previous, next Entry) bool {
	if previous.Status != next.Status || previous.Locale != next.Locale || previous.Slug != next.Slug || previous.CommentMode != next.CommentMode {
		return true
	}
	if (previous.ScheduledAt == nil) != (next.ScheduledAt == nil) {
		return true
	}
	if previous.ScheduledAt != nil && next.ScheduledAt != nil && !previous.ScheduledAt.Equal(*next.ScheduledAt) {
		return true
	}
	return !reflect.DeepEqual(previous.Data, next.Data)
}

func (s *Service) attachContributionStates(ctx context.Context, collection schema.Collection, entries []Entry) error {
	if len(entries) == 0 || contributionMode(collection) == "closed" {
		return nil
	}

	ids := make([]string, 0, len(entries))
	for i := range entries {
		entries[i].ContributionState = defaultEntryContributionState(collection, entries[i])
		if strings.TrimSpace(entries[i].ID) != "" {
			ids = append(ids, entries[i].ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	decisionMap, err := s.listContributionDecisionsMap(ctx, ids, 10)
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
       s.merge_json,
       COALESCE(s.submitted_by, ''), COALESCE(submitter.name, ''), s.submitted_at,
       COALESCE(s.decided_by, ''), COALESCE(decider.name, ''), s.decided_at,
       COALESCE(s.decision_note, ''), s.updated_at
FROM entry_contribution_states s
LEFT JOIN users submitter ON submitter.id = s.submitted_by
LEFT JOIN users decider ON decider.id = s.decided_by
WHERE s.entry_id IN (%s);
`, strings.Join(placeholders, ", ")), args...)
	if err != nil {
		return fmt.Errorf("list entry contribution states: %w", err)
	}
	defer rows.Close()

	stateByEntryID := map[string]*EntryContributionState{}
	for rows.Next() {
		state := &EntryContributionState{}
		if err := rows.Scan(
			&state.EntryID,
			&state.SpaceID,
			&state.CollectionID,
			&state.Status,
			&sqlJSON{dest: &state.Merge},
			&state.SubmittedBy,
			&state.SubmittedByName,
			&state.SubmittedAt,
			&state.DecidedBy,
			&state.DecidedByName,
			&state.DecidedAt,
			&state.DecisionNote,
			&state.UpdatedAt,
		); err != nil {
			return fmt.Errorf("scan entry contribution state: %w", err)
		}
		if decisions, ok := decisionMap[state.EntryID]; ok {
			state.Decisions = decisions
		} else {
			state.Decisions = []ContributionDecision{}
		}
		stateByEntryID[state.EntryID] = state
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate entry contribution states: %w", err)
	}

	for i := range entries {
		if state, ok := stateByEntryID[entries[i].ID]; ok {
			entries[i].ContributionState = state
		} else if entries[i].ContributionState != nil {
			entries[i].ContributionState.Decisions = []ContributionDecision{}
		}
	}
	return nil
}

func (s *Service) entryContributionState(ctx context.Context, collection schema.Collection, entry Entry) (*EntryContributionState, error) {
	batch := []Entry{entry}
	if err := s.attachContributionStates(ctx, collection, batch); err != nil {
		return nil, err
	}
	return batch[0].ContributionState, nil
}

func (s *Service) GetEntryContributionState(ctx context.Context, userID, spaceSlug, collectionName, entryID, role string) (*EntryContributionState, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return nil, err
	}
	if contributionMode(cc.Collection) == "closed" {
		return nil, ErrForbidden
	}
	entry, err := s.GetEntry(ctx, userID, spaceSlug, collectionName, entryID, role)
	if err != nil {
		return nil, err
	}
	return s.entryContributionState(ctx, cc.Collection, entry)
}

func (s *Service) RequireAcceptedContributionState(ctx context.Context, userID, spaceSlug, collectionName, entryID, role, nextStatus string) error {
	nextStatus = strings.TrimSpace(strings.ToLower(nextStatus))
	if nextStatus != "published" && nextStatus != "scheduled" {
		return nil
	}
	if strings.TrimSpace(entryID) == "" {
		return nil
	}
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return err
	}
	if contributionMode(cc.Collection) == "closed" {
		return nil
	}
	entry, err := s.GetEntry(ctx, userID, spaceSlug, collectionName, entryID, role)
	if err != nil {
		return err
	}
	state, err := s.entryContributionState(ctx, cc.Collection, entry)
	if err != nil {
		return err
	}
	if state == nil || state.Status == "accepted" {
		return nil
	}
	return &ContributionStateConflictError{CurrentStatus: state.Status}
}

func (s *Service) UpdateEntryContributionState(ctx context.Context, userID, spaceSlug, collectionName, entryID string, input UpdateEntryContributionStateInput, role string) (Entry, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return Entry{}, err
	}
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	if !contributionManagementAllowed(cc.Collection, roleDef) {
		return Entry{}, ErrForbidden
	}
	entry, err := s.GetEntry(ctx, userID, spaceSlug, collectionName, entryID, "")
	if err != nil {
		return Entry{}, err
	}
	status, err := normalizeContributionStateStatus(input.Status)
	if err != nil {
		return Entry{}, err
	}
	note := strings.TrimSpace(input.Note)
	if status == "rejected" && note == "" {
		return Entry{}, &MissingContributionDecisionNoteError{}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Entry{}, fmt.Errorf("begin contribution state transaction: %w", err)
	}
	defer tx.Rollback()

	if status == "accepted" && len(input.MergeFields) > 0 {
		updatedEntry, relations, mergeSummary, mergeErr := s.applyContributionPartialMergeTx(ctx, tx, cc, roleDef, entry, userID, input.MergeFields)
		if mergeErr != nil {
			return Entry{}, mergeErr
		}
		if err := s.updateEntryTx(ctx, tx, cc.Collection, roleDef, entry, updatedEntry, relations, versioningMode(cc.Collection), &contributionStateUpdate{
			Status:  status,
			ActorID: userID,
			Note:    note,
			Merge:   mergeSummary,
		}); err != nil {
			return Entry{}, err
		}
	} else {
		mergeSummary := (*ContributionMergeSummary)(nil)
		if status == "accepted" {
			mergeSummary = &ContributionMergeSummary{Mode: "full"}
		}
		if err := upsertEntryContributionStateTx(ctx, tx, entry, contributionStateUpdate{
			Status:  status,
			ActorID: userID,
			Note:    note,
			Merge:   mergeSummary,
		}); err != nil {
			return Entry{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return Entry{}, fmt.Errorf("commit contribution state transaction: %w", err)
	}
	updatedEntry, err := s.GetEntry(ctx, userID, spaceSlug, collectionName, entryID, role)
	if err != nil {
		return Entry{}, err
	}
	return updatedEntry, nil
}

func upsertEntryContributionStateTx(ctx context.Context, tx *sql.Tx, entry Entry, update contributionStateUpdate) error {
	status, err := normalizeContributionStateStatus(update.Status)
	if err != nil {
		return err
	}
	decisionNote, err := normalizeContributionDecisionNote(update.Note)
	if err != nil {
		return err
	}

	var currentStatus string
	var currentSubmittedBy string
	var currentSubmittedAt *time.Time
	err = tx.QueryRowContext(ctx, `
SELECT COALESCE(status, ''), COALESCE(submitted_by, ''), submitted_at
FROM entry_contribution_states
WHERE entry_id = $1;
`, entry.ID).Scan(&currentStatus, &currentSubmittedBy, &currentSubmittedAt)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("load existing contribution state: %w", err)
	}
	existingState := !errors.Is(err, sql.ErrNoRows)
	if errors.Is(err, sql.ErrNoRows) {
		currentStatus = ""
		currentSubmittedBy = ""
		currentSubmittedAt = nil
	}

	now := time.Now().UTC()
	submittedBy := currentSubmittedBy
	submittedAt := currentSubmittedAt
	decidedBy := ""
	var decidedAt *time.Time
	switch status {
	case "proposed":
		submittedBy = update.ActorID
		submittedAt = &now
		decisionNote = ""
	case "accepted", "rejected":
		if strings.TrimSpace(submittedBy) == "" {
			submittedBy = entry.CreatedBy
		}
		if submittedAt == nil {
			submittedAt = &entry.CreatedAt
		}
		decidedBy = update.ActorID
		decidedAt = &now
	}

	_, err = tx.ExecContext(ctx, `
INSERT INTO entry_contribution_states (
  entry_id, space_id, collection_id, status, merge_json, submitted_by, submitted_at, decided_by, decided_at, decision_note, updated_at
)
VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7, NULLIF($8, ''), $9, NULLIF($10, ''), $11)
ON CONFLICT (entry_id) DO UPDATE SET
  status = EXCLUDED.status,
  merge_json = EXCLUDED.merge_json,
  submitted_by = EXCLUDED.submitted_by,
  submitted_at = EXCLUDED.submitted_at,
  decided_by = EXCLUDED.decided_by,
  decided_at = EXCLUDED.decided_at,
  decision_note = EXCLUDED.decision_note,
  updated_at = EXCLUDED.updated_at;
`, entry.ID, entry.SpaceID, entry.CollectionID, status, marshalNullableJSON(update.Merge), submittedBy, submittedAt, decidedBy, decidedAt, decisionNote, now)
	if err != nil {
		return fmt.Errorf("upsert contribution state: %w", err)
	}
	if currentStatus != status && (existingState || status != "accepted" || decisionNote != "") {
		if err := insertContributionDecisionTx(ctx, tx, ContributionDecision{
			EntryID:      entry.ID,
			SpaceID:      entry.SpaceID,
			CollectionID: entry.CollectionID,
			ActorUserID:  update.ActorID,
			FromStatus:   currentStatus,
			ToStatus:     status,
			Merge:        update.Merge,
			Note:         decisionNote,
			CreatedAt:    now,
		}); err != nil {
			return err
		}
	}
	return nil
}

func ensureEntryContributionStateTx(ctx context.Context, tx *sql.Tx, collection schema.Collection, entry Entry, role permissions.RoleDefinition) error {
	if contributionMode(collection) == "closed" || role.Capabilities.ManageContributions {
		return nil
	}
	return upsertEntryContributionStateTx(ctx, tx, entry, contributionStateUpdate{Status: "proposed", ActorID: entry.CreatedBy})
}

func resetEntryContributionStateForContentChangeTx(ctx context.Context, tx *sql.Tx, collection schema.Collection, previous, entry Entry, role permissions.RoleDefinition) error {
	if contributionMode(collection) == "closed" || role.Capabilities.ManageContributions {
		return nil
	}
	if !contributionStateResetsForEntryChange(previous, entry) {
		return nil
	}
	return upsertEntryContributionStateTx(ctx, tx, entry, contributionStateUpdate{Status: "proposed", ActorID: entry.UpdatedBy})
}
