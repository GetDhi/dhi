package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"dhi/internal/auth"
	"dhi/internal/automation"
	"dhi/internal/database"
	"dhi/internal/permissions"
	"dhi/internal/respond"
	"dhi/internal/schema"
	"dhi/internal/themedef"
)

type SchemaHandler struct {
	auth        *auth.Service
	automation  *automation.Service
	schema      *schema.Service
	permissions *permissions.Service
}

func NewSchemaHandler(authService *auth.Service, automationService *automation.Service, schemaService *schema.Service, permissionsService *permissions.Service) *SchemaHandler {
	return &SchemaHandler{
		auth:        authService,
		automation:  automationService,
		schema:      schemaService,
		permissions: permissionsService,
	}
}

func (h *SchemaHandler) filterCollectionsForAccess(r *http.Request, access permissions.SpaceAccess, collections []schema.Collection) []schema.Collection {
	if access.Capabilities.ManageCollections {
		return collections
	}
	roleDef, err := h.permissions.ResolveRoleDefinition(r.Context(), access.SpaceID, access.Role)
	if err != nil {
		return collections
	}
	filtered := collections[:0]
	for _, collection := range collections {
		if permissions.CollectionActionAllowed(roleDef, collection.Name, "read") ||
			permissions.CollectionActionAllowed(roleDef, collection.Name, "create") ||
			permissions.CollectionActionAllowed(roleDef, collection.Name, "update") ||
			permissions.CollectionActionAllowed(roleDef, collection.Name, "delete") {
			filtered = append(filtered, collection)
		}
	}
	return filtered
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
	for i := range spaces {
		access, err := h.permissions.ResolveUserAccess(r.Context(), user.ID, spaces[i].Slug)
		if err != nil {
			continue
		}
		spaces[i].Role = access.Role
		spaces[i].Capabilities = access.Capabilities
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

func (h *SchemaHandler) DuplicateSpace(w http.ResponseWriter, r *http.Request) {
	user, ok := requireUserActor(w, r, h.auth)
	if !ok {
		return
	}

	access, err := h.permissions.ResolveUserAccess(r.Context(), user.ID, r.PathValue("space"))
	if err != nil {
		respond.Error(w, statusForSchemaError(err), "failed to resolve space access")
		return
	}
	if !access.Capabilities.ExportData {
		respond.Error(w, http.StatusForbidden, "export access denied")
		return
	}

	var input schema.DuplicateSpaceInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	space, err := h.schema.DuplicateSpace(r.Context(), user.ID, r.PathValue("space"), input, access.Capabilities.ManageSite)
	if err != nil {
		respond.Error(w, statusForSchemaError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusCreated, map[string]any{
		"space": space,
	})
}

func (h *SchemaHandler) TransferSpacePreflight(w http.ResponseWriter, r *http.Request) {
	user, ok := requireUserActor(w, r, h.auth)
	if !ok {
		return
	}

	var input schema.SpaceTransferInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	preflight, err := h.schema.TransferSpacePreflight(r.Context(), user.ID, r.PathValue("space"), input)
	if err != nil {
		respond.Error(w, statusForSchemaError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"transfer": preflight,
	})
}

func (h *SchemaHandler) TransferSpace(w http.ResponseWriter, r *http.Request) {
	user, ok := requireUserActor(w, r, h.auth)
	if !ok {
		return
	}

	var input schema.SpaceTransferInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	space, err := h.schema.TransferSpace(r.Context(), user.ID, r.PathValue("space"), input)
	if err != nil {
		respond.Error(w, statusForSchemaError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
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
	space.Capabilities = access.Capabilities
	roleDef, err := h.permissions.ResolveRoleDefinition(r.Context(), access.SpaceID, access.Role)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to resolve role access")
		return
	}
	space.CurrentRoleScopes = roleDef.CollectionScopes

	space.PublicURL, err = h.schema.PublicWebsiteURL(r.Context(), space)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to load website address")
		return
	}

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
	if access.ReadOnly || !access.Capabilities.ManageSite {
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

	space.PublicURL, err = h.schema.PublicWebsiteURL(r.Context(), space)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to load website address")
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"space": space,
	})
	h.logAudit(access.SpaceID, access.UserID, "site.updated", "space", access.SpaceID, map[string]any{
		"site_name": space.Site.SiteName,
		"theme":     space.Site.Theme.Key,
	})
	h.emitEvent(access.SpaceID, "site.updated", automation.EventPayload("space", access.SpaceID, map[string]any{
		"site": map[string]any{
			"site_name": space.Site.SiteName,
			"theme":     space.Site.Theme.Key,
			"tagline":   space.Site.Tagline,
		},
	}))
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
	collections = h.filterCollectionsForAccess(r, access, collections)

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
	if access.ReadOnly || !access.Capabilities.ManageCollections || !access.AllowsCollection(r.PathValue("collection")) {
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
	h.logAudit(access.SpaceID, access.UserID, "collection.created", "collection", collection.ID, map[string]any{
		"name":  collection.Name,
		"label": collection.Label,
	})
	h.emitEvent(access.SpaceID, "collection.created", automation.EventPayload("collection", collection.ID, map[string]any{"collection": collection}))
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
	if !access.Capabilities.ManageCollections {
		roleDef, err := h.permissions.ResolveRoleDefinition(r.Context(), access.SpaceID, access.Role)
		if err == nil {
			name := r.PathValue("collection")
			if !permissions.CollectionActionAllowed(roleDef, name, "read") &&
				!permissions.CollectionActionAllowed(roleDef, name, "create") &&
				!permissions.CollectionActionAllowed(roleDef, name, "update") &&
				!permissions.CollectionActionAllowed(roleDef, name, "delete") {
				respond.Error(w, http.StatusForbidden, "collection access denied")
				return
			}
		}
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

func (h *SchemaHandler) UpdateCollection(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageCollections || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "collection access denied")
		return
	}

	var input schema.UpdateCollectionInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	collection, err := h.schema.UpdateCollection(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), input)
	if err != nil {
		respond.Error(w, statusForSchemaError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"collection": collection,
	})
	h.logAudit(access.SpaceID, access.UserID, "collection.updated", "collection", collection.ID, map[string]any{
		"name":  collection.Name,
		"label": collection.Label,
	})
	h.emitEvent(access.SpaceID, "collection.updated", automation.EventPayload("collection", collection.ID, map[string]any{"collection": collection}))
}

func (h *SchemaHandler) UpdateCollectionListView(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageCollections || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "collection access denied")
		return
	}

	var input schema.CollectionListViewSettings
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	collection, err := h.schema.UpdateCollectionListViewSettings(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), input)
	if err != nil {
		respond.Error(w, statusForSchemaError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"list_view":  collection.Settings.ListView,
		"collection": collection,
	})
}

