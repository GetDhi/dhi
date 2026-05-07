package content

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"dhi/internal/permissions"
)

const (
	ProposalStatusNotSubmitted = "not_submitted"
	ProposalStatusSubmitted    = "submitted"
	ProposalStatusMerged       = "merged"
	ProposalStatusRejected     = "rejected"

	ProposalReviewReady        = "ready"
	ProposalReviewNeedsRebase  = "needs_rebase"
	ProposalReviewHasConflicts = "has_conflicts"
)

type EntryProposal struct {
	ID                  string                  `json:"id"`
	SpaceID             string                  `json:"space_id"`
	CollectionID        string                  `json:"collection_id"`
	Collection          string                  `json:"collection"`
	EntryID             string                  `json:"entry_id"`
	TargetType          string                  `json:"target_type"`
	Title               string                  `json:"title"`
	Note                string                  `json:"note"`
	Status              string                  `json:"status"`
	ProposedStatus      string                  `json:"proposed_status"`
	ProposedLocale      string                  `json:"proposed_locale"`
	ProposedScheduledAt *time.Time              `json:"proposed_scheduled_at,omitempty"`
	ProposedCommentMode string                  `json:"proposed_comment_mode"`
	Data                map[string]any          `json:"data"`
	BaseData            map[string]any          `json:"base_data,omitempty"`
	BaseEntryVersion    int                     `json:"base_entry_version"`
	BaseEntryUpdatedAt  time.Time               `json:"base_entry_updated_at"`
	CurrentEntryVersion int                     `json:"current_entry_version"`
	ReviewState         string                  `json:"review_state"`
	Conflicts           []EntryProposalConflict `json:"conflicts,omitempty"`
	Outdated            bool                    `json:"outdated"`
	CreatedBy           string                  `json:"created_by,omitempty"`
	CreatedByName       string                  `json:"created_by_name,omitempty"`
	SubmittedBy         string                  `json:"submitted_by,omitempty"`
	SubmittedAt         *time.Time              `json:"submitted_at,omitempty"`
	DecidedBy           string                  `json:"decided_by,omitempty"`
	DecidedAt           *time.Time              `json:"decided_at,omitempty"`
	RejectionReason     string                  `json:"rejection_reason,omitempty"`
	MergedEntryVersion  int                     `json:"merged_entry_version,omitempty"`
	CreatedAt           time.Time               `json:"created_at"`
	UpdatedAt           time.Time               `json:"updated_at"`
}

type EntryProposalConflict struct {
	Field   string                       `json:"field"`
	Type    string                       `json:"type"`
	Message string                       `json:"message"`
	Blocks  []EntryProposalBlockConflict `json:"blocks,omitempty"`
}

type EntryProposalBlockConflict struct {
	ID           string `json:"id"`
	Type         string `json:"type"`
	BasePath     string `json:"base_path,omitempty"`
	MainPath     string `json:"main_path,omitempty"`
	ProposalPath string `json:"proposal_path,omitempty"`
	Message      string `json:"message"`
}

