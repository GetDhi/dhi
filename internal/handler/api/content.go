package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"dhi/internal/auth"
	"dhi/internal/automation"
	"dhi/internal/collaboration"
	"dhi/internal/content"
	"dhi/internal/permissions"
	"dhi/internal/respond"
)

type ContentHandler struct {
	auth          *auth.Service
	content       *content.Service
	automation    *automation.Service
	collaboration *collaboration.Service
	permissions   *permissions.Service
}

func NewContentHandler(authService *auth.Service, contentService *content.Service, automationService *automation.Service, collaborationService *collaboration.Service, permissionsService *permissions.Service) *ContentHandler {
	return &ContentHandler{
		auth:          authService,
		content:       contentService,
		automation:    automationService,
		collaboration: collaborationService,
		permissions:   permissionsService,
	}
}

func (h *ContentHandler) SearchEntries(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	limit := 25
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	results, err := h.content.SearchEntries(r.Context(), access.UserID, r.PathValue("space"), r.URL.Query().Get("q"), limit, access.Role, access.AllowedCollections)
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to search entries")
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"results": results,
	})
}

func (h *ContentHandler) ListEntries(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	result, err := h.content.ListEntries(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.URL.Query(), access.Role)
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to list entries")
		return
	}

	if r.URL.Query().Get("format") == "html" {
		entries, err := h.content.RenderEntries(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), result.Entries, access.Role)
		if err != nil {
			respond.Error(w, statusForContentError(err), "failed to render entries")
			return
		}
		result.Entries = entries
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"entries":           result.Entries,
		"total":             result.Total,
		"page":              result.Page,
		"limit":             result.Limit,
		"active_locale":     result.ActiveLocale,
		"default_locale":    result.DefaultLocale,
		"available_locales": result.AvailableLocales,
	})
}

func (h *ContentHandler) CreateEntry(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	var input content.PutEntryInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := requireStatusCapability(access, input.Status); err != nil {
		respond.Error(w, http.StatusForbidden, err.Error())
		return
	}

	entry, err := h.content.CreateEntry(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), input, access.Role)
	if err != nil {
		h.respondContentMutationError(w, r, access, "", err)
		return
	}

	respond.JSON(w, http.StatusCreated, map[string]any{
		"entry": entry,
	})
	h.logAudit(access.SpaceID, access.UserID, "entry.created", "entry", entry.ID, map[string]any{
		"collection": entry.CollectionID,
		"slug":       entry.Slug,
		"status":     entry.Status,
		"locale":     entry.Locale,
	})
	h.emitEntryEvent(access.SpaceID, "entry.created", entry)
	if entry.Status == "published" {
		h.emitEntryEvent(access.SpaceID, "entry.published", entry)
	}
}

func (h *ContentHandler) GetEntry(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	entry, err := h.content.GetEntry(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), access.Role)
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to load entry")
		return
	}

	if r.URL.Query().Get("format") == "html" {
		entry, err = h.content.RenderEntry(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), entry, access.Role)
		if err != nil {
			respond.Error(w, statusForContentError(err), "failed to render entry")
			return
		}
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"entry": entry,
	})
}

func (h *ContentHandler) PutEntry(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}
	roleDef := h.resolveRoleDefinition(r, access)

	var input content.PutEntryInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	existing, err := h.content.GetEntry(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), "")
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to load entry")
		return
	}
	if !canMutateEntry(access, roleDef, r.PathValue("collection"), existing, input.Status) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}
	if err := h.assertCollaborationMutationAllowed(r, access, r.PathValue("entry")); err != nil {
		h.respondCollaborationConflict(w, err)
		return
	}

	entry, err := h.content.UpdateEntry(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), input, access.Role)
	if err != nil {
		h.respondContentMutationError(w, r, access, r.PathValue("entry"), err)
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"entry": entry,
	})
	h.logAudit(access.SpaceID, access.UserID, "entry.updated", "entry", entry.ID, map[string]any{
		"previous_status": existing.Status,
		"status":          entry.Status,
		"slug":            entry.Slug,
		"locale":          entry.Locale,
	})
	h.emitEntryMutation(access.SpaceID, existing, entry)
}

