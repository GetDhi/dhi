package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"dhi/internal/auth"
	"dhi/internal/automation"
	"dhi/internal/permissions"
	"dhi/internal/respond"
)

type PermissionsHandler struct {
	auth        *auth.Service
	automation  *automation.Service
	permissions *permissions.Service
}

func NewPermissionsHandler(authService *auth.Service, automationService *automation.Service, permissionsService *permissions.Service) *PermissionsHandler {
	return &PermissionsHandler{
		auth:        authService,
		automation:  automationService,
		permissions: permissionsService,
	}
}

func (h *PermissionsHandler) actorRoleDefinition(r *http.Request, access permissions.SpaceAccess) (permissions.RoleDefinition, error) {
	return h.permissions.ResolveRoleDefinition(r.Context(), access.SpaceID, access.Role)
}

func (h *PermissionsHandler) ListRoles(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	roles, err := h.permissions.ListRoles(r.Context(), access.SpaceID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to list roles")
		return
	}
	actorRole, err := h.actorRoleDefinition(r, access)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to resolve role access")
		return
	}
	assignable := []string{}
	for _, role := range roles {
		if permissions.CanGrantRole(actorRole, role) {
			assignable = append(assignable, role.Name)
		}
	}
	respond.JSON(w, http.StatusOK, map[string]any{"roles": roles, "assignable_roles": assignable})
}

func (h *PermissionsHandler) CreateRole(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageRoles {
		respond.Error(w, http.StatusForbidden, "role access denied")
		return
	}
	var input permissions.CreateRoleInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	actorRole, err := h.actorRoleDefinition(r, access)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to resolve role access")
		return
	}
	role, err := h.permissions.CreateRole(r.Context(), access.SpaceID, actorRole, input)
	if err != nil {
		switch {
		case errors.Is(err, permissions.ErrForbidden):
			respond.Error(w, http.StatusForbidden, "role access denied")
		case errors.Is(err, permissions.ErrRoleExists):
			respond.Error(w, http.StatusConflict, err.Error())
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	respond.JSON(w, http.StatusCreated, map[string]any{"role": role})
	h.emitEvent(access.SpaceID, "role.created", automation.EventPayload("role", role.Name, map[string]any{
		"role": map[string]any{
			"name":         role.Name,
			"label":        role.Label,
			"description":  role.Description,
			"is_system":    role.IsSystem,
			"capabilities": role.Capabilities,
		},
	}))
}

func (h *PermissionsHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageRoles {
		respond.Error(w, http.StatusForbidden, "role access denied")
		return
	}
	var input permissions.UpdateRoleInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	actorRole, err := h.actorRoleDefinition(r, access)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to resolve role access")
		return
	}
	role, err := h.permissions.UpdateRole(r.Context(), access.SpaceID, r.PathValue("role"), actorRole, input)
	if err != nil {
		switch {
		case errors.Is(err, permissions.ErrNotFound):
			respond.Error(w, http.StatusNotFound, "role not found")
		case errors.Is(err, permissions.ErrForbidden):
			respond.Error(w, http.StatusForbidden, "You can only grant permissions and collection access available to your role.")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"role": role})
	h.emitEvent(access.SpaceID, "role.updated", automation.EventPayload("role", role.Name, map[string]any{
		"role": map[string]any{
			"name":         role.Name,
			"label":        role.Label,
			"description":  role.Description,
			"is_system":    role.IsSystem,
			"capabilities": role.Capabilities,
		},
	}))
}