type EntryProposalEvent struct {
	ID           string    `json:"id"`
	ProposalID   string    `json:"proposal_id"`
	EntryID      string    `json:"entry_id"`
	SpaceID      string    `json:"space_id"`
	CollectionID string    `json:"collection_id"`
	ActorUserID  string    `json:"actor_user_id,omitempty"`
	ActorName    string    `json:"actor_name,omitempty"`
	FromStatus   string    `json:"from_status,omitempty"`
	ToStatus     string    `json:"to_status"`
	Note         string    `json:"note,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

type ListEntryProposalsInput struct {
	EntryID string
	Status  string
}

type CreateEntryProposalInput struct {
	Title       string         `json:"title"`
	Note        string         `json:"note"`
	Data        map[string]any `json:"data"`
	Status      string         `json:"status"`
	Locale      string         `json:"locale"`
	ScheduledAt *time.Time     `json:"scheduled_at,omitempty"`
	CommentMode string         `json:"comment_mode"`
}

type UpdateEntryProposalInput struct {
	Title       *string        `json:"title"`
	Note        *string        `json:"note"`
	Data        map[string]any `json:"data"`
	Status      *string        `json:"status"`
	Locale      *string        `json:"locale"`
	ScheduledAt *time.Time     `json:"scheduled_at,omitempty"`
	CommentMode *string        `json:"comment_mode"`
}

type RejectEntryProposalInput struct {
	Reason string `json:"reason"`
}

type ResolveEntryProposalConflictInput struct {
	Resolutions []EntryProposalConflictResolution `json:"resolutions"`
}

type EntryProposalConflictResolution struct {
	Field  string `json:"field"`
	Choice string `json:"choice"`
	Value  any    `json:"value,omitempty"`
}

type ProposalOutdatedError struct {
	BaseEntryVersion    int    `json:"base_entry_version"`
	CurrentEntryVersion int    `json:"current_entry_version"`
	ReviewState         string `json:"review_state"`
}

func (e *ProposalOutdatedError) Error() string {
	return "proposal is outdated"
}

func (e *ProposalOutdatedError) Is(target error) bool {
	return target == ErrConflict
}

func (s *Service) ListEntryProposals(ctx context.Context, userID, spaceSlug, collectionName string, input ListEntryProposalsInput, role string) ([]EntryProposal, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return nil, err
	}
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	if !s.collectionActionAllowed(roleDef, cc.Collection.Name, "read") {
		return nil, ErrForbidden
	}
	if strings.TrimSpace(cc.Collection.Settings.Editor.ProposalMode) == "disabled" {
		return []EntryProposal{}, nil
	}

	conditions := []string{"p.space_id = $1", "p.collection_id = $2"}
	args := []any{cc.Space.ID, cc.Collection.ID}
	if entryID := strings.TrimSpace(input.EntryID); entryID != "" {
		args = append(args, entryID)
		conditions = append(conditions, fmt.Sprintf("p.entry_id = $%d", len(args)))
	}
	if status := normalizeProposalStatus(input.Status); status != "" {
		args = append(args, status)
		conditions = append(conditions, fmt.Sprintf("p.status = $%d", len(args)))
	}
	if !roleDef.Capabilities.ReviewProposals {
		args = append(args, userID)
		conditions = append(conditions, fmt.Sprintf("p.created_by = $%d", len(args)))
	}

	rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`
SELECT p.id, p.space_id, p.collection_id, COALESCE(p.entry_id, ''), p.target_type, p.title, p.note, p.status,
       p.proposed_status, p.proposed_locale, p.proposed_scheduled_at, p.proposed_comment_mode,
       p.data, p.base_data, p.base_entry_version, p.base_entry_updated_at,
       COALESCE(e.current_version, 0), p.review_state, p.conflicts, COALESCE(e.data, '{}'::jsonb),
       COALESCE(p.created_by, ''), COALESCE(created_user.name, ''), COALESCE(p.submitted_by, ''), p.submitted_at,
       COALESCE(p.decided_by, ''), p.decided_at, COALESCE(p.rejection_reason, ''),
       COALESCE(p.merged_entry_version, 0), p.created_at, p.updated_at
FROM entry_proposals p
LEFT JOIN entries e ON e.id = p.entry_id
LEFT JOIN users created_user ON created_user.id = p.created_by
WHERE %s
ORDER BY p.updated_at DESC;
`, strings.Join(conditions, " AND ")), args...)
	if err != nil {
		return nil, fmt.Errorf("list entry proposals: %w", err)
	}
	defer rows.Close()

	proposals := []EntryProposal{}
	for rows.Next() {
		proposal, currentData, err := scanEntryProposalWithCurrentData(rows, cc.Collection.Name)
		if err != nil {
			return nil, err
		}
		proposal = proposal.withReviewState(currentData)
		proposal.Data = filterVersionDataForRole(cc, proposal.Data, roleDef)
		proposal.BaseData = filterVersionDataForRole(cc, proposal.BaseData, roleDef)
		proposals = append(proposals, proposal)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate entry proposals: %w", err)
	}
	return proposals, nil
}

func (s *Service) GetEntryProposal(ctx context.Context, userID, spaceSlug, collectionName, entryID, proposalID, role string) (EntryProposal, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return EntryProposal{}, err
	}
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	if !s.collectionActionAllowed(roleDef, cc.Collection.Name, "read") {
		return EntryProposal{}, ErrForbidden
	}
	if strings.TrimSpace(cc.Collection.Settings.Editor.ProposalMode) == "disabled" {
		return EntryProposal{}, ErrForbidden
	}
	proposal, err := s.loadEntryProposal(ctx, cc.Collection.Name, cc.Space.ID, cc.Collection.ID, entryID, proposalID)
	if err != nil {
		return EntryProposal{}, err
	}
	if proposal.CreatedBy != userID && !roleDef.Capabilities.ReviewProposals {
		return EntryProposal{}, ErrForbidden
	}
	proposal.Data = filterVersionDataForRole(cc, proposal.Data, roleDef)
	proposal.BaseData = filterVersionDataForRole(cc, proposal.BaseData, roleDef)
	return proposal, nil
}

func (s *Service) CreateEntryProposal(ctx context.Context, userID, spaceSlug, collectionName, entryID string, input CreateEntryProposalInput, role string) (EntryProposal, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return EntryProposal{}, err
	}
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	if err := requireProposalMode(cc.Collection.Settings.Editor.ProposalMode); err != nil {
		return EntryProposal{}, err
	}
	if !roleDef.Capabilities.CreateProposals || !s.collectionActionAllowed(roleDef, cc.Collection.Name, "read") {
		return EntryProposal{}, ErrForbidden
	}
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return EntryProposal{}, fmt.Errorf("%w: proposal title is required", ErrInvalid)
	}
	entryID = strings.TrimSpace(entryID)
	targetType := "new_entry"
	var entry Entry
	data := input.Data
	baseData := map[string]any{}
	baseVersion := 0
	baseUpdatedAt := time.Now().UTC()
	currentVersion := 0
	proposedStatus := "draft"
	proposedLocale := strings.TrimSpace(input.Locale)
	var proposedScheduledAt *time.Time
	proposedCommentMode := "inherit"
	if entryID != "" {
		targetType = "existing_entry"
		entry, err = s.GetEntry(ctx, userID, spaceSlug, collectionName, entryID, "")
		if err != nil {
			return EntryProposal{}, err
		}
		if data == nil {
			data = copyMap(entry.Data)
		}
		proposedStatus = entry.Status
		proposedLocale = entry.Locale
		proposedScheduledAt = entry.ScheduledAt
		proposedCommentMode = entry.CommentMode
		baseData = copyMap(entry.Data)
		baseVersion = entry.CurrentVersion
		baseUpdatedAt = entry.UpdatedAt
		currentVersion = entry.CurrentVersion
	} else {
		if data == nil {
			data = map[string]any{}
		}
		if strings.TrimSpace(input.CommentMode) != "" {
			proposedCommentMode = strings.TrimSpace(input.CommentMode)
		}
	}
	validationRole := roleDef
	if targetType == "new_entry" {
		validationRole.CollectionScopes = nil
	}
	validatedData, _, _, locale, status, scheduledAt, err := s.validateEntryData(ctx, cc, data, proposedLocale, proposedStatus, proposedScheduledAt, validationRole, entry.ID)
	if err != nil {
		return EntryProposal{}, err
	}
	commentMode, err := normalizeEntryCommentMode(proposedCommentMode)
	if err != nil {
		return EntryProposal{}, err
	}

	proposalID, err := randomID("prp")
	if err != nil {
		return EntryProposal{}, err
	}
	now := time.Now().UTC()
	if targetType == "new_entry" {
		baseUpdatedAt = now
	}
	proposal := EntryProposal{
		ID:                  proposalID,
		SpaceID:             cc.Space.ID,
		CollectionID:        cc.Collection.ID,
		Collection:          cc.Collection.Name,
		EntryID:             entryID,
		TargetType:          targetType,
		Title:               title,
		Note:                strings.TrimSpace(input.Note),
		Status:              ProposalStatusNotSubmitted,
		ProposedStatus:      status,
		ProposedLocale:      locale,
		ProposedScheduledAt: scheduledAt,
		ProposedCommentMode: commentMode,
		Data:                validatedData,
		BaseData:            baseData,
		BaseEntryVersion:    baseVersion,
		BaseEntryUpdatedAt:  baseUpdatedAt,
		CurrentEntryVersion: currentVersion,
		CreatedBy:           userID,
		CreatedAt:           now,
		UpdatedAt:           now,
	}
	if err := s.insertEntryProposal(ctx, proposal); err != nil {
		return EntryProposal{}, err
	}
	return proposal, nil
}

func (s *Service) UpdateEntryProposal(ctx context.Context, userID, spaceSlug, collectionName, entryID, proposalID string, input UpdateEntryProposalInput, role string) (EntryProposal, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return EntryProposal{}, err
	}
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	if err := requireProposalMode(cc.Collection.Settings.Editor.ProposalMode); err != nil {
		return EntryProposal{}, err
	}
	if !roleDef.Capabilities.CreateProposals || !s.collectionActionAllowed(roleDef, cc.Collection.Name, "read") {
		return EntryProposal{}, ErrForbidden
	}
	proposal, err := s.loadEntryProposal(ctx, cc.Collection.Name, cc.Space.ID, cc.Collection.ID, entryID, proposalID)
	if err != nil {
		return EntryProposal{}, err
	}
	if proposal.CreatedBy != userID {
		return EntryProposal{}, ErrForbidden
	}
	if proposal.Status != ProposalStatusNotSubmitted {
		return EntryProposal{}, fmt.Errorf("%w: only not_submitted proposals can be edited", ErrConflict)
	}
	var entry Entry
	if strings.TrimSpace(proposal.EntryID) != "" {
		entry, err = s.GetEntry(ctx, userID, spaceSlug, collectionName, proposal.EntryID, "")
		if err != nil {
			return EntryProposal{}, err
		}
	}

	if input.Title != nil {
		title := strings.TrimSpace(*input.Title)
		if title == "" {
			return EntryProposal{}, fmt.Errorf("%w: proposal title is required", ErrInvalid)
		}
		proposal.Title = title
	}
	if input.Note != nil {
		proposal.Note = strings.TrimSpace(*input.Note)
	}
	if input.Data != nil {
		nextLocale := proposal.ProposedLocale
		nextStatus := proposal.ProposedStatus
		nextScheduledAt := proposal.ProposedScheduledAt
		if strings.TrimSpace(proposal.EntryID) != "" {
			nextLocale = entry.Locale
			nextStatus = entry.Status
			nextScheduledAt = entry.ScheduledAt
		} else {
			nextStatus = "draft"
			nextScheduledAt = nil
		}
		validationRole := roleDef
		if strings.TrimSpace(proposal.EntryID) == "" {
			validationRole.CollectionScopes = nil
		}
		validatedData, _, _, locale, status, scheduledAt, err := s.validateEntryData(ctx, cc, input.Data, nextLocale, nextStatus, nextScheduledAt, validationRole, entry.ID)
		if err != nil {
			return EntryProposal{}, err
		}
		proposal.Data = validatedData
		if strings.TrimSpace(proposal.EntryID) == "" {
			proposal.ProposedLocale = locale
			proposal.ProposedStatus = status
			proposal.ProposedScheduledAt = scheduledAt
		}
	}
	if strings.TrimSpace(proposal.EntryID) == "" {
		if input.Locale != nil {
			nextLocale := proposal.ProposedLocale
			if input.Locale != nil {
				nextLocale = strings.TrimSpace(*input.Locale)
			}
			validationRole := roleDef
			validationRole.CollectionScopes = nil
			validatedData, _, _, locale, status, scheduledAt, err := s.validateEntryData(ctx, cc, proposal.Data, nextLocale, "draft", nil, validationRole, "")
			if err != nil {
				return EntryProposal{}, err
			}
			proposal.Data = validatedData
			proposal.ProposedLocale = locale
			proposal.ProposedStatus = status
			proposal.ProposedScheduledAt = scheduledAt
		}
		if input.CommentMode != nil {
			commentMode, err := normalizeEntryCommentMode(*input.CommentMode)
			if err != nil {
				return EntryProposal{}, err
			}
			proposal.ProposedCommentMode = commentMode
		}
	}
	proposal.UpdatedAt = time.Now().UTC()
	if err := s.updateEntryProposal(ctx, proposal); err != nil {
		return EntryProposal{}, err
	}
	return proposal, nil
}

func (s *Service) SubmitEntryProposal(ctx context.Context, userID, spaceSlug, collectionName, entryID, proposalID, role string) (EntryProposal, error) {
	return s.transitionEntryProposal(ctx, userID, spaceSlug, collectionName, entryID, proposalID, role, ProposalStatusNotSubmitted, ProposalStatusSubmitted, "", func(role permissions.RoleDefinition, proposal EntryProposal) bool {
		return role.Capabilities.SubmitProposals && proposal.CreatedBy == userID
	})
}

func (s *Service) RejectEntryProposal(ctx context.Context, userID, spaceSlug, collectionName, entryID, proposalID string, input RejectEntryProposalInput, role string) (EntryProposal, error) {
	return s.transitionEntryProposal(ctx, userID, spaceSlug, collectionName, entryID, proposalID, role, ProposalStatusSubmitted, ProposalStatusRejected, strings.TrimSpace(input.Reason), func(role permissions.RoleDefinition, proposal EntryProposal) bool {
		return role.Capabilities.RejectProposals
	})
}

func (s *Service) ReopenEntryProposal(ctx context.Context, userID, spaceSlug, collectionName, entryID, proposalID, role string) (EntryProposal, error) {
	return s.transitionEntryProposal(ctx, userID, spaceSlug, collectionName, entryID, proposalID, role, ProposalStatusRejected, ProposalStatusNotSubmitted, "", func(role permissions.RoleDefinition, proposal EntryProposal) bool {
		return role.Capabilities.CreateProposals && proposal.CreatedBy == userID
	})
}

func (s *Service) RebaseEntryProposal(ctx context.Context, userID, spaceSlug, collectionName, entryID, proposalID, role string) (EntryProposal, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return EntryProposal{}, err
	}
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	if err := requireProposalMode(cc.Collection.Settings.Editor.ProposalMode); err != nil {
		return EntryProposal{}, err
	}
	if !roleDef.Capabilities.MergeProposals || !roleDef.Capabilities.ManageEntries || !s.collectionActionAllowed(roleDef, cc.Collection.Name, "update") {
		return EntryProposal{}, ErrForbidden
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return EntryProposal{}, fmt.Errorf("begin proposal rebase: %w", err)
	}
	defer tx.Rollback()

	entry, err := s.loadEntryForUpdateTx(ctx, tx, cc.Collection.Name, cc.Space.ID, cc.Collection.ID, entryID)
	if err != nil {
		return EntryProposal{}, err
	}
	proposal, err := s.loadEntryProposalForUpdateTx(ctx, tx, cc.Collection.Name, cc.Space.ID, cc.Collection.ID, entryID, proposalID)
	if err != nil {
		return EntryProposal{}, err
	}
	if proposal.Status != ProposalStatusSubmitted {
		return EntryProposal{}, fmt.Errorf("%w: only submitted proposals can be rebased", ErrConflict)
	}
	proposal = proposal.withReviewState(entry.Data)
	switch proposal.ReviewState {
	case ProposalReviewReady:
		return proposal, nil
	case ProposalReviewHasConflicts:
		if err := s.persistProposalReviewStateTx(ctx, tx, proposal); err != nil {
			return EntryProposal{}, err
		}
		if err := tx.Commit(); err != nil {
			return EntryProposal{}, fmt.Errorf("commit proposal conflict state: %w", err)
		}
		return proposal, nil
	}

	rebasedData := rebaseProposalData(proposal.BaseData, entry.Data, proposal.Data)
	validatedData, _, _, _, _, _, err := s.validateEntryData(ctx, cc, rebasedData, entry.Locale, entry.Status, entry.ScheduledAt, roleDef, entry.ID)
	if err != nil {
		return EntryProposal{}, err
	}
	proposal.Data = validatedData
	proposal.BaseData = copyMap(entry.Data)
	proposal.BaseEntryVersion = entry.CurrentVersion
	proposal.BaseEntryUpdatedAt = entry.UpdatedAt
	proposal.CurrentEntryVersion = entry.CurrentVersion
	proposal.ReviewState = ProposalReviewReady
	proposal.Conflicts = nil
	proposal.UpdatedAt = time.Now().UTC()
	if err := s.updateEntryProposalRebaseTx(ctx, tx, proposal); err != nil {
		return EntryProposal{}, err
	}
	if err := tx.Commit(); err != nil {
		return EntryProposal{}, fmt.Errorf("commit proposal rebase: %w", err)
	}
	return proposal, nil
}

func (s *Service) ResolveEntryProposalConflicts(ctx context.Context, userID, spaceSlug, collectionName, entryID, proposalID string, input ResolveEntryProposalConflictInput, role string) (EntryProposal, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return EntryProposal{}, err
	}
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	if err := requireProposalMode(cc.Collection.Settings.Editor.ProposalMode); err != nil {
		return EntryProposal{}, err
	}
	if !roleDef.Capabilities.MergeProposals || !roleDef.Capabilities.ManageEntries || !s.collectionActionAllowed(roleDef, cc.Collection.Name, "update") {
		return EntryProposal{}, ErrForbidden
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return EntryProposal{}, fmt.Errorf("begin proposal conflict resolution: %w", err)
	}
	defer tx.Rollback()

	entry, err := s.loadEntryForUpdateTx(ctx, tx, cc.Collection.Name, cc.Space.ID, cc.Collection.ID, entryID)
	if err != nil {
		return EntryProposal{}, err
	}
	proposal, err := s.loadEntryProposalForUpdateTx(ctx, tx, cc.Collection.Name, cc.Space.ID, cc.Collection.ID, entryID, proposalID)
	if err != nil {
		return EntryProposal{}, err
	}
	if proposal.Status != ProposalStatusSubmitted {
		return EntryProposal{}, fmt.Errorf("%w: only submitted proposals can be resolved", ErrConflict)
	}
	proposal = proposal.withReviewState(entry.Data)
	if proposal.ReviewState != ProposalReviewHasConflicts {
		return proposal, nil
	}

	resolved := copyMap(proposal.Data)
	for _, resolution := range input.Resolutions {
		field := strings.TrimSpace(resolution.Field)
		if field == "" {
			continue
		}
		switch strings.TrimSpace(strings.ToLower(resolution.Choice)) {
		case "current", "current_main":
			if value, ok := entry.Data[field]; ok {
				resolved[field] = value
			} else {
				delete(resolved, field)
			}
		case "proposal":
			if value, ok := proposal.Data[field]; ok {
				resolved[field] = value
			} else {
				delete(resolved, field)
			}
		case "custom", "final":
			if resolution.Value == nil {
				delete(resolved, field)
			} else {
				resolved[field] = resolution.Value
			}
		default:
			return EntryProposal{}, fmt.Errorf("%w: unsupported conflict resolution %s", ErrInvalid, resolution.Choice)
		}
	}

	validatedData, _, _, _, _, _, err := s.validateEntryData(ctx, cc, resolved, entry.Locale, entry.Status, entry.ScheduledAt, roleDef, entry.ID)
	if err != nil {
		return EntryProposal{}, err
	}
	proposal.Data = validatedData
	proposal.BaseData = copyMap(entry.Data)
	proposal.BaseEntryVersion = entry.CurrentVersion
	proposal.BaseEntryUpdatedAt = entry.UpdatedAt
	proposal.CurrentEntryVersion = entry.CurrentVersion
	proposal.ReviewState = ProposalReviewReady
	proposal.Conflicts = nil
	proposal.UpdatedAt = time.Now().UTC()
	if err := s.updateEntryProposalRebaseTx(ctx, tx, proposal); err != nil {
		return EntryProposal{}, err
	}
	if err := tx.Commit(); err != nil {
		return EntryProposal{}, fmt.Errorf("commit proposal conflict resolution: %w", err)
	}
	return proposal, nil
}

func (s *Service) MergeEntryProposal(ctx context.Context, userID, spaceSlug, collectionName, entryID, proposalID, role string) (EntryProposal, Entry, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return EntryProposal{}, Entry{}, err
	}
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	if err := requireProposalMode(cc.Collection.Settings.Editor.ProposalMode); err != nil {
		return EntryProposal{}, Entry{}, err
	}
	if !roleDef.Capabilities.MergeProposals || !roleDef.Capabilities.ManageEntries || !s.collectionActionAllowed(roleDef, cc.Collection.Name, "update") {
		return EntryProposal{}, Entry{}, ErrForbidden
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return EntryProposal{}, Entry{}, fmt.Errorf("begin proposal merge: %w", err)
	}
	defer tx.Rollback()

	proposal, err := s.loadEntryProposalForUpdateTx(ctx, tx, cc.Collection.Name, cc.Space.ID, cc.Collection.ID, entryID, proposalID)
	if err != nil {
		return EntryProposal{}, Entry{}, err
	}
	if proposal.Status != ProposalStatusSubmitted {
		return EntryProposal{}, Entry{}, fmt.Errorf("%w: only submitted proposals can be merged", ErrConflict)
	}
	if proposal.TargetType == "new_entry" || strings.TrimSpace(proposal.EntryID) == "" {
		validatedData, relations, slug, locale, status, scheduledAt, err := s.validateEntryData(ctx, cc, proposal.Data, proposal.ProposedLocale, "draft", nil, roleDef, "")
		if err != nil {
			return EntryProposal{}, Entry{}, err
		}
		translationKey, err := randomID("trk")
		if err != nil {
			return EntryProposal{}, Entry{}, err
		}
		if err := s.requireTranslationCompletionState(ctx, cc, "", translationKey, locale, status); err != nil {
			return EntryProposal{}, Entry{}, err
		}
		sourceLocale, err := s.translationGroupSourceLocale(ctx, tx, cc, translationKey, locale)
		if err != nil {
			return EntryProposal{}, Entry{}, err
		}
		baseEntry, err := s.resolveBaseEntry(ctx, tx, cc, Entry{TranslationKey: translationKey, Locale: locale}, sourceLocale)
		if err != nil {
			return EntryProposal{}, Entry{}, err
		}
		validatedData, err = s.applyLocalizationRules(ctx, tx, cc, Entry{
			TranslationKey: translationKey,
			Locale:         locale,
		}, baseEntry, validatedData, sourceLocale)
		if err != nil {
			return EntryProposal{}, Entry{}, err
		}
		entryID, err := randomID("ent")
		if err != nil {
			return EntryProposal{}, Entry{}, err
		}
		now := time.Now().UTC()
		commentMode, err := normalizeEntryCommentMode(proposal.ProposedCommentMode)
		if err != nil {
			return EntryProposal{}, Entry{}, err
		}
		entry := Entry{
			ID:             entryID,
			SpaceID:        cc.Space.ID,
			CollectionID:   cc.Collection.ID,
			Collection:     cc.Collection.Name,
			TranslationKey: translationKey,
			Data:           validatedData,
			Status:         status,
			Locale:         locale,
			Slug:           slug,
			CreatedBy:      userID,
			UpdatedBy:      userID,
			CurrentVersion: 1,
			CommentMode:    commentMode,
			ScheduledAt:    scheduledAt,
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		if status == "published" {
			entry.PublishedAt = &now
		}
		if err := s.persistEntryTx(ctx, tx, entry, relations, versioningMode(cc.Collection)); err != nil {
			return EntryProposal{}, Entry{}, err
		}
		if err := s.ensureEntryTranslationGroup(ctx, tx, cc, translationKey, sourceLocale, entry.ID, now); err != nil {
			return EntryProposal{}, Entry{}, err
		}
		if err := s.updateTranslationGroupSourceForEntry(ctx, tx, cc, entry, now); err != nil {
			return EntryProposal{}, Entry{}, err
		}
		proposal.EntryID = entry.ID
		if err := s.transitionEntryProposalTx(ctx, tx, proposal, userID, ProposalStatusMerged, "", entry.CurrentVersion); err != nil {
			return EntryProposal{}, Entry{}, err
		}
		if err := tx.Commit(); err != nil {
			return EntryProposal{}, Entry{}, fmt.Errorf("commit new entry proposal merge: %w", err)
		}
		proposal.Status = ProposalStatusMerged
		proposal.DecidedBy = userID
		proposal.DecidedAt = &entry.UpdatedAt
		proposal.MergedEntryVersion = entry.CurrentVersion
		proposal.UpdatedAt = entry.UpdatedAt
		proposal.CurrentEntryVersion = entry.CurrentVersion
		entry, err = s.decorateEntryLocalization(ctx, cc, entry)
		if err != nil {
			return EntryProposal{}, Entry{}, err
		}
		entryBatch := []Entry{entry}
		if err := s.attachEntryStateBundle(ctx, userID, cc.Collection, entryBatch); err != nil {
			return EntryProposal{}, Entry{}, err
		}
		entry = entryBatch[0]
		return proposal, s.filterEntryForRole(cc, entry, roleDef), nil
	}
	entry, err := s.loadEntryForUpdateTx(ctx, tx, cc.Collection.Name, cc.Space.ID, cc.Collection.ID, entryID)
	if err != nil {
		return EntryProposal{}, Entry{}, err
	}
	proposal = proposal.withReviewState(entry.Data)
	if proposal.ReviewState != ProposalReviewReady {
		return EntryProposal{}, Entry{}, &ProposalOutdatedError{BaseEntryVersion: proposal.BaseEntryVersion, CurrentEntryVersion: entry.CurrentVersion, ReviewState: proposal.ReviewState}
	}

	validatedData, relations, slug, _, _, _, err := s.validateEntryData(ctx, cc, proposal.Data, entry.Locale, entry.Status, entry.ScheduledAt, roleDef, entry.ID)
	if err != nil {
		return EntryProposal{}, Entry{}, err
	}
	if err := s.requireTranslationCompletionState(ctx, cc, entry.ID, entry.TranslationKey, entry.Locale, entry.Status); err != nil {
		return EntryProposal{}, Entry{}, err
	}
	sourceLocale, err := s.translationGroupSourceLocale(ctx, tx, cc, entry.TranslationKey, entry.Locale)
	if err != nil {
		return EntryProposal{}, Entry{}, err
	}
	baseEntry, err := s.resolveBaseEntry(ctx, tx, cc, entry, sourceLocale)
	if err != nil {
		return EntryProposal{}, Entry{}, err
	}
	validatedData, err = s.applyLocalizationRules(ctx, tx, cc, entry, baseEntry, validatedData, sourceLocale)
	if err != nil {
		return EntryProposal{}, Entry{}, err
	}
	previous := entry
	entry.Data = validatedData
	entry.Slug = slug
	entry.UpdatedBy = userID
	entry.UpdatedAt = time.Now().UTC()
	entry.CurrentVersion++

	if err := s.updateEntryTx(ctx, tx, previous, entry, relations, versioningMode(cc.Collection)); err != nil {
		return EntryProposal{}, Entry{}, err
	}
	if err := s.transitionEntryProposalTx(ctx, tx, proposal, userID, ProposalStatusMerged, "", entry.CurrentVersion); err != nil {
		return EntryProposal{}, Entry{}, err
	}
	if err := tx.Commit(); err != nil {
		return EntryProposal{}, Entry{}, fmt.Errorf("commit proposal merge: %w", err)
	}

	proposal.Status = ProposalStatusMerged
	proposal.DecidedBy = userID
	proposal.DecidedAt = &entry.UpdatedAt
	proposal.MergedEntryVersion = entry.CurrentVersion
	proposal.UpdatedAt = entry.UpdatedAt
	proposal.CurrentEntryVersion = entry.CurrentVersion
	if err := s.syncSharedFieldsAcrossTranslations(ctx, cc, entry); err != nil {
		return EntryProposal{}, Entry{}, err
	}
	entry, err = s.decorateEntryLocalization(ctx, cc, entry)
	if err != nil {
		return EntryProposal{}, Entry{}, err
	}
	entryBatch := []Entry{entry}
	if err := s.attachEntryStateBundle(ctx, userID, cc.Collection, entryBatch); err != nil {
		return EntryProposal{}, Entry{}, err
	}
	entry = entryBatch[0]
	return proposal, s.filterEntryForRole(cc, entry, roleDef), nil
}

func (s *Service) EntryProposalDiff(ctx context.Context, userID, spaceSlug, collectionName, entryID, proposalID, role string) (EntryDiff, error) {
	proposal, err := s.GetEntryProposal(ctx, userID, spaceSlug, collectionName, entryID, proposalID, role)
	if err != nil {
		return EntryDiff{}, err
	}
	if proposal.TargetType == "new_entry" || strings.TrimSpace(proposal.EntryID) == "" {
		return buildEntryDiff(
			EntryVersion{Version: 0, Data: map[string]any{}, Status: "draft", Locale: proposal.ProposedLocale, CommentMode: proposal.ProposedCommentMode, ScheduledAt: nil},
			EntryVersion{Version: 0, Data: proposal.Data, Status: proposal.ProposedStatus, Locale: proposal.ProposedLocale, CommentMode: proposal.ProposedCommentMode, ScheduledAt: proposal.ProposedScheduledAt},
		), nil
	}
	entry, err := s.GetEntry(ctx, userID, spaceSlug, collectionName, entryID, role)
	if err != nil {
		return EntryDiff{}, err
	}
	return buildEntryDiff(
		EntryVersion{Version: entry.CurrentVersion, Data: entry.Data, Status: entry.Status, Locale: entry.Locale, Slug: entry.Slug, CommentMode: entry.CommentMode, ScheduledAt: entry.ScheduledAt, PublishedAt: entry.PublishedAt},
		EntryVersion{Version: 0, Data: proposal.Data, Status: entry.Status, Locale: entry.Locale, Slug: entry.Slug, CommentMode: entry.CommentMode, ScheduledAt: entry.ScheduledAt, PublishedAt: entry.PublishedAt},
	), nil
}

func (s *Service) ListEntryProposalEvents(ctx context.Context, userID, spaceSlug, collectionName, entryID, proposalID, role string) ([]EntryProposalEvent, error) {
	proposal, err := s.GetEntryProposal(ctx, userID, spaceSlug, collectionName, entryID, proposalID, role)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT e.id, e.proposal_id, COALESCE(e.entry_id, ''), e.space_id, e.collection_id, COALESCE(e.actor_user_id, ''), COALESCE(actor_user.name, ''), COALESCE(e.from_status, ''), e.to_status, COALESCE(e.note, ''), e.created_at
FROM entry_proposal_events e
LEFT JOIN users actor_user ON actor_user.id = e.actor_user_id
WHERE e.proposal_id = $1 AND (($2 = '' AND e.entry_id IS NULL) OR e.entry_id = $2) AND e.space_id = $3 AND e.collection_id = $4
ORDER BY e.created_at DESC;
`, proposal.ID, proposal.EntryID, proposal.SpaceID, proposal.CollectionID)
	if err != nil {
		return nil, fmt.Errorf("list proposal events: %w", err)
	}
	defer rows.Close()
	events := []EntryProposalEvent{}
	for rows.Next() {
		event, err := scanEntryProposalEvent(rows)
		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate proposal events: %w", err)
	}
	return events, nil
}

