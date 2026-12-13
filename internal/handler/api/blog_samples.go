package api

import (
	"dhi/internal/blogsamples"
	"dhi/internal/permissions"
	"dhi/internal/respond"
	"net/http"
)

func (h *SchemaHandler) AddBlogSamples(service *blogsamples.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, ok := requireActor(w, r, h.auth, h.permissions)
		if !ok {
			return
		}
		access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
		if !ok {
			return
		}
		caps := access.Capabilities
		if access.ReadOnly || !caps.ManageSite || !caps.ManageCollections || !caps.ManageEntries || !caps.ManageAssets || (actor.APIKey != nil && len(access.AllowedCollections) > 0) {
			respond.Error(w, 403, "site, collection, content, and media management access required")
			return
		}
		var input struct {
			Status string `json:"status"`
		}
		if err := decodeJSON(r, &input); err != nil {
			respond.Error(w, 400, err.Error())
			return
		}
		if input.Status == "" {
			input.Status = "draft"
		}
		if input.Status != "draft" && input.Status != "published" {
			respond.Error(w, 400, "choose drafts or published samples")
			return
		}
		if input.Status == "published" && !caps.PublishEntries {
			respond.Error(w, 403, "publishing access required")
			return
		}
		space, err := h.schema.GetSpace(r.Context(), access.UserID, r.PathValue("space"))
		if err != nil {
			respond.Error(w, statusForSchemaError(err), "Unable to load publication")
			return
		}
		role, err := h.permissions.ResolveRoleDefinition(r.Context(), access.SpaceID, access.Role)
		if err != nil {
			respond.Error(w, 500, "Unable to check collection access")
			return
		}
		for _, name := range []string{"authors", "topics", space.Site.Collections.Posts, space.Site.Collections.Pages} {
			if !permissions.CollectionActionAllowed(role, name, "create") {
				respond.Error(w, 403, "sample content requires creation access to its collections")
				return
			}
		}
		result, err := service.Add(r.Context(), access.UserID, space.Slug, access.Role, input.Status)
		if err != nil {
			respond.JSON(w, 400, map[string]any{"error": err.Error(), "result": result})
			return
		}
		h.logAudit(access.SpaceID, access.UserID, "blog.samples_added", "space", access.SpaceID, map[string]any{"added": result.Added, "existing": result.Existing, "status": result.Status})
		respond.JSON(w, 200, map[string]any{"result": result})
	}
}
