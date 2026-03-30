package api

import (
	"errors"
	"net/http"

	"dhi/internal/assets"
	"dhi/internal/auth"
	"dhi/internal/config"
	"dhi/internal/permissions"
	"dhi/internal/respond"
)

type AssetsHandler struct {
	auth          *auth.Service
	assets        *assets.Service
	permissions   *permissions.Service
	maxUploadSize int64
}

func NewAssetsHandler(authService *auth.Service, assetService *assets.Service, permissionsService *permissions.Service, cfg config.AssetsConfig) *AssetsHandler {
	return &AssetsHandler{
		auth:          authService,
		assets:        assetService,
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
	if !permissions.CanReadAssets(access.Role) {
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
	if access.ReadOnly || !permissions.CanCreateAssets(access.Role) {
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

	asset, err := h.assets.Upload(r.Context(), access.UserID, r.PathValue("space"), file, header.Filename)
	if err != nil {
		respond.Error(w, statusForAssetError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusCreated, map[string]any{
		"asset": asset,
	})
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
	if !permissions.CanReadAssets(access.Role) {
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
	default:
		return http.StatusBadRequest
	}
}