func requireProposalMode(mode string) error {
	switch strings.TrimSpace(strings.ToLower(mode)) {
	case "trusted_only", "open":
		return nil
	default:
		return ErrForbidden
	}
}

func normalizeProposalStatus(status string) string {
	switch strings.TrimSpace(strings.ToLower(status)) {
	case ProposalStatusNotSubmitted, ProposalStatusSubmitted, ProposalStatusMerged, ProposalStatusRejected:
		return strings.TrimSpace(strings.ToLower(status))
	default:
		return ""
	}
}

func (s *Service) transitionEntryProposal(ctx context.Context, userID, spaceSlug, collectionName, entryID, proposalID, role, fromStatus, toStatus, note string, allowed func(permissions.RoleDefinition, EntryProposal) bool) (EntryProposal, error) {
	cc, err := s.loadCollectionContext(ctx, userID, spaceSlug, collectionName)
	if err != nil {
		return EntryProposal{}, err
	}
	roleDef := s.resolveRoleDefinition(ctx, cc.Space.ID, role)
	if err := requireProposalMode(cc.Collection.Settings.Editor.ProposalMode); err != nil {
		return EntryProposal{}, err
	}
	if !s.collectionActionAllowed(roleDef, cc.Collection.Name, "read") {
		return EntryProposal{}, ErrForbidden
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return EntryProposal{}, fmt.Errorf("begin proposal transition: %w", err)
	}
	defer tx.Rollback()

	proposal, err := s.loadEntryProposalForUpdateTx(ctx, tx, cc.Collection.Name, cc.Space.ID, cc.Collection.ID, entryID, proposalID)
	if err != nil {
		return EntryProposal{}, err
	}
	if !allowed(roleDef, proposal) {
		return EntryProposal{}, ErrForbidden
	}
	if proposal.Status != fromStatus {
		return EntryProposal{}, fmt.Errorf("%w: proposal must be %s", ErrConflict, fromStatus)
	}
	if toStatus == ProposalStatusSubmitted && strings.TrimSpace(proposal.Title) == "" {
		return EntryProposal{}, fmt.Errorf("%w: proposal title is required", ErrInvalid)
	}
	if err := s.transitionEntryProposalTx(ctx, tx, proposal, userID, toStatus, note, 0); err != nil {
		return EntryProposal{}, err
	}
	if err := tx.Commit(); err != nil {
		return EntryProposal{}, fmt.Errorf("commit proposal transition: %w", err)
	}
	return s.loadEntryProposal(ctx, cc.Collection.Name, cc.Space.ID, cc.Collection.ID, entryID, proposalID)
}

