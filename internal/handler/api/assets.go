package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"dhi/internal/assets"
	"dhi/internal/auth"
	"dhi/internal/automation"
	"dhi/internal/config"
	"dhi/internal/permissions"
	"dhi/internal/respond"
)

type AssetsHandler struct {
	auth          *auth.Service
	assets        *assets.Service
	automation    *automation.Service
	permissions   *permissions.Service
	maxUploadSize int64
}

func NewAssetsHandler(authService *auth.Service, assetService *assets.Service, automationService *automation.Service, permissionsService *permissions.Service, cfg config.AssetsConfig) *AssetsHandler {
	return &AssetsHandler{
		auth:          authService,
		assets:        assetService,
		automation:    automationService,
		permissions:   permissionsService,
		maxUploadSize: cfg.MaxUploadSize,
	}
}

func (h *AssetsHandler) List(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin {
		respond.Error(w, http.StatusForbidden, "asset access denied")
		return
	}

	items, err := h.assets.List(r.Context(), access.UserID, r.PathValue("space"))
	if err != nil {
		respond.Error(w, statusForAssetError(err), "failed to list assets")
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"assets": items,
	})
}

func (h *AssetsHandler) Create(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageAssets {
		respond.Error(w, http.StatusForbidden, "asset access denied")
		return
	}

	if err := r.ParseMultipartForm(h.maxUploadSize); err != nil {
		respond.Error(w, http.StatusBadRequest, "failed to parse upload form")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		respond.Error(w, http.StatusBadRequest, "file is required")
		return
	}
	defer file.Close()

	asset, err := h.assets.Upload(
		r.Context(),
		access.UserID,
		r.PathValue("space"),
		file,
		header.Filename,
		r.FormValue("folder_path"),
		r.FormValue("original_name"),
	)
	if err != nil {
		respond.Error(w, statusForAssetError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusCreated, map[string]any{
		"asset": asset,
	})
	h.logAudit(access.SpaceID, access.UserID, "asset.created", "asset", asset.ID, map[string]any{
		"filename": asset.Filename,
		"url":      asset.URL,
	})
	h.emitEvent(access.SpaceID, "asset.created", automation.EventPayload("asset", asset.ID, map[string]any{"asset": asset}))
}

func (h *AssetsHandler) Update(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageAssets {
		respond.Error(w, http.StatusForbidden, "asset access denied")
		return
	}

	var input assets.UpdateAssetInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	asset, err := h.assets.Update(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("asset"), input)
	if err != nil {
		respond.Error(w, statusForAssetError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"asset": asset,
	})
	h.logAudit(access.SpaceID, access.UserID, "asset.updated", "asset", asset.ID, map[string]any{
		"filename":  asset.Filename,
		"alt_text":  asset.AltText,
		"folder":    asset.FolderPath,
		"file_name": asset.OriginalName,
	})
	h.emitEvent(access.SpaceID, "asset.updated", automation.EventPayload("asset", asset.ID, map[string]any{"asset": asset}))
}

func (h *AssetsHandler) Delete(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if access.ReadOnly || !access.Capabilities.ManageAssets {
		respond.Error(w, http.StatusForbidden, "asset access denied")
		return
	}

	existing, err := h.assets.Get(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("asset"))
	if err != nil {
		respond.Error(w, statusForAssetError(err), "failed to load asset")
		return
	}

	if err := h.assets.Delete(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("asset")); err != nil {
		respond.Error(w, statusForAssetError(err), err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
	h.logAudit(access.SpaceID, access.UserID, "asset.deleted", "asset", r.PathValue("asset"), map[string]any{})
	h.emitEvent(access.SpaceID, "asset.deleted", automation.EventPayload("asset", existing.ID, map[string]any{"asset": existing}))
}

func (h *AssetsHandler) Get(w http.ResponseWriter, r *http.Request) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return
	}
	if !access.Capabilities.ReadAdmin {
		respond.Error(w, http.StatusForbidden, "asset access denied")
		return
	}

	asset, err := h.assets.Get(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("asset"))
	if err != nil {
		respond.Error(w, statusForAssetError(err), "failed to load asset")
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"asset": asset,
	})
}

func statusForAssetError(err error) int {
	switch {
	case errors.Is(err, assets.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, assets.ErrConflict):
		return http.StatusConflict
	default:
		return http.StatusBadRequest
	}
}

func (h *AssetsHandler) logAudit(spaceID, actorID, action, resourceType, resourceID string, details map[string]any) {
	if h.automation == nil {
		return
	}
	_ = h.automation.LogAudit(context.Background(), spaceID, actorID, action, resourceType, resourceID, details)
}

func (h *AssetsHandler) emitEvent(spaceID, name string, data map[string]any) {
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
