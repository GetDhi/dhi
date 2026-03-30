package api

import (
	"errors"
	"net/http"

	"dhi/internal/auth"
	"dhi/internal/respond"
	"dhi/internal/schema"
)

type SchemaHandler struct {
	auth   *auth.Service
	schema *schema.Service
}

func NewSchemaHandler(authService *auth.Service, schemaService *schema.Service) *SchemaHandler {
	return &SchemaHandler{
		auth:   authService,
		schema: schemaService,
	}
}

func (h *SchemaHandler) ListSpaces(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireUser(w, r)
	if !ok {
		return
	}

	spaces, err := h.schema.ListSpaces(r.Context(), user.ID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to list spaces")
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"spaces": spaces,
	})
}

func (h *SchemaHandler) CreateSpace(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireUser(w, r)
	if !ok {
		return
	}

	var input schema.CreateSpaceInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	space, err := h.schema.CreateSpace(r.Context(), user.ID, input)
	if err != nil {
		respond.Error(w, statusForSchemaError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusCreated, map[string]any{
		"space": space,
	})
}

func (h *SchemaHandler) GetSpace(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireUser(w, r)
	if !ok {
		return
	}

	space, err := h.schema.GetSpace(r.Context(), user.ID, r.PathValue("space"))
	if err != nil {
		respond.Error(w, statusForSchemaError(err), "failed to load space")
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"space": space,
	})
}

func (h *SchemaHandler) UpdateSite(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireUser(w, r)
	if !ok {
		return
	}

	var input schema.UpdateSiteInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	space, err := h.schema.UpdateSite(r.Context(), user.ID, r.PathValue("space"), input)
	if err != nil {
		respond.Error(w, statusForSchemaError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"space": space,
	})
}

func (h *SchemaHandler) ListCollections(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireUser(w, r)
	if !ok {
		return
	}

	collections, err := h.schema.ListCollections(r.Context(), user.ID, r.PathValue("space"))
	if err != nil {
		respond.Error(w, statusForSchemaError(err), "failed to list collections")
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"collections": collections,
	})
}

func (h *SchemaHandler) CreateCollection(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireUser(w, r)
	if !ok {
		return
	}

	var input schema.CreateCollectionInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	collection, err := h.schema.CreateCollection(r.Context(), user.ID, r.PathValue("space"), input)
	if err != nil {
		respond.Error(w, statusForSchemaError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusCreated, map[string]any{
		"collection": collection,
	})
}

func (h *SchemaHandler) GetCollection(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireUser(w, r)
	if !ok {
		return
	}

	collection, err := h.schema.GetCollection(r.Context(), user.ID, r.PathValue("space"), r.PathValue("collection"))
	if err != nil {
		respond.Error(w, statusForSchemaError(err), "failed to load collection")
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"collection": collection,
	})
}

func (h *SchemaHandler) requireUser(w http.ResponseWriter, r *http.Request) (auth.User, bool) {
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

func statusForSchemaError(err error) int {
	switch {
	case errors.Is(err, schema.ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, schema.ErrNotFound):
		return http.StatusNotFound
	default:
		return http.StatusBadRequest
	}
}