func (s *Service) insertEntryProposal(ctx context.Context, proposal EntryProposal) error {
	dataJSON, err := json.Marshal(proposal.Data)
	if err != nil {
		return fmt.Errorf("marshal proposal data: %w", err)
	}
	baseDataJSON, err := json.Marshal(proposal.BaseData)
	if err != nil {
		return fmt.Errorf("marshal proposal base data: %w", err)
	}
	conflictsJSON, err := json.Marshal(proposal.Conflicts)
	if err != nil {
		return fmt.Errorf("marshal proposal conflicts: %w", err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin insert entry proposal: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
INSERT INTO entry_proposals (id, space_id, collection_id, entry_id, target_type, title, note, status, proposed_status, proposed_locale, proposed_scheduled_at, proposed_comment_mode, data, base_data, base_entry_version, base_entry_updated_at, review_state, conflicts, created_by, created_at, updated_at)
VALUES ($1, $2, $3, NULLIF($4, ''), $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, NULLIF($19, ''), $20, $21);
`, proposal.ID, proposal.SpaceID, proposal.CollectionID, proposal.EntryID, proposal.TargetType, proposal.Title, proposal.Note, proposal.Status, proposal.ProposedStatus, proposal.ProposedLocale, proposal.ProposedScheduledAt, proposal.ProposedCommentMode, dataJSON, baseDataJSON, proposal.BaseEntryVersion, proposal.BaseEntryUpdatedAt, normalizeProposalReviewState(proposal.ReviewState), conflictsJSON, proposal.CreatedBy, proposal.CreatedAt, proposal.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert entry proposal: %w", err)
	}
	eventID, err := randomID("pev")
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
INSERT INTO entry_proposal_events (id, proposal_id, entry_id, space_id, collection_id, actor_user_id, from_status, to_status, note, created_at)
VALUES ($1, $2, NULLIF($3, ''), $4, $5, NULLIF($6, ''), NULL, $7, '', $8);
`, eventID, proposal.ID, proposal.EntryID, proposal.SpaceID, proposal.CollectionID, proposal.CreatedBy, proposal.Status, proposal.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert proposal creation event: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit insert entry proposal: %w", err)
	}
	return nil
}

func (s *Service) updateEntryProposal(ctx context.Context, proposal EntryProposal) error {
	dataJSON, err := json.Marshal(proposal.Data)
	if err != nil {
		return fmt.Errorf("marshal proposal data: %w", err)
	}
	conflictsJSON, err := json.Marshal(proposal.Conflicts)
	if err != nil {
		return fmt.Errorf("marshal proposal conflicts: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `
UPDATE entry_proposals
SET title = $2, note = $3, data = $4, review_state = $5, conflicts = $6,
    proposed_status = $7, proposed_locale = $8, proposed_scheduled_at = $9, proposed_comment_mode = $10,
    updated_at = $11
WHERE id = $1;
`, proposal.ID, proposal.Title, proposal.Note, dataJSON, normalizeProposalReviewState(proposal.ReviewState), conflictsJSON, proposal.ProposedStatus, proposal.ProposedLocale, proposal.ProposedScheduledAt, proposal.ProposedCommentMode, proposal.UpdatedAt)
	if err != nil {
		return fmt.Errorf("update entry proposal: %w", err)
	}
	return nil
}

func (s *Service) persistProposalReviewStateTx(ctx context.Context, tx *sql.Tx, proposal EntryProposal) error {
	conflictsJSON, err := json.Marshal(proposal.Conflicts)
	if err != nil {
		return fmt.Errorf("marshal proposal conflicts: %w", err)
	}
	_, err = tx.ExecContext(ctx, `
UPDATE entry_proposals
SET review_state = $2, conflicts = $3, updated_at = $4
WHERE id = $1;
`, proposal.ID, normalizeProposalReviewState(proposal.ReviewState), conflictsJSON, time.Now().UTC())
	if err != nil {
		return fmt.Errorf("update proposal review state: %w", err)
	}
	return nil
}

func (s *Service) updateEntryProposalRebaseTx(ctx context.Context, tx *sql.Tx, proposal EntryProposal) error {
	dataJSON, err := json.Marshal(proposal.Data)
	if err != nil {
		return fmt.Errorf("marshal proposal data: %w", err)
	}
	baseDataJSON, err := json.Marshal(proposal.BaseData)
	if err != nil {
		return fmt.Errorf("marshal proposal base data: %w", err)
	}
	conflictsJSON, err := json.Marshal(proposal.Conflicts)
	if err != nil {
		return fmt.Errorf("marshal proposal conflicts: %w", err)
	}
	_, err = tx.ExecContext(ctx, `
UPDATE entry_proposals
SET data = $2, base_data = $3, base_entry_version = $4, base_entry_updated_at = $5,
    review_state = $6, conflicts = $7, base_data_pruned_at = NULL, updated_at = $8
WHERE id = $1;
`, proposal.ID, dataJSON, baseDataJSON, proposal.BaseEntryVersion, proposal.BaseEntryUpdatedAt, normalizeProposalReviewState(proposal.ReviewState), conflictsJSON, proposal.UpdatedAt)
	if err != nil {
		return fmt.Errorf("update rebased proposal: %w", err)
	}
	return nil
}

func (s *Service) transitionEntryProposalTx(ctx context.Context, tx *sql.Tx, proposal EntryProposal, actorID, toStatus, note string, mergedEntryVersion int) error {
	now := time.Now().UTC()
	eventID, err := randomID("pev")
	if err != nil {
		return err
	}
	switch toStatus {
	case ProposalStatusSubmitted:
		_, err = tx.ExecContext(ctx, `
UPDATE entry_proposals
SET status = $2, submitted_by = NULLIF($3, ''), submitted_at = $4, decided_by = NULL, decided_at = NULL, rejection_reason = '', updated_at = $4
WHERE id = $1;
`, proposal.ID, toStatus, actorID, now)
	case ProposalStatusRejected:
		_, err = tx.ExecContext(ctx, `
UPDATE entry_proposals
SET status = $2, decided_by = NULLIF($3, ''), decided_at = $4, rejection_reason = $5, updated_at = $4
WHERE id = $1;
`, proposal.ID, toStatus, actorID, now, strings.TrimSpace(note))
	case ProposalStatusMerged:
		_, err = tx.ExecContext(ctx, `
UPDATE entry_proposals
SET status = $2, decided_by = NULLIF($3, ''), decided_at = $4, merged_entry_version = $5, entry_id = COALESCE(NULLIF($6, ''), entry_id), updated_at = $4
WHERE id = $1;
`, proposal.ID, toStatus, actorID, now, mergedEntryVersion, proposal.EntryID)
	case ProposalStatusNotSubmitted:
		_, err = tx.ExecContext(ctx, `
UPDATE entry_proposals
SET status = $2, submitted_by = NULL, submitted_at = NULL, decided_by = NULL, decided_at = NULL, updated_at = $3
WHERE id = $1;
`, proposal.ID, toStatus, now)
	default:
		return fmt.Errorf("%w: unsupported proposal status %s", ErrInvalid, toStatus)
	}
	if err != nil {
		return fmt.Errorf("update proposal status: %w", err)
	}
	_, err = tx.ExecContext(ctx, `
INSERT INTO entry_proposal_events (id, proposal_id, entry_id, space_id, collection_id, actor_user_id, from_status, to_status, note, created_at)
VALUES ($1, $2, NULLIF($3, ''), $4, $5, NULLIF($6, ''), NULLIF($7, ''), $8, $9, $10);
`, eventID, proposal.ID, proposal.EntryID, proposal.SpaceID, proposal.CollectionID, actorID, proposal.Status, toStatus, strings.TrimSpace(note), now)
	if err != nil {
		return fmt.Errorf("insert proposal event: %w", err)
	}
	return nil
}

func (s *Service) loadEntryProposal(ctx context.Context, collectionName, spaceID, collectionID, entryID, proposalID string) (EntryProposal, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT p.id, p.space_id, p.collection_id, COALESCE(p.entry_id, ''), p.target_type, p.title, p.note, p.status,
       p.proposed_status, p.proposed_locale, p.proposed_scheduled_at, p.proposed_comment_mode,
       p.data, p.base_data, p.base_entry_version, p.base_entry_updated_at,
       COALESCE(e.current_version, 0), p.review_state, p.conflicts, COALESCE(e.data, '{}'::jsonb),
       COALESCE(p.created_by, ''), COALESCE(created_user.name, ''), COALESCE(p.submitted_by, ''), p.submitted_at,
       COALESCE(p.decided_by, ''), p.decided_at, COALESCE(p.rejection_reason, ''),
       COALESCE(p.merged_entry_version, 0), p.created_at, p.updated_at
FROM entry_proposals p
LEFT JOIN entries e ON e.id = p.entry_id
LEFT JOIN users created_user ON created_user.id = p.created_by
WHERE p.id = $1 AND (($2 = '' AND p.entry_id IS NULL) OR p.entry_id = $2) AND p.space_id = $3 AND p.collection_id = $4;
`, proposalID, entryID, spaceID, collectionID)
	proposal, currentData, err := scanEntryProposalWithCurrentData(row, collectionName)
	if err != nil {
		return EntryProposal{}, err
	}
	return proposal.withReviewState(currentData), nil
}

func (s *Service) loadEntryProposalForUpdateTx(ctx context.Context, tx *sql.Tx, collectionName, spaceID, collectionID, entryID, proposalID string) (EntryProposal, error) {
	row := tx.QueryRowContext(ctx, `
SELECT p.id, p.space_id, p.collection_id, COALESCE(p.entry_id, ''), p.target_type, p.title, p.note, p.status,
       p.proposed_status, p.proposed_locale, p.proposed_scheduled_at, p.proposed_comment_mode,
       p.data, p.base_data, p.base_entry_version, p.base_entry_updated_at,
       COALESCE(e.current_version, 0), p.review_state, p.conflicts, COALESCE(e.data, '{}'::jsonb),
       COALESCE(p.created_by, ''), COALESCE(created_user.name, ''), COALESCE(p.submitted_by, ''), p.submitted_at,
       COALESCE(p.decided_by, ''), p.decided_at, COALESCE(p.rejection_reason, ''),
       COALESCE(p.merged_entry_version, 0), p.created_at, p.updated_at
FROM entry_proposals p
LEFT JOIN entries e ON e.id = p.entry_id
LEFT JOIN users created_user ON created_user.id = p.created_by
WHERE p.id = $1 AND (($2 = '' AND p.entry_id IS NULL) OR p.entry_id = $2) AND p.space_id = $3 AND p.collection_id = $4
FOR UPDATE OF p;
`, proposalID, entryID, spaceID, collectionID)
	proposal, currentData, err := scanEntryProposalWithCurrentData(row, collectionName)
	if err != nil {
		return EntryProposal{}, err
	}
	return proposal.withReviewState(currentData), nil
}

func (s *Service) loadEntryForUpdateTx(ctx context.Context, tx *sql.Tx, collectionName, spaceID, collectionID, entryID string) (Entry, error) {
	row := tx.QueryRowContext(ctx, `
SELECT id, space_id, collection_id, translation_key, data, status, locale, COALESCE(slug, ''), created_by, updated_by, published_at, created_at, updated_at, current_version, scheduled_at, COALESCE(comment_mode, 'inherit')
FROM entries
WHERE id = $1 AND space_id = $2 AND collection_id = $3
FOR UPDATE;
`, entryID, spaceID, collectionID)
	entry, err := scanEntry(row, collectionName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Entry{}, ErrNotFound
		}
		return Entry{}, err
	}
	return entry, nil
}

func scanEntryProposalWithCurrentData(row rowScanner, collectionName string) (EntryProposal, map[string]any, error) {
	var proposal EntryProposal
	var dataJSON []byte
	var baseDataJSON []byte
	var conflictsJSON []byte
	var currentDataJSON []byte
	if err := row.Scan(
		&proposal.ID,
		&proposal.SpaceID,
		&proposal.CollectionID,
		&proposal.EntryID,
		&proposal.TargetType,
		&proposal.Title,
		&proposal.Note,
		&proposal.Status,
		&proposal.ProposedStatus,
		&proposal.ProposedLocale,
		&proposal.ProposedScheduledAt,
		&proposal.ProposedCommentMode,
		&dataJSON,
		&baseDataJSON,
		&proposal.BaseEntryVersion,
		&proposal.BaseEntryUpdatedAt,
		&proposal.CurrentEntryVersion,
		&proposal.ReviewState,
		&conflictsJSON,
		&currentDataJSON,
		&proposal.CreatedBy,
		&proposal.CreatedByName,
		&proposal.SubmittedBy,
		&proposal.SubmittedAt,
		&proposal.DecidedBy,
		&proposal.DecidedAt,
		&proposal.RejectionReason,
		&proposal.MergedEntryVersion,
		&proposal.CreatedAt,
		&proposal.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return EntryProposal{}, nil, ErrNotFound
		}
		return EntryProposal{}, nil, err
	}
	if len(dataJSON) > 0 {
		if err := json.Unmarshal(dataJSON, &proposal.Data); err != nil {
			return EntryProposal{}, nil, fmt.Errorf("decode proposal data: %w", err)
		}
	}
	if proposal.Data == nil {
		proposal.Data = map[string]any{}
	}
	if len(baseDataJSON) > 0 {
		if err := json.Unmarshal(baseDataJSON, &proposal.BaseData); err != nil {
			return EntryProposal{}, nil, fmt.Errorf("decode proposal base data: %w", err)
		}
	}
	if proposal.BaseData == nil {
		proposal.BaseData = map[string]any{}
	}
	if len(conflictsJSON) > 0 {
		if err := json.Unmarshal(conflictsJSON, &proposal.Conflicts); err != nil {
			return EntryProposal{}, nil, fmt.Errorf("decode proposal conflicts: %w", err)
		}
	}
	currentData := map[string]any{}
	if len(currentDataJSON) > 0 {
		if err := json.Unmarshal(currentDataJSON, &currentData); err != nil {
			return EntryProposal{}, nil, fmt.Errorf("decode proposal current entry data: %w", err)
		}
	}
	proposal.Collection = collectionName
	proposal.TargetType = normalizeProposalTargetType(proposal.TargetType, proposal.EntryID)
	if strings.TrimSpace(proposal.ProposedStatus) == "" {
		proposal.ProposedStatus = "draft"
	}
	if strings.TrimSpace(proposal.ProposedLocale) == "" {
		proposal.ProposedLocale = "en"
	}
	if strings.TrimSpace(proposal.ProposedCommentMode) == "" {
		proposal.ProposedCommentMode = "inherit"
	}
	proposal.ReviewState = normalizeProposalReviewState(proposal.ReviewState)
	proposal.Outdated = proposal.ReviewState != ProposalReviewReady && proposal.Status == ProposalStatusSubmitted
	return proposal, currentData, nil
}

