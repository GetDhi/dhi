package server

import (
	"database/sql"
	"log/slog"
	"net/http"

	"dhi/internal/config"
)

func New(cfg config.Config, logger *slog.Logger, db *sql.DB) *http.Server {
	handler, err := NewRouter(cfg, logger, db)
	if err != nil {
		panic(err)
	}

	return &http.Server{
		Addr:         cfg.HTTP.Address(),
		Handler:      handler,
		ReadTimeout:  cfg.HTTP.ReadTimeout,
		WriteTimeout: cfg.HTTP.WriteTimeout,
		IdleTimeout:  cfg.HTTP.IdleTimeout,
	}
}
