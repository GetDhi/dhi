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
)

type EntryProposal struct {
	ID                  string         `json:"id"`
	SpaceID             string         `json:"space_id"`
	CollectionID        string         `json:"collection_id"`
	Collection          string         `json:"collection"`
	EntryID             string         `json:"entry_id"`
	Title               string         `json:"title"`
	Note                string         `json:"note"`
	Status              string         `json:"status"`
	Data                map[string]any `json:"data"`
	BaseEntryVersion    int            `json:"base_entry_version"`
	BaseEntryUpdatedAt  time.Time      `json:"base_entry_updated_at"`
	CurrentEntryVersion int            `json:"current_entry_version"`
	Outdated            bool           `json:"outdated"`
	CreatedBy           string         `json:"created_by,omitempty"`
	CreatedByName       string         `json:"created_by_name,omitempty"`
	SubmittedBy         string         `json:"submitted_by,omitempty"`
	SubmittedAt         *time.Time     `json:"submitted_at,omitempty"`
	DecidedBy           string         `json:"decided_by,omitempty"`
	DecidedAt           *time.Time     `json:"decided_at,omitempty"`
	RejectionReason     string         `json:"rejection_reason,omitempty"`
	MergedEntryVersion  int            `json:"merged_entry_version,omitempty"`
	CreatedAt           time.Time      `json:"created_at"`
	UpdatedAt           time.Time      `json:"updated_at"`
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
	Title string         `json:"title"`
	Note  string         `json:"note"`
	Data  map[string]any `json:"data"`
}

type UpdateEntryProposalInput struct {
	Title *string        `json:"title"`
	Note  *string        `json:"note"`
	Data  map[string]any `json:"data"`
}

type RejectEntryProposalInput struct {
	Reason string `json:"reason"`
}