func normalizeProposalTargetType(targetType, entryID string) string {
	switch strings.TrimSpace(strings.ToLower(targetType)) {
	case "new_entry":
		return "new_entry"
	case "existing_entry":
		return "existing_entry"
	default:
		if strings.TrimSpace(entryID) == "" {
			return "new_entry"
		}
		return "existing_entry"
	}
}

func normalizeProposalReviewState(state string) string {
	switch strings.TrimSpace(strings.ToLower(state)) {
	case ProposalReviewNeedsRebase:
		return ProposalReviewNeedsRebase
	case ProposalReviewHasConflicts:
		return ProposalReviewHasConflicts
	default:
		return ProposalReviewReady
	}
}

func (proposal EntryProposal) withReviewState(currentData map[string]any) EntryProposal {
	if proposal.TargetType == "new_entry" || strings.TrimSpace(proposal.EntryID) == "" {
		proposal.ReviewState = ProposalReviewReady
		proposal.Conflicts = nil
		proposal.Outdated = false
		return proposal
	}
	if proposal.Status != ProposalStatusSubmitted {
		proposal.ReviewState = ProposalReviewReady
		proposal.Conflicts = nil
		proposal.Outdated = false
		return proposal
	}
	if proposal.BaseEntryVersion == proposal.CurrentEntryVersion {
		proposal.ReviewState = ProposalReviewReady
		proposal.Conflicts = nil
		proposal.Outdated = false
		return proposal
	}
	state, conflicts := computeProposalReviewState(proposal.BaseData, currentData, proposal.Data)
	proposal.ReviewState = state
	proposal.Conflicts = conflicts
	proposal.Outdated = state != ProposalReviewReady
	return proposal
}

