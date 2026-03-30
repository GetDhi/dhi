package api

import (
	"errors"
	"net/http"

	"dhi/internal/auth"
	"dhi/internal/permissions"
	"dhi/internal/respond"
	"dhi/internal/schema"
)

type SchemaHandler struct {
	auth        *auth.Service
	schema      *schema.Service
	permissions *permissions.Service
}

func NewSchemaHandler(authService *auth.Service, schemaService *schema.Service, permissionsService *permissions.Service) *SchemaHandler {
	return &SchemaHandler{
		auth:        authService,
		schema:      schemaService,
		permissions: permissionsService,
	}
}

func (h *SchemaHandler) ListSpaces(w http.ResponseWriter, r *http.Request) {
	user, ok := requireUserActor(w, r, h.auth)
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
	user, ok := requireUserActor(w, r, h.auth)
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

func (h *SchemaHandler) ListTemplates(w http.ResponseWriter, r *http.Request) {
	respond.JSON(w, http.StatusOK, map[string]any{
		"templates": h.schema.ListTemplates(),
	})
}

func (h *SchemaHandler) GetSpace(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}

	space, err := h.schema.GetSpace(r.Context(), access.UserID, r.PathValue("space"))
	if err != nil {
		respond.Error(w, statusForSchemaError(err), "failed to load space")
		return
	}
	space.Role = access.Role
	space.Capabilities = permissions.CapabilitiesFor(access.Role)

	respond.JSON(w, http.StatusOK, map[string]any{
		"space": space,
	})
}

func (h *SchemaHandler) UpdateSite(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !permissions.CanManageSite(access.Role) {
		respond.Error(w, http.StatusForbidden, "site settings access denied")
		return
	}

	var input schema.UpdateSiteInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	space, err := h.schema.UpdateSite(r.Context(), access.UserID, r.PathValue("space"), input)
	if err != nil {
		respond.Error(w, statusForSchemaError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"space": space,
	})
}

func (h *SchemaHandler) ListCollections(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}

	collections, err := h.schema.ListCollections(r.Context(), access.UserID, r.PathValue("space"))
	if err != nil {
		respond.Error(w, statusForSchemaError(err), "failed to list collections")
		return
	}

	if actor.APIKey != nil && len(access.AllowedCollections) > 0 {
		filtered := collections[:0]
		for _, collection := range collections {
			if access.AllowsCollection(collection.Name) {
				filtered = append(filtered, collection)
			}
		}
		collections = filtered
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"collections": collections,
	})
}

func (h *SchemaHandler) CreateCollection(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !permissions.CanManageCollections(access.Role) {
		respond.Error(w, http.StatusForbidden, "collection access denied")
		return
	}

	var input schema.CreateCollectionInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	collection, err := h.schema.CreateCollection(r.Context(), access.UserID, r.PathValue("space"), input)
	if err != nil {
		respond.Error(w, statusForSchemaError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusCreated, map[string]any{
		"collection": collection,
	})
}

func (h *SchemaHandler) GetCollection(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "collection access denied")
		return
	}

	collection, err := h.schema.GetCollection(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"))
	if err != nil {
		respond.Error(w, statusForSchemaError(err), "failed to load collection")
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"collection": collection,
	})
}

func (h *SchemaHandler) ListDomains(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	domains, err := h.schema.ListDomains(r.Context(), access.UserID, r.PathValue("space"))
	if err != nil {
		respond.Error(w, statusForSchemaError(err), "failed to list domains")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"domains": domains})
}

func (h *SchemaHandler) CreateDomain(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !permissions.CanManageSite(access.Role) {
		respond.Error(w, http.StatusForbidden, "domain access denied")
		return
	}
	var input schema.CreateDomainInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	domain, err := h.schema.CreateDomain(r.Context(), access.UserID, r.PathValue("space"), input)
	if err != nil {
		respond.Error(w, statusForSchemaError(err), err.Error())
		return
	}
	respond.JSON(w, http.StatusCreated, map[string]any{"domain": domain})
}

func (h *SchemaHandler) ExportSpace(w http.ResponseWriter, r *http.Request) {
	user, ok := requireUserActor(w, r, h.auth)
	if !ok {
		return
	}
	exported, err := h.schema.ExportSpace(r.Context(), user.ID, r.PathValue("space"))
	if err != nil {
		respond.Error(w, statusForSchemaError(err), "failed to export space")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"export": exported})
}

func (h *SchemaHandler) ImportSpace(w http.ResponseWriter, r *http.Request) {
	user, ok := requireUserActor(w, r, h.auth)
	if !ok {
		return
	}
	var input schema.ImportSpaceInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	space, err := h.schema.ImportSpace(r.Context(), user.ID, input)
	if err != nil {
		respond.Error(w, statusForSchemaError(err), err.Error())
		return
	}
	respond.JSON(w, http.StatusCreated, map[string]any{"space": space})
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