func (h *ContentHandler) PatchEntry(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}
	roleDef := h.resolveRoleDefinition(r, access)

	input, err := decodePatchEntryInput(r)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	existing, err := h.content.GetEntry(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), "")
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to load entry")
		return
	}
	nextStatus := existing.Status
	if input.Status != nil {
		nextStatus = *input.Status
	}
	if !canMutateEntry(access, roleDef, r.PathValue("collection"), existing, nextStatus) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}
	if err := h.assertCollaborationMutationAllowed(r, access, r.PathValue("entry")); err != nil {
		h.respondCollaborationConflict(w, err)
		return
	}

	entry, err := h.content.PatchEntry(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), input, access.Role)
	if err != nil {
		h.respondContentMutationError(w, r, access, r.PathValue("entry"), err)
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"entry": entry,
	})
	h.logAudit(access.SpaceID, access.UserID, "entry.updated", "entry", entry.ID, map[string]any{
		"previous_status": existing.Status,
		"status":          entry.Status,
		"slug":            entry.Slug,
		"locale":          entry.Locale,
	})
	h.emitEntryMutation(access.SpaceID, existing, entry)
}

type patchEntryRequest struct {
	Data            map[string]any  `json:"data"`
	Status          *string         `json:"status"`
	Locale          *string         `json:"locale"`
	CommentMode     *string         `json:"comment_mode"`
	ScheduledAt     json.RawMessage `json:"scheduled_at"`
	ExpectedVersion *int            `json:"expected_version,omitempty"`
}

func decodePatchEntryInput(r *http.Request) (content.PatchEntryInput, error) {
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var raw patchEntryRequest
	if err := decoder.Decode(&raw); err != nil {
		return content.PatchEntryInput{}, err
	}
	if decoder.More() {
		return content.PatchEntryInput{}, errors.New("request body must contain a single JSON object")
	}

	input := content.PatchEntryInput{
		Data:            raw.Data,
		Status:          raw.Status,
		Locale:          raw.Locale,
		CommentMode:     raw.CommentMode,
		ExpectedVersion: raw.ExpectedVersion,
	}

	if trimmed := bytes.TrimSpace(raw.ScheduledAt); len(trimmed) > 0 {
		input.ScheduledAtSet = true
		scheduledAt, err := decodeOptionalScheduledAt(trimmed)
		if err != nil {
			return content.PatchEntryInput{}, err
		}
		input.ScheduledAt = scheduledAt
	}

	return input, nil
}

func decodeOptionalScheduledAt(raw []byte) (*time.Time, error) {
	if bytes.Equal(raw, []byte("null")) {
		return nil, nil
	}

	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return nil, err
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, nil
	}

	if parsed, err := time.Parse(time.RFC3339, text); err == nil {
		return &parsed, nil
	}
	if parsed, err := time.ParseInLocation("2006-01-02T15:04", text, time.Local); err == nil {
		utc := parsed.UTC()
		return &utc, nil
	}

	return nil, errors.New("scheduled_at must be RFC3339 or YYYY-MM-DDTHH:MM")
}

func decodeOptionalJSON(r *http.Request, target any) error {
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return err
	}
	if decoder.More() {
		return errors.New("request body must contain a single JSON object")
	}
	return nil
}

func (h *ContentHandler) DeleteEntry(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}
	roleDef := h.resolveRoleDefinition(r, access)
	existing, err := h.content.GetEntry(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), "")
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to load entry")
		return
	}
	if !canDeleteEntry(access, roleDef, r.PathValue("collection"), existing) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}
	if err := h.assertCollaborationMutationAllowed(r, access, r.PathValue("entry")); err != nil {
		h.respondCollaborationConflict(w, err)
		return
	}

	if err := h.content.DeleteEntry(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry")); err != nil {
		respond.Error(w, statusForContentError(err), "failed to delete entry")
		return
	}

	respond.JSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
	h.logAudit(access.SpaceID, access.UserID, "entry.deleted", "entry", existing.ID, map[string]any{
		"slug":   existing.Slug,
		"status": existing.Status,
		"locale": existing.Locale,
	})
	h.emitEntryEvent(access.SpaceID, "entry.deleted", existing)
}

func (h *ContentHandler) ListCollectionProposals(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	proposals, err := h.content.ListEntryProposals(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), content.ListEntryProposalsInput{
		Status: r.URL.Query().Get("status"),
	}, access.Role)
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to list proposals")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"proposals": proposals})
}

