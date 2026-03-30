package api

import (
	"errors"
	"net/http"

	"dhi/internal/auth"
	"dhi/internal/content"
	"dhi/internal/permissions"
	"dhi/internal/respond"
)

type ContentHandler struct {
	auth        *auth.Service
	content     *content.Service
	permissions *permissions.Service
}

func NewContentHandler(authService *auth.Service, contentService *content.Service, permissionsService *permissions.Service) *ContentHandler {
	return &ContentHandler{
		auth:        authService,
		content:     contentService,
		permissions: permissionsService,
	}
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
	if !permissions.CanReadEntries(access.Role) || !access.AllowsCollection(r.PathValue("collection")) {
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
		"entries": result.Entries,
		"total":   result.Total,
		"page":    result.Page,
		"limit":   result.Limit,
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
	if access.ReadOnly || !permissions.CanCreateEntries(access.Role) || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	var input content.PutEntryInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if input.Status == "published" && !permissions.CanPublishEntries(access.Role) {
		respond.Error(w, http.StatusForbidden, "publish access denied")
		return
	}

	entry, err := h.content.CreateEntry(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), input, access.Role)
	if err != nil {
		respond.Error(w, statusForContentError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusCreated, map[string]any{
		"entry": entry,
	})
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
	if !permissions.CanReadEntries(access.Role) || !access.AllowsCollection(r.PathValue("collection")) {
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
	if !canMutateEntry(access, existing, input.Status) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	entry, err := h.content.UpdateEntry(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), input, access.Role)
	if err != nil {
		respond.Error(w, statusForContentError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"entry": entry,
	})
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

	var input content.PatchEntryInput
	if err := decodeJSON(r, &input); err != nil {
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
	if !canMutateEntry(access, existing, nextStatus) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	entry, err := h.content.PatchEntry(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), input, access.Role)
	if err != nil {
		respond.Error(w, statusForContentError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"entry": entry,
	})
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
	existing, err := h.content.GetEntry(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), "")
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to load entry")
		return
	}
	if !canDeleteEntry(access, existing) {
		respond.Error(w, http.StatusForbidden, "content access denied")
		return
	}

	if err := h.content.DeleteEntry(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry")); err != nil {
		respond.Error(w, statusForContentError(err), "failed to delete entry")
		return
	}

	respond.JSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func canMutateEntry(access permissions.SpaceAccess, entry content.Entry, nextStatus string) bool {
	if permissions.CanUpdateAnyEntries(access.Role) {
		return nextStatus != "published" || permissions.CanPublishEntries(access.Role)
	}
	if permissions.CanUpdateOwnEntries(access.Role) && entry.CreatedBy == access.UserID {
		return nextStatus != "published" || permissions.CanPublishEntries(access.Role)
	}
	return false
}

func canDeleteEntry(access permissions.SpaceAccess, entry content.Entry) bool {
	if permissions.CanDeleteAnyEntries(access.Role) {
		return true
	}
	return permissions.CanDeleteOwnEntries(access.Role) && entry.CreatedBy == access.UserID
}

func statusForContentError(err error) int {
	switch {
	case errors.Is(err, content.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, content.ErrInvalid):
		return http.StatusBadRequest
	default:
		return http.StatusBadRequest
	}
}
