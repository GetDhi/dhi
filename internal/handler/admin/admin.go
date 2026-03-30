package adminhandler

import (
	"errors"
	"io/fs"
	"net/http"
	"path"
	"strings"

	adminui "dhi/admin"
	"dhi/internal/auth"
)

func New(authService *auth.Service) (http.Handler, error) {
	root, err := fs.Sub(adminui.DistFS, "dist")
	if err != nil {
		return nil, err
	}

	fileServer := http.FileServerFS(root)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cleanPath := path.Clean(strings.TrimPrefix(r.URL.Path, "/admin"))
		switch cleanPath {
		case ".", "/":
			if !requireAuthenticated(w, r, authService) {
				return
			}
			http.ServeFileFS(w, r, root, "index.html")
			return
		case "/login":
			if redirectIfAuthenticated(w, r, authService) {
				return
			}
			if setupRequired, ok := mustSetupStatus(w, r, authService); !ok {
				return
			} else if setupRequired {
				http.Redirect(w, r, "/admin/setup", http.StatusSeeOther)
				return
			}
			http.ServeFileFS(w, r, root, "login.html")
			return
		case "/setup":
			if redirectIfAuthenticated(w, r, authService) {
				return
			}
			if setupRequired, ok := mustSetupStatus(w, r, authService); !ok {
				return
			} else if !setupRequired {
				http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
				return
			}
			http.ServeFileFS(w, r, root, "setup.html")
			return
		case "/forgot-password":
			if setupRequired, ok := mustSetupStatus(w, r, authService); !ok {
				return
			} else if setupRequired {
				http.Redirect(w, r, "/admin/setup", http.StatusSeeOther)
				return
			}
			http.ServeFileFS(w, r, root, "forgot-password.html")
			return
		case "/reset-password":
			if setupRequired, ok := mustSetupStatus(w, r, authService); !ok {
				return
			} else if setupRequired {
				http.Redirect(w, r, "/admin/setup", http.StatusSeeOther)
				return
			}
			http.ServeFileFS(w, r, root, "reset-password.html")
			return
		}

		if _, err := fs.Stat(root, strings.TrimPrefix(cleanPath, "/")); err != nil {
			if !requireAuthenticated(w, r, authService) {
				return
			}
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

func requireAuthenticated(w http.ResponseWriter, r *http.Request, authService *auth.Service) bool {
	_, err := authService.CurrentUser(r.Context(), authService.TokenFromRequest(r))
	if err == nil {
		return true
	}

	if !errors.Is(err, auth.ErrUnauthorized) {
		http.Error(w, "failed to load session", http.StatusInternalServerError)
		return false
	}

	setupRequired, ok := mustSetupStatus(w, r, authService)
	if !ok {
		return false
	}
	if setupRequired {
		http.Redirect(w, r, "/admin/setup", http.StatusSeeOther)
		return false
	}

	http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
	return false
}

func redirectIfAuthenticated(w http.ResponseWriter, r *http.Request, authService *auth.Service) bool {
	_, err := authService.CurrentUser(r.Context(), authService.TokenFromRequest(r))
	if err == nil {
		http.Redirect(w, r, "/admin/", http.StatusSeeOther)
		return true
	}
	return false
}

func mustSetupStatus(w http.ResponseWriter, r *http.Request, authService *auth.Service) (bool, bool) {
	setupRequired, err := authService.SetupRequired(r.Context())
	if err != nil {
		http.Error(w, "failed to load setup status", http.StatusInternalServerError)
		return false, false
	}
	return setupRequired, true
}