func (h *ContentHandler) ListEntryProposals(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	proposals, err := h.content.ListEntryProposals(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), content.ListEntryProposalsInput{
		EntryID: r.PathValue("entry"),
		Status:  r.URL.Query().Get("status"),
	}, access.Role)
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to list proposals")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"proposals": proposals})
}

func (h *ContentHandler) GetEntryProposal(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	proposal, err := h.content.GetEntryProposal(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), r.PathValue("proposal"), access.Role)
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to load proposal")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"proposal": proposal})
}

func (h *ContentHandler) CreateEntryProposal(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.CreateProposals || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	var input content.CreateEntryProposalInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	proposal, err := h.content.CreateEntryProposal(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), input, access.Role)
	if err != nil {
		respond.Error(w, statusForContentError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusCreated, map[string]any{"proposal": proposal})
	h.logProposalAudit(access, "entry.proposal_created", proposal, map[string]any{"status": proposal.Status})
	h.emitProposalEvent(access.SpaceID, "entry.proposal_created", proposal)
}

func (h *ContentHandler) UpdateEntryProposal(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.CreateProposals || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	var input content.UpdateEntryProposalInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	proposal, err := h.content.UpdateEntryProposal(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), r.PathValue("proposal"), input, access.Role)
	if err != nil {
		respond.Error(w, statusForContentError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{"proposal": proposal})
	h.logProposalAudit(access, "entry.proposal_updated", proposal, map[string]any{"status": proposal.Status})
	h.emitProposalEvent(access.SpaceID, "entry.proposal_updated", proposal)
}

func (h *ContentHandler) SubmitEntryProposal(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.SubmitProposals || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	proposal, err := h.content.SubmitEntryProposal(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), r.PathValue("proposal"), access.Role)
	if err != nil {
		respond.Error(w, statusForContentError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{"proposal": proposal})
	h.logProposalAudit(access, "entry.proposal_submitted", proposal, map[string]any{"status": proposal.Status})
	h.emitProposalEvent(access.SpaceID, "entry.proposal_submitted", proposal)
}

func (h *ContentHandler) RejectEntryProposal(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.RejectProposals || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	var input content.RejectEntryProposalInput
	if err := decodeOptionalJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	proposal, err := h.content.RejectEntryProposal(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), r.PathValue("proposal"), input, access.Role)
	if err != nil {
		respond.Error(w, statusForContentError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{"proposal": proposal})
	h.logProposalAudit(access, "entry.proposal_rejected", proposal, map[string]any{"status": proposal.Status, "reason": proposal.RejectionReason})
	h.emitProposalEvent(access.SpaceID, "entry.proposal_rejected", proposal)
}

func (h *ContentHandler) ReopenEntryProposal(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.CreateProposals || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	proposal, err := h.content.ReopenEntryProposal(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), r.PathValue("proposal"), access.Role)
	if err != nil {
		respond.Error(w, statusForContentError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{"proposal": proposal})
	h.logProposalAudit(access, "entry.proposal_reopened", proposal, map[string]any{"status": proposal.Status})
	h.emitProposalEvent(access.SpaceID, "entry.proposal_reopened", proposal)
}

func (h *ContentHandler) MergeEntryProposal(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.MergeProposals || !access.Capabilities.ManageEntries || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}
	roleDef := h.resolveRoleDefinition(r, access)
	var existing content.Entry
	if r.PathValue("entry") != "" {
		var err error
		existing, err = h.content.GetEntry(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), "")
		if err != nil {
			respond.Error(w, statusForContentError(err), "failed to load entry")
			return
		}
		if !canMutateEntry(access, roleDef, r.PathValue("collection"), existing, existing.Status) {
			respond.Error(w, http.StatusForbidden, "content access denied")
			return
		}
		if err := h.assertCollaborationMutationAllowed(r, access, r.PathValue("entry")); err != nil {
			h.respondCollaborationConflict(w, err)
			return
		}
	}

	proposal, entry, err := h.content.MergeEntryProposal(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), r.PathValue("proposal"), access.Role)
	if err != nil {
		h.respondContentMutationError(w, r, access, r.PathValue("entry"), err)
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{"proposal": proposal, "entry": entry})
	h.logProposalAudit(access, "entry.proposal_merged", proposal, map[string]any{"status": proposal.Status, "merged_entry_version": proposal.MergedEntryVersion})
	h.emitProposalEvent(access.SpaceID, "entry.proposal_merged", proposal)
	h.emitEntryMutation(access.SpaceID, existing, entry)
}