func (h *PermissionsHandler) DeleteRole(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageRoles {
		respond.Error(w, http.StatusForbidden, "role access denied")
		return
	}
	actorRole, err := h.actorRoleDefinition(r, access)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to resolve access")
		return
	}
	if err := h.permissions.DeleteRole(r.Context(), access.SpaceID, r.PathValue("role"), actorRole); err != nil {
		switch {
		case errors.Is(err, permissions.ErrNotFound):
			respond.Error(w, http.StatusNotFound, "role not found")
		case errors.Is(err, permissions.ErrForbidden):
			respond.Error(w, http.StatusForbidden, "access denied")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	respond.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	h.emitEvent(access.SpaceID, "role.deleted", automation.EventPayload("role", r.PathValue("role"), map[string]any{
		"role": map[string]any{"name": r.PathValue("role")},
	}))
}

func (h *PermissionsHandler) UpdateRoleScopes(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageRoles {
		respond.Error(w, http.StatusForbidden, "role access denied")
		return
	}
	var input permissions.UpdateRoleScopesInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	actorRole, err := h.actorRoleDefinition(r, access)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to resolve role access")
		return
	}
	role, err := h.permissions.UpdateRoleScopes(r.Context(), access.SpaceID, r.PathValue("role"), actorRole, input)
	if err != nil {
		switch {
		case errors.Is(err, permissions.ErrNotFound):
			respond.Error(w, http.StatusNotFound, "role not found")
		case errors.Is(err, permissions.ErrForbidden):
			respond.Error(w, http.StatusForbidden, "You can only grant permissions and collection access available to your role.")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"role": role})
	h.emitEvent(access.SpaceID, "role.scopes_updated", automation.EventPayload("role", role.Name, map[string]any{
		"role": map[string]any{
			"name":              role.Name,
			"collection_scopes": role.CollectionScopes,
		},
	}))
}

func (h *PermissionsHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ManageMembers {
		respond.Error(w, http.StatusForbidden, "member access denied")
		return
	}

	members, err := h.permissions.ListMembers(r.Context(), access.SpaceID, access.UserID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to list members")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{
		"members": members,
	})
}

func (h *PermissionsHandler) GetMFAPolicy(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ManageMembers {
		respond.Error(w, http.StatusForbidden, "member access denied")
		return
	}

	policy, err := h.permissions.GetMFAPolicy(r.Context(), access.SpaceID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to load 2fa policy")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"policy": policy})
}

func (h *PermissionsHandler) UpdateMFAPolicy(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageMembers {
		respond.Error(w, http.StatusForbidden, "member access denied")
		return
	}

	var input permissions.UpdateMFAPolicyInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	policy, err := h.permissions.UpdateMFAPolicy(r.Context(), access.SpaceID, input)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"policy": policy})
}