func computeProposalReviewState(base, current, proposal map[string]any) (string, []EntryProposalConflict) {
	conflicts := proposalConflicts(base, current, proposal)
	if len(conflicts) > 0 {
		return ProposalReviewHasConflicts, conflicts
	}
	return ProposalReviewNeedsRebase, nil
}

func proposalConflicts(base, current, proposal map[string]any) []EntryProposalConflict {
	conflicts := []EntryProposalConflict{}
	for _, field := range unionKeys(base, current, proposal) {
		baseValue, baseHas := base[field]
		currentValue, currentHas := current[field]
		proposalValue, proposalHas := proposal[field]
		currentChanged := !sameOptionalValue(baseValue, baseHas, currentValue, currentHas)
		proposalChanged := !sameOptionalValue(baseValue, baseHas, proposalValue, proposalHas)
		if !currentChanged || !proposalChanged {
			continue
		}
		if isDocumentValue(baseValue) || isDocumentValue(currentValue) || isDocumentValue(proposalValue) {
			blockConflicts := documentBlockConflicts(baseValue, currentValue, proposalValue)
			if len(blockConflicts) == 0 {
				continue
			}
			conflicts = append(conflicts, EntryProposalConflict{
				Field:   field,
				Type:    "document",
				Message: "Current main and proposal changed the same document block.",
				Blocks:  blockConflicts,
			})
			continue
		}
		conflicts = append(conflicts, EntryProposalConflict{
			Field:   field,
			Type:    "field",
			Message: "Current main and proposal changed this field.",
		})
	}
	return conflicts
}