func (h *ContentHandler) RebaseEntryProposal(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.MergeProposals || !access.Capabilities.ManageEntries || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}
	roleDef := h.resolveRoleDefinition(r, access)
	existing, err := h.content.GetEntry(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), "")
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to load entry")
		return
	}
	if !canMutateEntry(access, roleDef, r.PathValue("collection"), existing, existing.Status) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	proposal, err := h.content.RebaseEntryProposal(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), r.PathValue("proposal"), access.Role)
	if err != nil {
		h.respondContentMutationError(w, r, access, r.PathValue("entry"), err)
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{"proposal": proposal})
	h.logProposalAudit(access, "entry.proposal_rebased", proposal, map[string]any{"status": proposal.Status, "review_state": proposal.ReviewState})
	h.emitProposalEvent(access.SpaceID, "entry.proposal_rebased", proposal)
}

func (h *ContentHandler) ResolveEntryProposalConflicts(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.MergeProposals || !access.Capabilities.ManageEntries || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}
	roleDef := h.resolveRoleDefinition(r, access)
	existing, err := h.content.GetEntry(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), "")
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to load entry")
		return
	}
	if !canMutateEntry(access, roleDef, r.PathValue("collection"), existing, existing.Status) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	var input content.ResolveEntryProposalConflictInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil && !errors.Is(err, io.EOF) {
		respond.Error(w, http.StatusBadRequest, "invalid proposal conflict resolution payload")
		return
	}
	proposal, err := h.content.ResolveEntryProposalConflicts(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), r.PathValue("proposal"), input, access.Role)
	if err != nil {
		h.respondContentMutationError(w, r, access, r.PathValue("entry"), err)
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{"proposal": proposal})
	h.logProposalAudit(access, "entry.proposal_conflicts_resolved", proposal, map[string]any{"status": proposal.Status, "review_state": proposal.ReviewState})
	h.emitProposalEvent(access.SpaceID, "entry.proposal_conflicts_resolved", proposal)
}

func (h *ContentHandler) DiffEntryProposal(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	diff, err := h.content.EntryProposalDiff(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), r.PathValue("proposal"), access.Role)
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to diff proposal")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"diff": diff})
}

func (h *ContentHandler) ListEntryProposalEvents(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	events, err := h.content.ListEntryProposalEvents(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), r.PathValue("proposal"), access.Role)
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to list proposal events")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"events": events})
}

func (h *ContentHandler) ListEntryVersions(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	versions, err := h.content.ListEntryVersions(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), access.Role)
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to list entry versions")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"versions": versions})
}

func (h *ContentHandler) GetEntryVersion(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	versionNumber, err := strconv.Atoi(r.PathValue("version"))
	if err != nil || versionNumber < 1 {
		respond.Error(w, http.StatusBadRequest, "invalid version")
		return
	}

	version, err := h.content.GetEntryVersion(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), versionNumber, access.Role)
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to load entry version")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"version": version})
}

func (h *ContentHandler) GetLiveEntryVersion(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	version, err := h.content.GetLiveEntryVersion(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), access.Role)
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to load live entry version")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"version": version})
}

func (h *ContentHandler) DiffEntryVersions(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	leftVersion, err := strconv.Atoi(r.PathValue("left"))
	if err != nil || leftVersion < 1 {
		respond.Error(w, http.StatusBadRequest, "invalid left version")
		return
	}
	rightVersion, err := strconv.Atoi(r.PathValue("right"))
	if err != nil || rightVersion < 1 {
		respond.Error(w, http.StatusBadRequest, "invalid right version")
		return
	}

	diff, err := h.content.DiffEntryVersions(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), leftVersion, rightVersion, access.Role)
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to diff entry versions")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"diff": diff})
}

