package api

import (
	"errors"
	"net/http"

	"dhi/internal/auth"
	"dhi/internal/content"
	"dhi/internal/respond"
)

type ContentHandler struct {
	auth    *auth.Service
	content *content.Service
}

func NewContentHandler(authService *auth.Service, contentService *content.Service) *ContentHandler {
	return &ContentHandler{
		auth:    authService,
		content: contentService,
	}
}

func (h *ContentHandler) ListEntries(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireUser(w, r)
	if !ok {
		return
	}

	result, err := h.content.ListEntries(r.Context(), user.ID, r.PathValue("space"), r.PathValue("collection"), r.URL.Query())
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to list entries")
		return
	}

	if r.URL.Query().Get("format") == "html" {
		entries, err := h.content.RenderEntries(r.Context(), user.ID, r.PathValue("space"), r.PathValue("collection"), result.Entries)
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
	user, ok := h.requireUser(w, r)
	if !ok {
		return
	}

	var input content.PutEntryInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	entry, err := h.content.CreateEntry(r.Context(), user.ID, r.PathValue("space"), r.PathValue("collection"), input)
	if err != nil {
		respond.Error(w, statusForContentError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusCreated, map[string]any{
		"entry": entry,
	})
}

func (h *ContentHandler) GetEntry(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireUser(w, r)
	if !ok {
		return
	}

	entry, err := h.content.GetEntry(r.Context(), user.ID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"))
	if err != nil {
		respond.Error(w, statusForContentError(err), "failed to load entry")
		return
	}

	if r.URL.Query().Get("format") == "html" {
		entry, err = h.content.RenderEntry(r.Context(), user.ID, r.PathValue("space"), r.PathValue("collection"), entry)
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
	user, ok := h.requireUser(w, r)
	if !ok {
		return
	}

	var input content.PutEntryInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	entry, err := h.content.UpdateEntry(r.Context(), user.ID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), input)
	if err != nil {
		respond.Error(w, statusForContentError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"entry": entry,
	})
}

func (h *ContentHandler) PatchEntry(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireUser(w, r)
	if !ok {
		return
	}

	var input content.PatchEntryInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	entry, err := h.content.PatchEntry(r.Context(), user.ID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry"), input)
	if err != nil {
		respond.Error(w, statusForContentError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"entry": entry,
	})
}

func (h *ContentHandler) DeleteEntry(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireUser(w, r)
	if !ok {
		return
	}

	if err := h.content.DeleteEntry(r.Context(), user.ID, r.PathValue("space"), r.PathValue("collection"), r.PathValue("entry")); err != nil {
		respond.Error(w, statusForContentError(err), "failed to delete entry")
		return
	}

	respond.JSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func (h *ContentHandler) requireUser(w http.ResponseWriter, r *http.Request) (auth.User, bool) {
	user, err := h.auth.CurrentUser(r.Context(), h.auth.TokenFromRequest(r))
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUnauthorized):
			respond.Error(w, http.StatusUnauthorized, "authentication required")
		default:
			respond.Error(w, http.StatusInternalServerError, "failed to load current user")
		}
		return auth.User{}, false
	}
	return user, true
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
