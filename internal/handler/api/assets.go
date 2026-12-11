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

func (h *AssetsHandler) folderAccess(w http.ResponseWriter, r *http.Request, write bool) (permissions.SpaceAccess, bool) {
	actor, ok := requireActor(w, r, h.auth, h.permissions)
	if !ok {
		return permissions.SpaceAccess{}, false
	}
	access, ok := resolveSpaceAccess(w, r, h.permissions, actor)
	if !ok {
		return access, false
	}
	if !access.Capabilities.ReadAdmin || (write && (access.ReadOnly || !access.Capabilities.ManageAssets)) {
		respond.Error(w, http.StatusForbidden, "asset access denied")
		return access, false
	}
	return access, true
}
func (h *AssetsHandler) ListFolders(w http.ResponseWriter, r *http.Request) {
	access, ok := h.folderAccess(w, r, false)
	if !ok {
		return
	}
	folders, err := h.assets.ListFolders(r.Context(), access.UserID, r.PathValue("space"))
	if err != nil {
		respond.Error(w, statusForAssetError(err), "failed to list folders")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"folders": folders})
}
func (h *AssetsHandler) CreateFolder(w http.ResponseWriter, r *http.Request) {
	access, ok := h.folderAccess(w, r, true)
	if !ok {
		return
	}
	var input assets.FolderInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	folder, err := h.assets.CreateFolder(r.Context(), access.UserID, r.PathValue("space"), input)
	if err != nil {
		respond.Error(w, statusForAssetError(err), err.Error())
		return
	}
	respond.JSON(w, http.StatusCreated, map[string]any{"folder": folder})
	h.logAudit(access.SpaceID, access.UserID, "media.folder_created", "media_folder", folder.ID, map[string]any{"path": folder.Path})
}
func (h *AssetsHandler) UpdateFolder(w http.ResponseWriter, r *http.Request) {
	access, ok := h.folderAccess(w, r, true)
	if !ok {
		return
	}
	var input assets.FolderInput
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	folder, err := h.assets.UpdateFolder(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("folder"), input)
	if err != nil {
		respond.Error(w, statusForAssetError(err), err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]any{"folder": folder})
	h.logAudit(access.SpaceID, access.UserID, "media.folder_updated", "media_folder", folder.ID, map[string]any{"path": folder.Path})
}
func (h *AssetsHandler) DeleteFolder(w http.ResponseWriter, r *http.Request) {
	access, ok := h.folderAccess(w, r, true)
	if !ok {
		return
	}
	if err := h.assets.DeleteFolder(r.Context(), access.UserID, r.PathValue("space"), r.PathValue("folder")); err != nil {
		respond.Error(w, statusForAssetError(err), err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
	h.logAudit(access.SpaceID, access.UserID, "media.folder_deleted", "media_folder", r.PathValue("folder"), nil)
}
func (h *AssetsHandler) MoveAssets(w http.ResponseWriter, r *http.Request) {
	access, ok := h.folderAccess(w, r, true)
	if !ok {
		return
	}
	var input struct {
		IDs        []string `json:"asset_ids"`
		FolderPath string   `json:"folder_path"`
	}
	if err := decodeJSON(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.assets.MoveAssets(r.Context(), access.UserID, r.PathValue("space"), input.IDs, input.FolderPath); err != nil {
		respond.Error(w, statusForAssetError(err), err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
	h.logAudit(access.SpaceID, access.UserID, "assets.moved", "space", access.SpaceID, map[string]any{"asset_ids": input.IDs, "folder_path": input.FolderPath})
}