func (h *ContentHandler) RestoreEntryVersion(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}
	roleDef := h.resolveRoleDefinition(r, access)

	existing, err := h.content.GetEntry(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), "")
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to load entry")
		return
	}

	versionNumber, err := strconv.Atoi(r.PathValue("version"))
	if err != nil || versionNumber < 1 {
		respond.Error(w, http.StatusBadRequest, "invalid version")
		return
	}

	target, err := h.content.GetEntryVersion(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), versionNumber, access.Role)
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to load entry version")
		return
	}
	if !canRestoreEntryVersion(access, roleDef, r.PathValue("collection"), existing, target) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}
	var input struct {
		ExpectedVersion *int `json:"expected_version"`
	}
	_ = decodeJSON(r, &input)
	if err := h.assertCollaborationMutationAllowed(r, access, r.PathValue("entry")); err != nil {
		h.respondCollaborationConflict(w, err)
		return
	}
	entry, err := h.content.RestoreEntryVersion(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), versionNumber, input.ExpectedVersion, access.Role)
	if err != nil {
		h.respondContentMutationError(w, r, access, r.PathValue("entry"), err)
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"entry": entry})
	h.logAudit(access.SpaceID, access.UserID, "entry.version_restored", "entry", entry.ID, map[string]any{
		"version": versionNumber,
		"slug":    entry.Slug,
		"status":  entry.Status,
	})
	h.emitEntryEvent(access.SpaceID, "entry.version_restored", entry)
	h.emitEntryMutation(access.SpaceID, existing, entry)
}

func (h *ContentHandler) ScheduleEntry(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ScheduleEntries || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}
	roleDef := h.resolveRoleDefinition(r, access)
	existing, err := h.content.GetEntry(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), "")
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to load entry")
		return
	}

	if !canMutateEntry(access, roleDef, r.PathValue("collection"), existing, "scheduled") {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	var input content.ScheduleEntryInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.assertCollaborationMutationAllowed(r, access, r.PathValue("entry")); err != nil {
		h.respondCollaborationConflict(w, err)
		return
	}

	entry, err := h.content.ScheduleEntry(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), input, access.Role)
	if err != nil {
		h.respondContentMutationError(w, r, access, r.PathValue("entry"), err)
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"entry": entry})
	h.logAudit(access.SpaceID, access.UserID, "entry.scheduled", "entry", entry.ID, map[string]any{
		"slug":         entry.Slug,
		"status":       entry.Status,
		"scheduled_at": entry.ScheduledAt,
	})
	h.emitEntryEvent(access.SpaceID, "entry.scheduled", entry)
	h.emitEntryMutation(access.SpaceID, existing, entry)
}

func (h *ContentHandler) ListTranslations(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	translations, err := h.content.ListTranslations(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), access.Role)
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to list translations")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"translations": translations})
}

func (h *ContentHandler) CreateTranslation(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}
	roleDef := h.resolveRoleDefinition(r, access)
	if !permissions.CollectionActionAllowed(roleDef, r.PathValue("collection"), "create") {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	var input content.CreateTranslationInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := requireStatusCapability(access, input.Status); err != nil {
		respond.Error(w, http.StatusForbidden, err.Error())
		return
	}

	entry, err := h.content.CreateTranslation(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), input, access.Role)
	if err != nil {
		h.respondContentMutationError(w, r, access, "", err)
		return
	}
	respond.JSON(w, http.StatusCreated, map[string]any{"entry": entry})
	h.logAudit(access.SpaceID, access.UserID, "entry.translation_created", "entry", entry.ID, map[string]any{
		"slug":   entry.Slug,
		"status": entry.Status,
		"locale": entry.Locale,
	})
	h.emitEntryEvent(access.SpaceID, "entry.translation_created", entry)
	h.emitEntryEvent(access.SpaceID, "entry.created", entry)
}

func (h *ContentHandler) resolveRoleDefinition(r *http.Request, access permissions.SpaceAccess) permissions.RoleDefinition {
	roleDef, err := h.permissions.ResolveRoleDefinition(r.Context(), access.SpaceID, access.Role)
	if err != nil {
		return permissions.RoleDefinition{
			Name:         access.Role,
			Capabilities: access.Capabilities,
		}
	}
	return roleDef
}

func canMutateEntry(access permissions.SpaceAccess, role permissions.RoleDefinition, collectionName string, entry content.Entry, nextStatus string) bool {
	if requiredStatusCapabilityMissing(access, nextStatus) {
		return false
	}
	if !permissions.CollectionActionAllowed(role, collectionName, "update") {
		return false
	}
	if !permissions.IsSystemRole(access.Role) {
		return true
	}
	if permissions.CanUpdateAnyEntries(access.Role) {
		return true
	}
	if permissions.CanUpdateOwnEntries(access.Role) && entry.CreatedBy == access.UserID {
		return true
	}
	return false
}