type ProposalOutdatedError struct {
	BaseEntryVersion    int `json:"base_entry_version"`
	CurrentEntryVersion int `json:"current_entry_version"`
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
SELECT p.id, p.space_id, p.collection_id, p.entry_id, p.title, p.note, p.status, p.data,
       p.base_entry_version, p.base_entry_updated_at, e.current_version,
       COALESCE(p.created_by, ''), COALESCE(created_user.name, ''), COALESCE(p.submitted_by, ''), p.submitted_at,
       COALESCE(p.decided_by, ''), p.decided_at, COALESCE(p.rejection_reason, ''),
       COALESCE(p.merged_entry_version, 0), p.created_at, p.updated_at
FROM entry_proposals p
JOIN entries e ON e.id = p.entry_id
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
		proposal, err := scanEntryProposal(rows, cc.Collection.Name)
		if err != nil {
			return nil, err
		}
		proposal.Data = filterVersionDataForRole(cc, proposal.Data, roleDef)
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
	entry, err := s.GetEntry(ctx, userID, spaceSlug, collectionName, entryID, "")
	if err != nil {
		return EntryProposal{}, err
	}
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return EntryProposal{}, fmt.Errorf("%w: proposal title is required", ErrInvalid)
	}
	data := input.Data
	if data == nil {
		data = copyMap(entry.Data)
	}
	validatedData, _, _, _, _, _, err := s.validateEntryData(ctx, cc, data, entry.Locale, entry.Status, entry.ScheduledAt, roleDef, entry.ID)
	if err != nil {
		return EntryProposal{}, err
	}

	proposalID, err := randomID("prp")
	if err != nil {
		return EntryProposal{}, err
	}
	now := time.Now().UTC()
	proposal := EntryProposal{
		ID:                  proposalID,
		SpaceID:             cc.Space.ID,
		CollectionID:        cc.Collection.ID,
		Collection:          cc.Collection.Name,
		EntryID:             entry.ID,
		Title:               title,
		Note:                strings.TrimSpace(input.Note),
		Status:              ProposalStatusNotSubmitted,
		Data:                validatedData,
		BaseEntryVersion:    entry.CurrentVersion,
		BaseEntryUpdatedAt:  entry.UpdatedAt,
		CurrentEntryVersion: entry.CurrentVersion,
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
	entry, err := s.GetEntry(ctx, userID, spaceSlug, collectionName, entryID, "")
	if err != nil {
		return EntryProposal{}, err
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
		validatedData, _, _, _, _, _, err := s.validateEntryData(ctx, cc, input.Data, entry.Locale, entry.Status, entry.ScheduledAt, roleDef, entry.ID)
		if err != nil {
			return EntryProposal{}, err
		}
		proposal.Data = validatedData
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

	entry, err := s.loadEntryForUpdateTx(ctx, tx, cc.Collection.Name, cc.Space.ID, cc.Collection.ID, entryID)
	if err != nil {
		return EntryProposal{}, Entry{}, err
	}
	proposal, err := s.loadEntryProposalForUpdateTx(ctx, tx, cc.Collection.Name, cc.Space.ID, cc.Collection.ID, entryID, proposalID)
	if err != nil {
		return EntryProposal{}, Entry{}, err
	}
	if proposal.Status != ProposalStatusSubmitted {
		return EntryProposal{}, Entry{}, fmt.Errorf("%w: only submitted proposals can be merged", ErrConflict)
	}
	if proposal.BaseEntryVersion != entry.CurrentVersion {
		return EntryProposal{}, Entry{}, &ProposalOutdatedError{BaseEntryVersion: proposal.BaseEntryVersion, CurrentEntryVersion: entry.CurrentVersion}
	}

	validatedData, relations, slug, _, _, _, err := s.validateEntryData(ctx, cc, proposal.Data, entry.Locale, entry.Status, entry.ScheduledAt, permissions.RoleDefinition{}, entry.ID)
	if err != nil {
		return EntryProposal{}, Entry{}, err
	}
	if err := s.requireTranslationCompletionState(ctx, cc, entry.ID, entry.TranslationKey, entry.Locale, entry.Status); err != nil {
		return EntryProposal{}, Entry{}, err
	}
	baseEntry, err := s.resolveBaseEntry(ctx, cc, entry)
	if err != nil {
		return EntryProposal{}, Entry{}, err
	}
	validatedData, err = s.applyLocalizationRules(ctx, cc, entry, baseEntry, validatedData)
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
	entry, err := s.GetEntry(ctx, userID, spaceSlug, collectionName, entryID, role)
	if err != nil {
		return EntryDiff{}, err
	}
	proposal, err := s.GetEntryProposal(ctx, userID, spaceSlug, collectionName, entryID, proposalID, role)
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
SELECT e.id, e.proposal_id, e.entry_id, e.space_id, e.collection_id, COALESCE(e.actor_user_id, ''), COALESCE(actor_user.name, ''), COALESCE(e.from_status, ''), e.to_status, COALESCE(e.note, ''), e.created_at
FROM entry_proposal_events e
LEFT JOIN users actor_user ON actor_user.id = e.actor_user_id
WHERE e.proposal_id = $1 AND e.entry_id = $2 AND e.space_id = $3 AND e.collection_id = $4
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
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin insert entry proposal: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
INSERT INTO entry_proposals (id, space_id, collection_id, entry_id, title, note, status, data, base_entry_version, base_entry_updated_at, created_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NULLIF($11, ''), $12, $13);
`, proposal.ID, proposal.SpaceID, proposal.CollectionID, proposal.EntryID, proposal.Title, proposal.Note, proposal.Status, dataJSON, proposal.BaseEntryVersion, proposal.BaseEntryUpdatedAt, proposal.CreatedBy, proposal.CreatedAt, proposal.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert entry proposal: %w", err)
	}
	eventID, err := randomID("pev")
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
INSERT INTO entry_proposal_events (id, proposal_id, entry_id, space_id, collection_id, actor_user_id, from_status, to_status, note, created_at)
VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), NULL, $7, '', $8);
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
	_, err = s.db.ExecContext(ctx, `
UPDATE entry_proposals
SET title = $2, note = $3, data = $4, updated_at = $5
WHERE id = $1;
`, proposal.ID, proposal.Title, proposal.Note, dataJSON, proposal.UpdatedAt)
	if err != nil {
		return fmt.Errorf("update entry proposal: %w", err)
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
SET status = $2, decided_by = NULLIF($3, ''), decided_at = $4, merged_entry_version = $5, updated_at = $4
WHERE id = $1;
`, proposal.ID, toStatus, actorID, now, mergedEntryVersion)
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
VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), NULLIF($7, ''), $8, $9, $10);
`, eventID, proposal.ID, proposal.EntryID, proposal.SpaceID, proposal.CollectionID, actorID, proposal.Status, toStatus, strings.TrimSpace(note), now)
	if err != nil {
		return fmt.Errorf("insert proposal event: %w", err)
	}
	return nil
}

func (s *Service) loadEntryProposal(ctx context.Context, collectionName, spaceID, collectionID, entryID, proposalID string) (EntryProposal, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT p.id, p.space_id, p.collection_id, p.entry_id, p.title, p.note, p.status, p.data,
       p.base_entry_version, p.base_entry_updated_at, e.current_version,
       COALESCE(p.created_by, ''), COALESCE(created_user.name, ''), COALESCE(p.submitted_by, ''), p.submitted_at,
       COALESCE(p.decided_by, ''), p.decided_at, COALESCE(p.rejection_reason, ''),
       COALESCE(p.merged_entry_version, 0), p.created_at, p.updated_at
FROM entry_proposals p
JOIN entries e ON e.id = p.entry_id
LEFT JOIN users created_user ON created_user.id = p.created_by
WHERE p.id = $1 AND p.entry_id = $2 AND p.space_id = $3 AND p.collection_id = $4;
`, proposalID, entryID, spaceID, collectionID)
	return scanEntryProposal(row, collectionName)
}

