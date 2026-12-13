package api

import (
	"errors"
	"net/http"
	"strings"

	"dhi/internal/auth"
	"dhi/internal/automation"
	"dhi/internal/extensions"
	"dhi/internal/extensionspec"
	"dhi/internal/permissions"
	"dhi/internal/respond"
)

type ExtensionsHandler struct {
	auth        *auth.Service
	automation  *automation.Service
	extensions  *extensions.Service
	permissions *permissions.Service
}

func NewExtensionsHandler(authService *auth.Service, automationService *automation.Service, extensionsService *extensions.Service, permissionsService *permissions.Service) *ExtensionsHandler {
	return &ExtensionsHandler{
		auth:        authService,
		automation:  automationService,
		extensions:  extensionsService,
		permissions: permissionsService,
	}
}

func (h *ExtensionsHandler) List(w http.ResponseWriter, r *http.Request) {
	access, ok := h.requireAccess(w, r)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin {
		respond.Error(w, http.StatusForbidden, "extensions access denied")
		return
	}
	items, err := h.extensions.List(r.Context(), r.PathValue("space"))
	if err != nil {
		respond.Error(w, statusForExtensionError(err), "failed to load extensions")
		return
	}
	if !access.Capabilities.ManageSite {
		items = redactExtensionSecrets(items)
	}
	respond.JSON(w, http.StatusOK, map[string]any{"extensions": items})
}

func redactExtensionSecrets(items []extensions.Installed) []extensions.Installed {
	redacted := make([]extensions.Installed, 0, len(items))
	for _, item := range items {
		next := item
		next.Settings = cloneExtensionSettings(item.Settings)
		if item.Unavailable {
			next.Settings = nil
		}
		next.SettingsFields = append([]extensionspec.SettingField(nil), item.SettingsFields...)
		for i, field := range next.SettingsFields {
			if !field.Secret {
				continue
			}
			next.SettingsFields[i].Default = nil
			if _, exists := next.Settings[field.Key]; exists {
				next.Settings[field.Key] = ""
			}
		}
		redacted = append(redacted, next)
	}
	return redacted
}

func cloneExtensionSettings(input map[string]any) map[string]any {
	if len(input) == 0 {
		return nil
	}
	out := make(map[string]any, len(input))
	for key, value := range input {
		out[key] = value
	}
	return out
}

func (h *ExtensionsHandler) Install(w http.ResponseWriter, r *http.Request) {
	access, ok := h.requireWriteAccess(w, r)
	if !ok {
		return
	}
	var input struct {
		Settings map[string]any `json:"settings"`
	}
	if r.ContentLength != 0 {
		if err := decodeJSON(r, &input); err != nil {
			respond.Error(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	item, err := h.extensions.Install(r.Context(), r.PathValue("space"), r.PathValue("extension"), input.Settings)
	if err != nil {
		respond.Error(w, statusForExtensionError(err), extensionErrorMessage(err))
		return
	}
	_ = h.automation.LogAudit(r.Context(), access.SpaceID, access.UserID, "extension.installed", "extension", item.Key, map[string]any{"name": item.Name, "version": item.Version})
	respond.JSON(w, http.StatusCreated, map[string]any{"extension": item})
}

func (h *ExtensionsHandler) Update(w http.ResponseWriter, r *http.Request) {
	access, ok := h.requireWriteAccess(w, r)
	if !ok {
		return
	}
	var input extensions.UpdateInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	item, err := h.extensions.Update(r.Context(), r.PathValue("space"), r.PathValue("extension"), input)
	if err != nil {
		respond.Error(w, statusForExtensionError(err), extensionErrorMessage(err))
		return
	}
	_ = h.automation.LogAudit(r.Context(), access.SpaceID, access.UserID, "extension.updated", "extension", item.Key, map[string]any{"name": item.Name, "enabled": item.Enabled})
	respond.JSON(w, http.StatusOK, map[string]any{"extension": item})
}

func (h *ExtensionsHandler) Delete(w http.ResponseWriter, r *http.Request) {
	access, ok := h.requireWriteAccess(w, r)
	if !ok {
		return
	}
	if err := h.extensions.Uninstall(r.Context(), r.PathValue("space"), r.PathValue("extension")); err != nil {
		respond.Error(w, statusForExtensionError(err), extensionErrorMessage(err))
		return
	}
	_ = h.automation.LogAudit(r.Context(), access.SpaceID, access.UserID, "extension.uninstalled", "extension", r.PathValue("extension"), map[string]any{})
	respond.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *ExtensionsHandler) requireAccess(w http.ResponseWriter, r *http.Request) (permissions.SpaceAccess, bool) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return permissions.SpaceAccess{}, false
	}
	return resolveSpaceAccess(w, r, h.permissions, actor)
}

func (h *ExtensionsHandler) requireWriteAccess(w http.ResponseWriter, r *http.Request) (permissions.SpaceAccess, bool) {
	access, ok := h.requireAccess(w, r)
	if !ok {
		return permissions.SpaceAccess{}, false
	}
	if access.ReadOnly || !access.Capabilities.ManageSite {
		respond.Error(w, http.StatusForbidden, "extension management access denied")
		return permissions.SpaceAccess{}, false
	}
	return access, true
}

func statusForExtensionError(err error) int {
	switch {
	case errors.Is(err, extensions.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, extensions.ErrInstalled), errors.Is(err, extensions.ErrInUse), errors.Is(err, extensions.ErrInvalid):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

func extensionErrorMessage(err error) string {
	for _, kind := range []error{extensions.ErrInUse, extensions.ErrInvalid} {
		if errors.Is(err, kind) {
			return strings.TrimPrefix(err.Error(), kind.Error()+": ")
		}
	}
	return err.Error()
}