func canRestoreEntryVersion(access permissions.SpaceAccess, role permissions.RoleDefinition, collectionName string, existing content.Entry, target content.EntryVersion) bool {
	if !access.Capabilities.RestoreVersions {
		return false
	}
	return canMutateEntry(access, role, collectionName, content.Entry{CreatedBy: existing.CreatedBy}, target.Status)
}

func requireStatusCapability(access permissions.SpaceAccess, status string) error {
	switch strings.TrimSpace(strings.ToLower(status)) {
	case "published":
		if !access.Capabilities.PublishEntries {
			return errors.New("publish access denied")
		}
	case "scheduled":
		if !access.Capabilities.ScheduleEntries {
			return errors.New("schedule access denied")
		}
	}
	return nil
}

func requiredStatusCapabilityMissing(access permissions.SpaceAccess, status string) bool {
	return requireStatusCapability(access, status) != nil
}

func canDeleteEntry(access permissions.SpaceAccess, role permissions.RoleDefinition, collectionName string, entry content.Entry) bool {
	if !permissions.CollectionActionAllowed(role, collectionName, "delete") {
		return false
	}
	if !permissions.IsSystemRole(access.Role) {
		return true
	}
	if permissions.CanDeleteAnyEntries(access.Role) {
		return true
	}
	return permissions.CanDeleteOwnEntries(access.Role) && entry.CreatedBy == access.UserID
}

func (h *ContentHandler) emitEntryMutation(spaceID string, previous, current content.Entry) {
	h.emitEntryEvent(spaceID, "entry.updated", current)
	if previous.Status != "published" && current.Status == "published" {
		h.emitEntryEvent(spaceID, "entry.published", current)
	}
	if previous.Status == "published" && current.Status != "published" {
		h.emitEntryEvent(spaceID, "entry.unpublished", current)
	}
}

func (h *ContentHandler) emitEntryEvent(spaceID, name string, entry content.Entry) {
	if h.automation == nil {
		return
	}
	h.automation.EmitEvent(context.Background(), automation.Event{
		Name:      name,
		Timestamp: time.Now().UTC(),
		SpaceID:   spaceID,
		Data: automation.EventPayload("entry", entry.ID, map[string]any{
			"entry": map[string]any{
				"id":              entry.ID,
				"collection_id":   entry.CollectionID,
				"translation_key": entry.TranslationKey,
				"slug":            entry.Slug,
				"status":          entry.Status,
				"locale":          entry.Locale,
				"data":            entry.Data,
				"version":         entry.CurrentVersion,
				"created_by":      entry.CreatedBy,
				"published_at":    entry.PublishedAt,
				"scheduled_at":    entry.ScheduledAt,
			},
		}),
	})
}

func (h *ContentHandler) emitProposalEvent(spaceID, name string, proposal content.EntryProposal) {
	if h.automation == nil {
		return
	}
	h.automation.EmitEvent(context.Background(), automation.Event{
		Name:      name,
		Timestamp: time.Now().UTC(),
		SpaceID:   spaceID,
		Data: automation.EventPayload("entry_proposal", proposal.ID, map[string]any{
			"proposal": map[string]any{
				"id":                    proposal.ID,
				"entry_id":              proposal.EntryID,
				"collection_id":         proposal.CollectionID,
				"status":                proposal.Status,
				"title":                 proposal.Title,
				"base_entry_version":    proposal.BaseEntryVersion,
				"current_entry_version": proposal.CurrentEntryVersion,
				"review_state":          proposal.ReviewState,
				"conflict_count":        len(proposal.Conflicts),
				"outdated":              proposal.Outdated,
				"created_by":            proposal.CreatedBy,
				"submitted_by":          proposal.SubmittedBy,
				"submitted_at":          proposal.SubmittedAt,
				"decided_by":            proposal.DecidedBy,
				"decided_at":            proposal.DecidedAt,
				"merged_entry_version":  proposal.MergedEntryVersion,
			},
		}),
	})
}

