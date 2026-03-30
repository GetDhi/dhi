package api

import (
	"errors"
	"net/http"

	"dhi/internal/assets"
	"dhi/internal/auth"
	"dhi/internal/config"
	"dhi/internal/respond"
)

type AssetsHandler struct {
	auth          *auth.Service
	assets        *assets.Service
	maxUploadSize int64
}

func NewAssetsHandler(authService *auth.Service, assetService *assets.Service, cfg config.AssetsConfig) *AssetsHandler {
	return &AssetsHandler{
		auth:          authService,
		assets:        assetService,
		maxUploadSize: cfg.MaxUploadSize,
	}
}

func (h *AssetsHandler) List(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireUser(w, r)
	if !ok {
		return
	}

	items, err := h.assets.List(r.Context(), user.ID, r.PathValue("space"))
	if err != nil {
		respond.Error(w, statusForAssetError(err), "failed to list assets")
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"assets": items,
	})
}

func (h *AssetsHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireUser(w, r)
	if !ok {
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

	asset, err := h.assets.Upload(r.Context(), user.ID, r.PathValue("space"), file, header.Filename)
	if err != nil {
		respond.Error(w, statusForAssetError(err), err.Error())
		return
	}

	respond.JSON(w, http.StatusCreated, map[string]any{
		"asset": asset,
	})
}

func (h *AssetsHandler) Get(w http.ResponseWriter, r *http.Request) {
	user, ok := h.requireUser(w, r)
	if !ok {
		return
	}

	asset, err := h.assets.Get(r.Context(), user.ID, r.PathValue("space"), r.PathValue("asset"))
	if err != nil {
		respond.Error(w, statusForAssetError(err), "failed to load asset")
		return
	}

	respond.JSON(w, http.StatusOK, map[string]any{
		"asset": asset,
	})
}

func (h *AssetsHandler) requireUser(w http.ResponseWriter, r *http.Request) (auth.User, bool) {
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

func statusForAssetError(err error) int {
	switch {
	case errors.Is(err, assets.ErrNotFound):
		return http.StatusNotFound
	default:
		return http.StatusBadRequest
	}
}
