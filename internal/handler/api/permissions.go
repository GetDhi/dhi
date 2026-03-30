package api

import (
	"errors"
	"net/http"

	"dhi/internal/auth"
	"dhi/internal/permissions"
	"dhi/internal/respond"
)

type PermissionsHandler struct {
	auth        *auth.Service
	permissions *permissions.Service
}

func NewPermissionsHandler(authService *auth.Service, permissionsService *permissions.Service) *PermissionsHandler {
	return &PermissionsHandler{
		auth:        authService,
		permissions: permissionsService,
	}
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
	respond.JSON(w, http.StatusOK, map[string]any{
		"roles": roles,
	})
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
	if access.ReadOnly || !permissions.CanManageRoles(access.Role) {
		respond.Error(w, http.StatusForbidden, "role access denied")
		return
	}
	var input permissions.CreateRoleInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	role, err := h.permissions.CreateRole(r.Context(), access.SpaceID, input)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.JSON(w, http.StatusCreated, map[string]any{"role": role})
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
	if access.ReadOnly || !permissions.CanManageRoles(access.Role) {
		respond.Error(w, http.StatusForbidden, "role access denied")
		return
	}
	var input permissions.UpdateRoleInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	role, err := h.permissions.UpdateRole(r.Context(), access.SpaceID, r.PathValue("role"), input)
	if err != nil {
		switch {
		case errors.Is(err, permissions.ErrNotFound):
			respond.Error(w, http.StatusNotFound, "role not found")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"role": role})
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
	if access.ReadOnly || !permissions.CanManageRoles(access.Role) {
		respond.Error(w, http.StatusForbidden, "role access denied")
		return
	}
	if err := h.permissions.DeleteRole(r.Context(), access.SpaceID, r.PathValue("role")); err != nil {
		switch {
		case errors.Is(err, permissions.ErrNotFound):
			respond.Error(w, http.StatusNotFound, "role not found")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	respond.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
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
	if !permissions.CanManageMembers(access.Role) {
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

func (h *PermissionsHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !permissions.CanManageMembers(access.Role) {
		respond.Error(w, http.StatusForbidden, "member access denied")
		return
	}

	var input permissions.AddMemberInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	member, err := h.permissions.AddMember(r.Context(), access.SpaceID, input)
	if err != nil {
		switch {
		case errors.Is(err, permissions.ErrNotFound):
			respond.Error(w, http.StatusNotFound, "user not found")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	respond.JSON(w, http.StatusCreated, map[string]any{
		"member": member,
	})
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
	if access.ReadOnly || !permissions.CanManageMembers(access.Role) {
		respond.Error(w, http.StatusForbidden, "member access denied")
		return
	}

	var input permissions.UpdateMemberRoleInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.permissions.UpdateMemberRole(r.Context(), access.SpaceID, r.PathValue("member"), input); err != nil {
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

func (h *PermissionsHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !permissions.CanManageMembers(access.Role) {
		respond.Error(w, http.StatusForbidden, "member access denied")
		return
	}
	if err := h.permissions.RemoveMember(r.Context(), access.SpaceID, r.PathValue("member")); err != nil {
		switch {
		case errors.Is(err, permissions.ErrForbidden):
			respond.Error(w, http.StatusForbidden, "owner membership cannot be removed")
		case errors.Is(err, permissions.ErrNotFound):
			respond.Error(w, http.StatusNotFound, "member not found")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	respond.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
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
	if !permissions.CanManageAPIKeys(access.Role) {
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
	if access.ReadOnly || !permissions.CanManageAPIKeys(access.Role) {
		respond.Error(w, http.StatusForbidden, "api key access denied")
		return
	}

	var input permissions.CreateAPIKeyInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	key, err := h.permissions.CreateAPIKey(r.Context(), access.SpaceID, access.UserID, input)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.JSON(w, http.StatusCreated, map[string]any{
		"api_key": key,
	})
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
	if access.ReadOnly || !permissions.CanManageAPIKeys(access.Role) {
		respond.Error(w, http.StatusForbidden, "api key access denied")
		return
	}
	if err := h.permissions.RevokeAPIKey(r.Context(), access.SpaceID, r.PathValue("key")); err != nil {
		switch {
		case errors.Is(err, permissions.ErrNotFound):
			respond.Error(w, http.StatusNotFound, "api key not found")
		default:
			respond.Error(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	respond.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
