package server

import (
	"database/sql"
	"log/slog"
	"net/http"

	"dhi/internal/auth"
	"dhi/internal/config"
	adminhandler "dhi/internal/handler/admin"
	"dhi/internal/handler/api"
	"dhi/internal/handler/site"
	"dhi/internal/server/middleware"
)

func NewRouter(cfg config.Config, logger *slog.Logger, db *sql.DB) (http.Handler, error) {
	mux := http.NewServeMux()
	authService := auth.NewService(db, cfg.Auth, cfg.App.Environment)
	authHandler := api.NewAuthHandler(authService)
	authRateLimited := func(handler http.HandlerFunc) http.Handler {
		return middleware.RateLimit(cfg.Auth.RateLimitRequests, cfg.Auth.RateLimitWindow)(handler)
	}

	mux.HandleFunc("GET /", site.Home(cfg))
	mux.HandleFunc("GET /health", api.Health)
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

	admin, err := adminhandler.New(authService)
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
