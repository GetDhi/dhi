package server

import (
	"database/sql"
	"log/slog"
	"net/http"
	"strings"

	"dhi/internal/assets"
	"dhi/internal/auth"
	"dhi/internal/config"
	"dhi/internal/content"
	adminhandler "dhi/internal/handler/admin"
	"dhi/internal/handler/api"
	"dhi/internal/handler/site"
	"dhi/internal/schema"
	"dhi/internal/server/middleware"
	"dhi/internal/theme"
)

func NewRouter(cfg config.Config, logger *slog.Logger, db *sql.DB) (http.Handler, error) {
	mux := http.NewServeMux()
	authService := auth.NewService(db, cfg.Auth, cfg.App.Environment)
	authHandler := api.NewAuthHandler(authService)
	assetService := assets.NewService(db, cfg.Assets)
	assetsHandler := api.NewAssetsHandler(authService, assetService, cfg.Assets)
	schemaService := schema.NewService(db)
	schemaHandler := api.NewSchemaHandler(authService, schemaService)
	contentService := content.NewService(db, assetService)
	contentHandler := api.NewContentHandler(authService, contentService)
	themeService, err := theme.NewService()
	if err != nil {
		return nil, err
	}
	publicHandler := site.NewPublicHandler(schemaService, contentService, themeService)
	homeHandler := site.Home(cfg)
	authRateLimited := func(handler http.HandlerFunc) http.Handler {
		return middleware.RateLimit(cfg.Auth.RateLimitRequests, cfg.Auth.RateLimitWindow)(handler)
	}

	mux.HandleFunc("GET /health", api.Health)
	mux.HandleFunc("GET /uploads/{space}/{asset}/{filename}", site.AssetFile(assetService))
	mux.HandleFunc("GET /api/v1/auth/setup-status", authHandler.SetupStatus)
	mux.Handle("POST /api/v1/auth/setup", authRateLimited(authHandler.Setup))
	mux.Handle("POST /api/v1/auth/login", authRateLimited(authHandler.Login))
	mux.Handle("POST /api/v1/auth/logout", authRateLimited(authHandler.Logout))
	mux.HandleFunc("GET /api/v1/auth/me", authHandler.Me)
	mux.HandleFunc("PATCH /api/v1/auth/profile", authHandler.UpdateProfile)
	mux.Handle("POST /api/v1/auth/forgot-password", authRateLimited(authHandler.ForgotPassword))
	mux.Handle("POST /api/v1/auth/reset-password", authRateLimited(authHandler.ResetPassword))
	mux.Handle("POST /api/v1/auth/request-email-verification", authRateLimited(authHandler.RequestEmailVerification))
	mux.Handle("POST /api/v1/auth/verify-email", authRateLimited(authHandler.VerifyEmail))
	mux.HandleFunc("GET /api/v1/spaces", schemaHandler.ListSpaces)
	mux.HandleFunc("POST /api/v1/spaces", schemaHandler.CreateSpace)
	mux.HandleFunc("GET /api/v1/spaces/{space}", schemaHandler.GetSpace)
	mux.HandleFunc("PATCH /api/v1/spaces/{space}/site", schemaHandler.UpdateSite)
	mux.HandleFunc("GET /api/v1/spaces/{space}/collections", schemaHandler.ListCollections)
	mux.HandleFunc("POST /api/v1/spaces/{space}/collections", schemaHandler.CreateCollection)
	mux.HandleFunc("GET /api/v1/spaces/{space}/collections/{collection}", schemaHandler.GetCollection)
	mux.HandleFunc("GET /api/v1/spaces/{space}/assets", assetsHandler.List)
	mux.HandleFunc("POST /api/v1/spaces/{space}/assets", assetsHandler.Create)
	mux.HandleFunc("GET /api/v1/spaces/{space}/assets/{asset}", assetsHandler.Get)
	mux.HandleFunc("GET /api/v1/spaces/{space}/content/{collection}", contentHandler.ListEntries)
	mux.HandleFunc("POST /api/v1/spaces/{space}/content/{collection}", contentHandler.CreateEntry)
	mux.HandleFunc("GET /api/v1/spaces/{space}/content/{collection}/{entry}", contentHandler.GetEntry)
	mux.HandleFunc("PUT /api/v1/spaces/{space}/content/{collection}/{entry}", contentHandler.PutEntry)
	mux.HandleFunc("PATCH /api/v1/spaces/{space}/content/{collection}/{entry}", contentHandler.PatchEntry)
	mux.HandleFunc("DELETE /api/v1/spaces/{space}/content/{collection}/{entry}", contentHandler.DeleteEntry)

	admin, err := adminhandler.New(authService)
	if err != nil {
		return nil, err
	}
	mux.Handle("GET /admin/", http.StripPrefix("/admin", admin))
	mux.Handle("GET /admin", http.RedirectHandler("/admin/", http.StatusPermanentRedirect))

	root := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			homeHandler(w, r)
			return
		}
		if isReservedPath(r.URL.Path) {
			mux.ServeHTTP(w, r)
			return
		}
		if publicHandler.TryServe(w, r) {
			return
		}
		http.NotFound(w, r)
	})

	return middleware.Chain(
		root,
		middleware.RequestID,
		middleware.Recover(logger),
		middleware.Logger(logger),
		middleware.CORS,
		middleware.Negotiate,
	), nil
}

func isReservedPath(path string) bool {
	switch {
	case path == "/":
		return true
	case path == "/health":
		return true
	case strings.HasPrefix(path, "/admin"):
		return true
	case strings.HasPrefix(path, "/api/"):
		return true
	case strings.HasPrefix(path, "/uploads/"):
		return true
	default:
		return false
	}
}