func (s *Service) loadEntryProposalForUpdateTx(ctx context.Context, tx *sql.Tx, collectionName, spaceID, collectionID, entryID, proposalID string) (EntryProposal, error) {
	row := tx.QueryRowContext(ctx, `
SELECT p.id, p.space_id, p.collection_id, p.entry_id, p.title, p.note, p.status, p.data,
       p.base_entry_version, p.base_entry_updated_at, e.current_version,
       COALESCE(p.created_by, ''), COALESCE(created_user.name, ''), COALESCE(p.submitted_by, ''), p.submitted_at,
       COALESCE(p.decided_by, ''), p.decided_at, COALESCE(p.rejection_reason, ''),
       COALESCE(p.merged_entry_version, 0), p.created_at, p.updated_at
FROM entry_proposals p
JOIN entries e ON e.id = p.entry_id
LEFT JOIN users created_user ON created_user.id = p.created_by
WHERE p.id = $1 AND p.entry_id = $2 AND p.space_id = $3 AND p.collection_id = $4
FOR UPDATE OF p;
`, proposalID, entryID, spaceID, collectionID)
	return scanEntryProposal(row, collectionName)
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

func scanEntryProposal(row rowScanner, collectionName string) (EntryProposal, error) {
	var proposal EntryProposal
	var dataJSON []byte
	if err := row.Scan(
		&proposal.ID,
		&proposal.SpaceID,
		&proposal.CollectionID,
		&proposal.EntryID,
		&proposal.Title,
		&proposal.Note,
		&proposal.Status,
		&dataJSON,
		&proposal.BaseEntryVersion,
		&proposal.BaseEntryUpdatedAt,
		&proposal.CurrentEntryVersion,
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
			return EntryProposal{}, ErrNotFound
		}
		return EntryProposal{}, err
	}
	if len(dataJSON) > 0 {
		if err := json.Unmarshal(dataJSON, &proposal.Data); err != nil {
			return EntryProposal{}, fmt.Errorf("decode proposal data: %w", err)
		}
	}
	if proposal.Data == nil {
		proposal.Data = map[string]any{}
	}
	proposal.Collection = collectionName
	proposal.Outdated = proposal.BaseEntryVersion != proposal.CurrentEntryVersion && proposal.Status == ProposalStatusSubmitted
	return proposal, nil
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