func rebaseProposalData(base, current, proposal map[string]any) map[string]any {
	rebased := copyMap(current)
	for _, field := range unionKeys(base, proposal) {
		baseValue, baseHas := base[field]
		proposalValue, proposalHas := proposal[field]
		if sameOptionalValue(baseValue, baseHas, proposalValue, proposalHas) {
			continue
		}
		currentValue, currentHas := current[field]
		currentChanged := !sameOptionalValue(baseValue, baseHas, currentValue, currentHas)
		if currentChanged && (isDocumentValue(baseValue) || isDocumentValue(currentValue) || isDocumentValue(proposalValue)) {
			if merged, ok := mergeDocumentValue(baseValue, currentValue, proposalValue); ok {
				rebased[field] = merged
				continue
			}
		}
		if proposalHas {
			rebased[field] = proposalValue
		} else {
			delete(rebased, field)
		}
	}
	return rebased
}

func unionKeys(maps ...map[string]any) []string {
	seen := map[string]struct{}{}
	keys := []string{}
	for _, valueMap := range maps {
		for key := range valueMap {
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			keys = append(keys, key)
		}
	}
	return keys
}

func sameOptionalValue(left any, leftHas bool, right any, rightHas bool) bool {
	if leftHas != rightHas {
		return false
	}
	if !leftHas && !rightHas {
		return true
	}
	return valuesEqual(left, right)
}

