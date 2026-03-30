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
		if cleanPath == "." || cleanPath == "/" {
			http.ServeFileFS(w, r, root, "index.html")
			return
		}

		if _, err := fs.Stat(root, strings.TrimPrefix(cleanPath, "/")); err != nil {
			http.ServeFileFS(w, r, root, "index.html")
			return
		}

		r = cloneWithPath(r, cleanPath)
		fileServer.ServeHTTP(w, r)
	}), nil
}

func cloneWithPath(r *http.Request, nextPath string) *http.Request {
	clone := r.Clone(r.Context())
	clone.URL.Path = nextPath
	return clone
}
