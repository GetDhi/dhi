package server

import (
	"database/sql"
	"log/slog"
	"net/http"

	"dhi/internal/config"
	adminhandler "dhi/internal/handler/admin"
	"dhi/internal/handler/api"
	"dhi/internal/handler/site"
	"dhi/internal/server/middleware"
)

func NewRouter(cfg config.Config, logger *slog.Logger, db *sql.DB) (http.Handler, error) {
	_ = db

	mux := http.NewServeMux()

	mux.HandleFunc("GET /", site.Home(cfg))
	mux.HandleFunc("GET /health", api.Health)

	admin, err := adminhandler.New()
	if err != nil {
		return nil, err
	}
	mux.Handle("GET /admin/", http.StripPrefix("/admin", admin))
	mux.Handle("GET /admin", http.RedirectHandler("/admin/", http.StatusPermanentRedirect))

	return middleware.Chain(
		mux,
		middleware.RequestID,
		middleware.Recover(logger),
		middleware.Logger(logger),
		middleware.CORS,
		middleware.Negotiate,
	), nil
}