func isDocumentValue(value any) bool {
	node, ok := value.(map[string]any)
	if !ok {
		return false
	}
	return strings.TrimSpace(fmt.Sprint(node["type"])) == "doc"
}

type proposalDocumentBlock struct {
	Key  string
	ID   string
	Type string
	Path string
	Node map[string]any
}

func documentBlockConflicts(baseValue, currentValue, proposalValue any) []EntryProposalBlockConflict {
	baseBlocks := collectDocumentBlocks(baseValue)
	currentBlocks := collectDocumentBlocks(currentValue)
	proposalBlocks := collectDocumentBlocks(proposalValue)
	conflicts := []EntryProposalBlockConflict{}
	for key, baseBlock := range baseBlocks {
		currentBlock, currentHas := currentBlocks[key]
		proposalBlock, proposalHas := proposalBlocks[key]
		currentChanged := !currentHas || !valuesEqual(baseBlock.Node, currentBlock.Node)
		proposalChanged := !proposalHas || !valuesEqual(baseBlock.Node, proposalBlock.Node)
		if currentChanged && proposalChanged {
			conflicts = append(conflicts, EntryProposalBlockConflict{
				ID:           baseBlock.ID,
				Type:         baseBlock.Type,
				BasePath:     baseBlock.Path,
				MainPath:     currentBlock.Path,
				ProposalPath: proposalBlock.Path,
				Message:      "Both current main and proposal changed this block.",
			})
		}
	}
	for key, currentBlock := range currentBlocks {
		if _, existed := baseBlocks[key]; existed {
			continue
		}
		if proposalBlock, ok := proposalBlocks[key]; ok && !valuesEqual(currentBlock.Node, proposalBlock.Node) {
			conflicts = append(conflicts, EntryProposalBlockConflict{
				ID:           currentBlock.ID,
				Type:         currentBlock.Type,
				MainPath:     currentBlock.Path,
				ProposalPath: proposalBlock.Path,
				Message:      "Current main and proposal inserted different blocks with the same identity.",
			})
		}
	}
	return conflicts
}

func collectDocumentBlocks(value any) map[string]proposalDocumentBlock {
	root, ok := value.(map[string]any)
	if !ok {
		return map[string]proposalDocumentBlock{}
	}
	out := map[string]proposalDocumentBlock{}
	var walk func(node map[string]any, path string)
	walk = func(node map[string]any, path string) {
		nodeType := strings.TrimSpace(fmt.Sprint(node["type"]))
		if nodeType != "" && nodeType != "doc" && nodeType != "text" {
			id := nodeIdentity(node)
			key := id
			if key == "" {
				key = path
			}
			out[key] = proposalDocumentBlock{Key: key, ID: id, Type: nodeType, Path: path, Node: node}
		}
		for index, child := range anySlice(node["children"]) {
			childMap, ok := child.(map[string]any)
			if !ok {
				continue
			}
			childPath := fmt.Sprintf("%s/%d", path, index)
			walk(childMap, childPath)
		}
	}
	walk(root, "")
	return out
}

func mergeDocumentValue(baseValue, currentValue, proposalValue any) (any, bool) {
	if len(documentBlockConflicts(baseValue, currentValue, proposalValue)) > 0 {
		return nil, false
	}
	currentDoc, ok := currentValue.(map[string]any)
	if !ok {
		return proposalValue, true
	}
	proposalDoc, ok := proposalValue.(map[string]any)
	if !ok {
		return proposalValue, true
	}
	baseBlocks := collectTopLevelDocumentBlocks(baseValue)
	proposalBlocks := collectTopLevelDocumentBlocks(proposalValue)
	mergedDoc := copyMap(currentDoc)
	currentChildren := anySlice(currentDoc["children"])
	nextChildren := make([]any, 0, len(currentChildren)+len(proposalBlocks))
	usedProposalKeys := map[string]struct{}{}
	for index, child := range currentChildren {
		childMap, ok := child.(map[string]any)
		if !ok {
			nextChildren = append(nextChildren, child)
			continue
		}
		key := nodeIdentity(childMap)
		if key == "" {
			key = fmt.Sprintf("%d", index)
		}
		baseBlock, hadBase := baseBlocks[key]
		proposalBlock, hasProposal := proposalBlocks[key]
		if hadBase && !hasProposal && !valuesEqual(baseBlock.Node, childMap) {
			nextChildren = append(nextChildren, child)
			continue
		}
		if hasProposal && (!hadBase || !valuesEqual(baseBlock.Node, proposalBlock.Node)) {
			nextChildren = append(nextChildren, proposalBlock.Node)
			usedProposalKeys[key] = struct{}{}
			continue
		}
		nextChildren = append(nextChildren, child)
	}
	for key, proposalBlock := range proposalBlocks {
		if _, used := usedProposalKeys[key]; used {
			continue
		}
		if _, hadBase := baseBlocks[key]; !hadBase {
			nextChildren = append(nextChildren, proposalBlock.Node)
		}
	}
	mergedDoc["children"] = nextChildren
	_ = proposalDoc
	return mergedDoc, true
}

func collectTopLevelDocumentBlocks(value any) map[string]proposalDocumentBlock {
	root, ok := value.(map[string]any)
	if !ok {
		return map[string]proposalDocumentBlock{}
	}
	out := map[string]proposalDocumentBlock{}
	for index, child := range anySlice(root["children"]) {
		childMap, ok := child.(map[string]any)
		if !ok {
			continue
		}
		id := nodeIdentity(childMap)
		key := id
		if key == "" {
			key = fmt.Sprintf("%d", index)
		}
		out[key] = proposalDocumentBlock{Key: key, ID: id, Type: strings.TrimSpace(fmt.Sprint(childMap["type"])), Path: fmt.Sprintf("/%d", index), Node: childMap}
	}
	return out
}

func nodeIdentity(node map[string]any) string {
	attrs, ok := node["attrs"].(map[string]any)
	if !ok {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(attrs["id"]))
}

func anySlice(value any) []any {
	switch raw := value.(type) {
	case []any:
		return raw
	default:
		return nil
	}
}

func (s *Service) PruneDecidedProposalBaseSnapshots(ctx context.Context, now time.Time) (int64, error) {
	result, err := s.db.ExecContext(ctx, `
WITH retention_candidates AS (
  SELECT p.id,
         COALESCE(
           CASE
             WHEN c.settings #>> '{editor,proposal_base_snapshot_retention_days}' ~ '^[0-9]+$'
             THEN (c.settings #>> '{editor,proposal_base_snapshot_retention_days}')::int
           END,
           CASE
             WHEN sp.site_settings #>> '{proposals,base_snapshot_retention_days}' ~ '^[0-9]+$'
             THEN (sp.site_settings #>> '{proposals,base_snapshot_retention_days}')::int
           END,
           90
         ) AS retention_days
  FROM entry_proposals p
  JOIN collections c ON c.id = p.collection_id
  JOIN spaces sp ON sp.id = p.space_id
  WHERE p.status IN ('merged', 'rejected')
    AND p.decided_at IS NOT NULL
    AND p.base_data IS NOT NULL
)
UPDATE entry_proposals p
SET base_data = NULL, conflicts = '[]'::jsonb, base_data_pruned_at = $1
FROM retention_candidates candidate
WHERE p.id = candidate.id
  AND candidate.retention_days > 0
  AND p.decided_at < $2::timestamptz - make_interval(days => candidate.retention_days);
`, now.UTC(), now.UTC())
	if err != nil {
		return 0, fmt.Errorf("prune decided proposal base snapshots: %w", err)
	}
	return result.RowsAffected()
}

func scanEntryProposalEvent(row rowScanner) (EntryProposalEvent, error) {
	var event EntryProposalEvent
	if err := row.Scan(
		&event.ID,
		&event.ProposalID,
		&event.EntryID,
		&event.SpaceID,
		&event.CollectionID,
		&event.ActorUserID,
		&event.ActorName,
		&event.FromStatus,
		&event.ToStatus,
		&event.Note,
		&event.CreatedAt,
	); err != nil {
		return EntryProposalEvent{}, err
	}
	return event, nil
}
