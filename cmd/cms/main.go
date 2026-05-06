package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"dhi/internal/assets"
	"dhi/internal/automation"
	"dhi/internal/collaboration"
	"dhi/internal/communications"
	"dhi/internal/config"
	"dhi/internal/content"
	"dhi/internal/database"
	"dhi/internal/extensions"
	apihandler "dhi/internal/handler/api"
	"dhi/internal/mail"
	"dhi/internal/permissions"
	"dhi/internal/schema"
	"dhi/internal/seed"
	"dhi/internal/server"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load(os.Args[1:], os.Environ())
	if err != nil {
		slog.Error("load config", "error", err)
		os.Exit(1)
	}

	logger := config.NewLogger(cfg)

	db, err := database.Open(ctx, cfg.Database)
	if err != nil {
		logger.Error("open database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := database.RunMigrations(ctx, db); err != nil {
		logger.Error("run migrations", "error", err)
		os.Exit(1)
	}

	if cfg.App.MigrateOnly {
		logger.Info("migrations completed", "mode", "migrate-only")
		return
	}

	if cfg.App.SeedDemo {
		if err := seed.NewService(db, cfg.Assets.LocalDir).SeedDemo(ctx); err != nil {
			logger.Error("seed demo data", "error", err)
			os.Exit(1)
		}
		logger.Info("demo seed completed", "mode", "seed-demo")
		return
	}

	srv := server.New(cfg, logger, db)
	permissionsService := permissions.NewService(db)
	mailService := mail.NewService(cfg.Email, logger)
	extensionsService, err := extensions.NewService(db, cfg.Extensions.LocalDir)
	if err != nil {
		logger.Error("load extensions", "error", err)
		os.Exit(1)
	}
	schema.SetDefaultExtensionProvider(extensionsService)
	assetService := assets.NewService(db, cfg.Assets)
	collaborationService := collaboration.NewService(db, cfg.Database.URL, nil)
	contentService := content.NewService(db, assetService, permissionsService, collaborationService, extensionsService)
	automationService := automation.NewService(db, mailService, extensionsService)
	communicationsService := communications.NewService(db, automationService, contentService, mailService)

	go runScheduledPublishing(ctx, logger, contentService)
	go runProposalBaseSnapshotRetention(ctx, logger, contentService)
	go runScheduledFlows(ctx, logger, automationService)
	go runScheduledNewsletters(ctx, logger, communicationsService)

	go func() {
		logger.Info("server starting", "addr", cfg.HTTP.Address())
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server stopped unexpectedly", "error", err)
			stop()
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown", "error", err)
		os.Exit(1)
	}

	logger.Info("server stopped")
}

func runProposalBaseSnapshotRetention(ctx context.Context, logger *slog.Logger, contentService *content.Service) {
	pollInterval := 24 * time.Hour
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	run := func() {
		pruned, err := contentService.PruneDecidedProposalBaseSnapshots(ctx, time.Now().UTC())
		if err != nil {
			logger.Error("prune decided proposal base snapshots", "error", err)
			return
		}
		if pruned > 0 {
			logger.Info("pruned decided proposal base snapshots", "count", pruned)
		}
	}

	run()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			run()
		}
	}
}

func runScheduledPublishing(ctx context.Context, logger *slog.Logger, contentService *content.Service) {
	pollInterval := time.Minute
	apihandler.MarkScheduledPublishingRuntime(true, pollInterval, "starting")
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	run := func() {
		published, err := contentService.PublishDueScheduledEntries(ctx)
		if err != nil {
			apihandler.MarkScheduledPublishingRuntime(true, pollInterval, "degraded")
			logger.Error("publish scheduled entries", "error", err)
			return
		}
		apihandler.MarkScheduledPublishingRuntime(true, pollInterval, "active")
		if published > 0 {
			logger.Info("published scheduled entries", "count", published)
		}
	}

	run()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			run()
		}
	}
}

func runScheduledFlows(ctx context.Context, logger *slog.Logger, automationService *automation.Service) {
	pollInterval := time.Minute
	apihandler.MarkScheduledFlowsRuntime(true, pollInterval, "starting")
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	run := func() {
		count, err := automationService.RunDueScheduledFlows(ctx)
		if err != nil {
			apihandler.MarkScheduledFlowsRuntime(true, pollInterval, "degraded")
			logger.Error("run scheduled flows", "error", err)
			return
		}
		apihandler.MarkScheduledFlowsRuntime(true, pollInterval, "active")
		if count > 0 {
			logger.Info("ran scheduled flows", "count", count)
		}
	}

	run()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			run()
		}
	}
}

func runScheduledNewsletters(ctx context.Context, logger *slog.Logger, communicationsService *communications.Service) {
	pollInterval := time.Minute
	apihandler.MarkScheduledNewslettersRuntime(true, pollInterval, "starting")
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	run := func() {
		count, err := communicationsService.RunDueScheduledIssues(ctx)
		if err != nil {
			apihandler.MarkScheduledNewslettersRuntime(true, pollInterval, "degraded")
			logger.Error("run scheduled newsletters", "error", err)
			return
		}
		apihandler.MarkScheduledNewslettersRuntime(true, pollInterval, "active")
		if count > 0 {
			logger.Info("sent scheduled newsletters", "count", count)
		}
	}

	run()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			run()
		}
	}
}
