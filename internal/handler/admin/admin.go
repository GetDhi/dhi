package adminhandler

import (
	"io/fs"
	"net/http"
	"path"
	"strings"

	adminui "dhi/admin"
)

func New() (http.Handler, error) {
	root, err := fs.Sub(adminui.DistFS, "dist")
	if err != nil {
		return nil, err
	}

	fileServer := http.FileServerFS(root)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cleanPath := path.Clean(strings.TrimPrefix(r.URL.Path, "/admin"))

		// Serve static assets and files directly
		if strings.HasPrefix(cleanPath, "/assets/") {
			r = cloneWithPath(r, cleanPath)
			fileServer.ServeHTTP(w, r)
			return
		}

		// For any request to /admin (routes or SPA), serve index.html
		// The client-side router (svelte-spa-router) handles all routing
		// Auth checks are done by the client against the API
		http.ServeFileFS(w, r, root, "index.html")
	}), nil
}

func cloneWithPath(r *http.Request, nextPath string) *http.Request {
	clone := r.Clone(r.Context())
	clone.URL.Path = nextPath
	return clone
}
