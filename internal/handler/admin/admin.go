package adminhandler

import (
	"dhi/internal/auth"
	"html"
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
		base := auth.AddressFromContext(r.Context()).BasePath
		cleanPath := path.Clean("/" + strings.TrimPrefix(r.URL.Path, base+"/"))

		// Serve static assets and files directly
		if strings.HasPrefix(cleanPath, "/assets/") {
			r = cloneWithPath(r, cleanPath)
			fileServer.ServeHTTP(w, r)
			return
		}

		// For any request to /admin (routes or SPA), serve index.html
		// The client-side router (svelte-spa-router) handles all routing
		// Auth checks are done by the client against the API
		data, err := fs.ReadFile(root, "index.html")
		if err != nil {
			http.Error(w, "Admin assets unavailable", 500)
			return
		}
		markup := strings.Replace(string(data), "<head>", "<head><base href=\""+html.EscapeString(base+"/")+"\">"+auth.AdminBootstrap(r.Context()), 1)
		// Also accommodate assets from older builds while deployments roll forward.
		markup = strings.ReplaceAll(markup, "\"/admin/", "\""+base+"/")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		w.Header().Set("Referrer-Policy", "same-origin")
		_, _ = w.Write([]byte(markup))
	}), nil
}

func cloneWithPath(r *http.Request, nextPath string) *http.Request {
	clone := r.Clone(r.Context())
	clone.URL.Path = nextPath
	return clone
}