func (h *ContentHandler) logProposalAudit(access permissions.SpaceAccess, action string, proposal content.EntryProposal, details map[string]any) {
	if details == nil {
		details = map[string]any{}
	}
	details["collection"] = proposal.CollectionID
	details["entry_id"] = proposal.EntryID
	h.logAudit(access.SpaceID, access.UserID, action, "entry_proposal", proposal.ID, details)
}

func (h *ContentHandler) logAudit(spaceID, actorID, action, resourceType, resourceID string, details map[string]any) {
	if h.automation == nil {
		return
	}
	_ = h.automation.LogAudit(context.Background(), spaceID, actorID, action, resourceType, resourceID, details)
}

func (h *ContentHandler) assertCollaborationMutationAllowed(r *http.Request, access permissions.SpaceAccess, entryID string) error {
	if h.collaboration == nil {
		return nil
	}
	token := h.auth.TokenFromRequest(r)
	if strings.TrimSpace(token) == "" {
		return nil
	}
	principal, err := h.auth.CurrentSessionPrincipal(r.Context(), token)
	if err != nil {
		return err
	}
	return h.collaboration.AssertMutationAllowed(r.Context(), r.PathValue("space"), r.PathValue("collection"), entryID, principal.SessionID)
}

func (h *ContentHandler) respondCollaborationConflict(w http.ResponseWriter, err error) {
	var leaseErr *collaboration.LeaseConflictError
	if errors.As(err, &leaseErr) {
		respond.JSON(w, http.StatusConflict, map[string]any{
			"error": "entry is currently being edited by another user",
			"code":  "lease_conflict",
			"conflict": map[string]any{
				"lease": leaseErr.Lease,
			},
		})
		return
	}
	if errors.Is(err, auth.ErrUnauthorized) {
		respond.Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	respond.Error(w, http.StatusInternalServerError, "failed to resolve collaboration state")
}

func (h *ContentHandler) respondContentMutationError(w http.ResponseWriter, r *http.Request, access permissions.SpaceAccess, entryID string, err error) {
	var proposalOutdated *content.ProposalOutdatedError
	if errors.As(err, &proposalOutdated) {
		respond.JSON(w, http.StatusConflict, map[string]any{
			"error": "proposal needs rebase before it can be merged",
			"code":  "proposal_needs_rebase",
			"conflict": map[string]any{
				"base_entry_version":    proposalOutdated.BaseEntryVersion,
				"current_entry_version": proposalOutdated.CurrentEntryVersion,
				"review_state":          proposalOutdated.ReviewState,
			},
		})
		return
	}
	var versionErr *content.VersionConflictError
	if errors.As(err, &versionErr) {
		payload := map[string]any{
			"expected_version": versionErr.ExpectedVersion,
			"current_version":  versionErr.CurrentVersion,
			"updated_by":       versionErr.UpdatedBy,
			"updated_at":       versionErr.UpdatedAt,
		}
		if h.collaboration != nil {
			if principal, principalErr := h.auth.CurrentSessionPrincipal(r.Context(), h.auth.TokenFromRequest(r)); principalErr == nil {
				if lease, leaseErr := h.collaboration.GetLease(r.Context(), access.SpaceID, r.PathValue("collection"), entryID, principal.SessionID); leaseErr == nil {
					payload["lease"] = lease
				}
			}
		}
		respond.JSON(w, http.StatusConflict, map[string]any{
			"error":    "entry changed on the server",
			"code":     "stale_version",
			"conflict": payload,
		})
		return
	}
	var translationErr *content.TranslationCompletionConflictError
	if errors.As(err, &translationErr) {
		respond.JSON(w, http.StatusConflict, map[string]any{
			"error": translationErr.Error(),
			"code":  "translation_completion_required",
			"conflict": map[string]any{
				"policy":           translationErr.Policy,
				"missing_locales":  translationErr.MissingLocales,
				"non_live_locales": translationErr.NonLiveLocales,
			},
		})
		return
	}
	var leaseErr *collaboration.LeaseConflictError
	if errors.As(err, &leaseErr) {
		h.respondCollaborationConflict(w, err)
		return
	}
	respond.Error(w, statusForContentError(err), err.Error())
}

func statusForContentError(err error) int {
	switch {
	case errors.Is(err, content.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, content.ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, content.ErrConflict):
		return http.StatusConflict
	case errors.Is(err, content.ErrInvalid):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