func (h *PermissionsHandler) UpdateMemberMFAOverride(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageMembers {
		respond.Error(w, http.StatusForbidden, "member access denied")
		return
	}

	var input permissions.UpdateMemberMFAOverrideInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.permissions.UpdateMemberMFAOverride(r.Context(), access.SpaceID, r.PathValue("member"), input); err != nil {
		switch {
		case errors.Is(err, permissions.ErrNotFound):
			respond.Error(w, http.StatusNotFound, "member not found")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	respond.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *PermissionsHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageMembers {
		respond.Error(w, http.StatusForbidden, "member access denied")
		return
	}

	var input permissions.AddMemberInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	actorRole, err := h.actorRoleDefinition(r, access)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to resolve member access")
		return
	}
	member, err := h.permissions.AddMember(r.Context(), access.SpaceID, actorRole, input)
	if err != nil {
		switch {
		case errors.Is(err, permissions.ErrForbidden):
			respond.Error(w, http.StatusForbidden, "member access denied")
		case errors.Is(err, permissions.ErrMemberExists):
			respond.Error(w, http.StatusConflict, err.Error())
		case errors.Is(err, permissions.ErrNotFound):
			respond.Error(w, http.StatusNotFound, "No account with this email exists in this organization.")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	respond.JSON(w, http.StatusCreated, map[string]any{
		"member": member,
	})
	h.emitEvent(access.SpaceID, "member.added", automation.EventPayload("member", member.UserID, map[string]any{
		"member": map[string]any{
			"user_id": member.UserID,
			"email":   member.Email,
			"name":    member.Name,
			"role":    member.Role,
		},
	}))
}

func (h *PermissionsHandler) UpdateMemberRole(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageMembers {
		respond.Error(w, http.StatusForbidden, "member access denied")
		return
	}

	var input permissions.UpdateMemberRoleInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	actorRole, err := h.actorRoleDefinition(r, access)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to resolve member access")
		return
	}
	if err := h.permissions.UpdateMemberRole(r.Context(), access.SpaceID, r.PathValue("member"), actorRole, input); err != nil {
		switch {
		case errors.Is(err, permissions.ErrForbidden):
			respond.Error(w, http.StatusForbidden, "member access denied")
		case errors.Is(err, permissions.ErrNotFound):
			respond.Error(w, http.StatusNotFound, "member not found")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	respond.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	h.emitEvent(access.SpaceID, "member.role_updated", automation.EventPayload("member", r.PathValue("member"), map[string]any{
		"member": map[string]any{
			"user_id": r.PathValue("member"),
			"role":    input.Role,
		},
	}))
}

func (h *PermissionsHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageMembers {
		respond.Error(w, http.StatusForbidden, "member access denied")
		return
	}
	actorRole, err := h.actorRoleDefinition(r, access)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to resolve member access")
		return
	}
	if err := h.permissions.RemoveMember(r.Context(), access.SpaceID, r.PathValue("member"), actorRole); err != nil {
		switch {
		case errors.Is(err, permissions.ErrForbidden):
			respond.Error(w, http.StatusForbidden, "This membership cannot be removed with your permissions.")
		case errors.Is(err, permissions.ErrNotFound):
			respond.Error(w, http.StatusNotFound, "member not found")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	respond.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	h.emitEvent(access.SpaceID, "member.removed", automation.EventPayload("member", r.PathValue("member"), map[string]any{
		"member": map[string]any{"user_id": r.PathValue("member")},
	}))
}

func (h *PermissionsHandler) ListAPIKeys(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ManageAPIKeys {
		respond.Error(w, http.StatusForbidden, "api key access denied")
		return
	}

	keys, err := h.permissions.ListAPIKeys(r.Context(), access.SpaceID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to list api keys")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{
		"api_keys": keys,
	})
}

func (h *PermissionsHandler) CreateAPIKey(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageAPIKeys {
		respond.Error(w, http.StatusForbidden, "api key access denied")
		return
	}

	var input permissions.CreateAPIKeyInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	actorRole, err := h.actorRoleDefinition(r, access)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to resolve api key access")
		return
	}
	// A collection-restricted key cannot mint a key with broader collection access.
	if len(access.AllowedCollections) > 0 {
		if len(input.AllowedCollections) == 0 {
			input.AllowedCollections = append([]string{}, access.AllowedCollections...)
		}
		for _, name := range input.AllowedCollections {
			if !access.AllowsCollection(strings.ToLower(strings.TrimSpace(name))) {
				respond.Error(w, http.StatusForbidden, "collection access denied")
				return
			}
		}
	}
	key, err := h.permissions.CreateAPIKey(r.Context(), access.SpaceID, access.UserID, actorRole, input)
	if err != nil {
		switch {
		case errors.Is(err, permissions.ErrForbidden):
			respond.Error(w, http.StatusForbidden, "api key access denied")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	respond.JSON(w, http.StatusCreated, map[string]any{
		"api_key": key,
	})
	h.emitEvent(access.SpaceID, "api_key.created", automation.EventPayload("api_key", key.ID, map[string]any{
		"api_key": map[string]any{
			"id":                  key.ID,
			"name":                key.Name,
			"role":                key.Role,
			"read_only":           key.ReadOnly,
			"allowed_collections": key.AllowedCollections,
			"expires_at":          key.ExpiresAt,
		},
	}))
}

func (h *PermissionsHandler) RevokeAPIKey(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageAPIKeys {
		respond.Error(w, http.StatusForbidden, "api key access denied")
		return
	}
	actorRole, err := h.actorRoleDefinition(r, access)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to resolve access")
		return
	}
	if err := h.permissions.RevokeAPIKey(r.Context(), access.SpaceID, r.PathValue("key"), actorRole); err != nil {
		switch {
		case errors.Is(err, permissions.ErrNotFound):
			respond.Error(w, http.StatusNotFound, "api key not found")
		case errors.Is(err, permissions.ErrForbidden):
			respond.Error(w, http.StatusForbidden, "access denied")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	respond.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	h.emitEvent(access.SpaceID, "api_key.revoked", automation.EventPayload("api_key", r.PathValue("key"), map[string]any{
		"api_key": map[string]any{"id": r.PathValue("key")},
	}))
}

func (h *PermissionsHandler) emitEvent(spaceID, name string, data map[string]any) {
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