func (h *SchemaHandler) GetCollectionViewPreference(w http.ResponseWriter, r *http.Request) {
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

	preference, err := h.schema.GetCollectionViewPreference(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"))
	if err != nil {
		respond.Error(w, statusForSchemaError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"preference": preference,
	})
}

func (h *SchemaHandler) UpdateCollectionViewPreference(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "collection access denied")
		return
	}

	var input schema.UpdateUserCollectionViewPreferenceInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	preference, err := h.schema.UpdateCollectionViewPreference(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection"), input)
	if err != nil {
		respond.Error(w, statusForSchemaError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"preference": preference,
	})
}

func (h *SchemaHandler) DeleteCollectionViewPreference(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "collection access denied")
		return
	}

	if err := h.schema.DeleteCollectionViewPreference(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection")); err != nil {
		respond.Error(w, statusForSchemaError(err), err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *SchemaHandler) DeleteCollection(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageCollections || !access.AllowsCollection(r.PathValue("collection")) {
		respond.Error(w, http.StatusForbidden, "collection access denied")
		return
	}

	if err := h.schema.DeleteCollection(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("collection")); err != nil {
		respond.Error(w, statusForSchemaError(err), err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
	h.logAudit(access.SpaceID, access.UserID, "collection.deleted", "collection", r.PathValue("collection"), map[string]any{})
	h.emitEvent(access.SpaceID, "collection.deleted", automation.EventPayload("collection", r.PathValue("collection"), map[string]any{
		"collection": map[string]any{"name": r.PathValue("collection")},
	}))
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
	if !access.Capabilities.ManageDomains {
		respond.Error(w, http.StatusForbidden, "domain access denied")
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
	if access.ReadOnly || !access.Capabilities.ManageDomains {
		respond.Error(w, http.StatusForbidden, "domain access denied")
		return
	}
	var input schema.CreateDomainInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.auth.ValidateWebsiteHostname(input.Domain); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	domain, err := h.schema.CreateDomain(r.Context(), access.UserID, r.PathValue("space"), input)
	if err != nil {
		respond.Error(w, statusForSchemaError(err), err.Error())
		return
	}
	respond.JSON(w, http.StatusCreated, map[string]any{"domain": domain})
	h.logAudit(access.SpaceID, access.UserID, "domain.created", "domain", domain.ID, map[string]any{
		"domain":     domain.Domain,
		"is_primary": domain.IsPrimary,
	})
	h.emitEvent(access.SpaceID, "domain.created", automation.EventPayload("domain", domain.ID, map[string]any{"domain": domain}))
}

func (h *SchemaHandler) UpdateDomain(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageDomains {
		respond.Error(w, http.StatusForbidden, "domain access denied")
		return
	}
	var input schema.UpdateDomainInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	domain, err := h.schema.UpdateDomain(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("domain"), input)
	if err != nil {
		respond.Error(w, statusForSchemaError(err), err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"domain": domain})
}

func (h *SchemaHandler) DeleteDomain(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageDomains {
		respond.Error(w, http.StatusForbidden, "domain access denied")
		return
	}
	if err := h.schema.DeleteDomain(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("domain")); err != nil {
		respond.Error(w, statusForSchemaError(err), err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *SchemaHandler) VerifyDomain(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageDomains {
		respond.Error(w, http.StatusForbidden, "domain access denied")
		return
	}
	domain, err := h.schema.VerifyDomain(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("domain"))
	if err != nil {
		respond.Error(w, statusForSchemaError(err), err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"domain": domain})
}

func (h *SchemaHandler) RefreshDomainHealth(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageDomains {
		respond.Error(w, http.StatusForbidden, "domain access denied")
		return
	}
	domain, err := h.schema.RefreshDomainHealth(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("domain"))
	if err != nil {
		respond.Error(w, statusForSchemaError(err), err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"domain": domain})
}

func (h *SchemaHandler) ExportSpace(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ExportData {
		respond.Error(w, http.StatusForbidden, "export access denied")
		return
	}
	exported, err := h.schema.ExportSpace(r.Context(), access.UserID, r.PathValue("space"), access.Capabilities.ManageSite)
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

func (h *SchemaHandler) ValidateImportSpace(w http.ResponseWriter, r *http.Request) {
	user, ok := requireUserActor(w, r, h.auth)
	if !ok || user.ID == "" {
		return
	}
	var input schema.ImportSpaceInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	result := h.schema.ValidateImport(input)
	respond.JSON(w, http.StatusOK, map[string]any{"validation": result})
}

func statusForSchemaError(err error) int {
	if database.UniqueFieldViolation(err) != nil {
		return http.StatusConflict
	}
	switch {
	case errors.Is(err, schema.ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, schema.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, schema.ErrConflict):
		return http.StatusConflict
	default:
		return http.StatusBadRequest
	}
}

func (h *SchemaHandler) logAudit(spaceID, actorID, action, resourceType, resourceID string, details map[string]any) {
	if h.automation == nil {
		return
	}
	_ = h.automation.LogAudit(context.Background(), spaceID, actorID, action, resourceType, resourceID, details)
}

func (h *SchemaHandler) emitEvent(spaceID, name string, data map[string]any) {
	if h.automation == nil || spaceID == "" {
		return
	}
	h.automation.EmitEvent(context.Background(), automation.Event{
		Name:      name,
		Timestamp: time.Now().UTC(),
		SpaceID:   spaceID,
		Data:      data,
	})
}

func (h *SchemaHandler) AppearanceManifest(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ManageSite {
		respond.Error(w, 403, "site settings access denied")
		return
	}
	respond.JSON(w, 200, map[string]any{"themes": themedef.List()})
}
func (h *SchemaHandler) AppearancePreview(render func(http.ResponseWriter, *http.Request, schema.Space, string, bool)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, ok := requireActor(w, r, h.auth, h.permissions)
		if !ok {
			return
		}
		access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
		if !ok {
			return
		}
		if !access.Capabilities.ManageSite {
			respond.Error(w, 403, "site settings access denied")
			return
		}
		space, err := h.schema.GetSpace(r.Context(), access.UserID, r.PathValue("space"))
		if err != nil {
			respond.Error(w, statusForSchemaError(err), "Unable to load publication")
			return
		}
		var input struct {
			Site          schema.SiteSettings `json:"site"`
			Path          string              `json:"path"`
			SampleContent bool                `json:"sample_content"`
		}
		if err := decodeJSON(r, &input); err != nil {
			respond.Error(w, 400, err.Error())
			return
		}
		next, err := schema.ValidateSiteSettings(input.Site, space.Site)
		if err != nil {
			respond.Error(w, 400, err.Error())
			return
		}
		space.Site = next
		render(w, r, space, input.Path, input.SampleContent)
	}
}

func (h *SchemaHandler) UpgradeBlog(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageSite || !access.Capabilities.ManageCollections {
		respond.Error(w, 403, "site and collection management access required")
		return
	}
	if actor.APIKey != nil && len(access.AllowedCollections) > 0 {
		respond.Error(w, 403, "blog setup requires an unrestricted collection manager")
		return
	}

	if err := h.schema.UpgradeBlog(r.Context(), access.UserID, r.PathValue("space")); err != nil {
		respond.Error(w, statusForSchemaError(err), err.Error())
		return
	}
	h.logAudit(access.SpaceID, access.UserID, "blog.upgraded", "space", access.SpaceID, nil)
	respond.JSON(w, 200, map[string]bool{"ok": true})
}
