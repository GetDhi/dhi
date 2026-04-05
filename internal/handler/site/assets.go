package site

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"

	"dhi/internal/assets"
)

func AssetFile(assetService *assets.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		request, err := assets.ParseTransformRequest(r.URL.Query())
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		variant, err := assetService.ResolveVariant(r.Context(), r.PathValue("space"), r.PathValue("asset"), request)
		if err != nil {
			if errors.Is(err, assets.ErrNotFound) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "failed to load asset", http.StatusInternalServerError)
			return
		}

		if r.PathValue("filename") != variant.Filename {
			http.NotFound(w, r)
			return
		}

		file, err := os.Open(variant.AbsolutePath)
		if err != nil {
			http.Error(w, "failed to open asset file", http.StatusInternalServerError)
			return
		}
		defer file.Close()

		info, err := file.Stat()
		if err != nil {
			http.Error(w, "failed to stat asset file", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		if variant.ContentType != "" {
			w.Header().Set("Content-Type", variant.ContentType)
		}
		http.ServeContent(w, r, filepath.Base(variant.AbsolutePath), info.ModTime(), file)
	}
}
