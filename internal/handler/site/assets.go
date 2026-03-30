package site

import (
	"errors"
	"net/http"

	"dhi/internal/assets"
)

func AssetFile(assetService *assets.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		filename, absolutePath, err := assetService.StoragePath(r.Context(), r.PathValue("space"), r.PathValue("asset"))
		if err != nil {
			if errors.Is(err, assets.ErrNotFound) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "failed to load asset", http.StatusInternalServerError)
			return
		}

		if r.PathValue("filename") != filename {
			http.NotFound(w, r)
			return
		}

		http.ServeFile(w, r, absolutePath)
	}
}
