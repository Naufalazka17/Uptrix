package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/uptrix/uptrix/internal/analytics"
	"github.com/uptrix/uptrix/internal/auth"
	"github.com/uptrix/uptrix/internal/config"
	"github.com/uptrix/uptrix/internal/incident"
	"github.com/uptrix/uptrix/internal/monitor"
	"github.com/uptrix/uptrix/internal/notification"
	"github.com/uptrix/uptrix/internal/platform/database"
	"github.com/uptrix/uptrix/internal/platform/httpserver"
	"github.com/uptrix/uptrix/internal/platform/logger"
	"github.com/uptrix/uptrix/internal/platform/redis"
	"github.com/uptrix/uptrix/internal/workspace"
)

// Run initializes application dependencies, starts the HTTP server, and handles graceful shutdown.
func Run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	log := logger.New(cfg.App.Env, cfg.App.LogLevel)
	log.Info("starting uptrix api",
		slog.String("env", cfg.App.Env),
		slog.String("port", cfg.App.Port),
		slog.Any("database", cfg.Database),
		slog.Any("redis", cfg.Redis),
	)

	dbClient, err := database.New(ctx, cfg.Database)
	if err != nil {
		return fmt.Errorf("init postgres: %w", err)
	}
	defer dbClient.Close()

	redisClient, err := redis.New(ctx, cfg.Redis)
	if err != nil {
		return fmt.Errorf("init redis: %w", err)
	}
	defer func() {
		if closeErr := redisClient.Close(); closeErr != nil {
			log.Error("failed to close redis client", slog.String("error", closeErr.Error()))
		}
	}()

	authRepo := auth.NewPostgresRepository(dbClient.Pool())
	authService := auth.NewService(authRepo, cfg.Auth)
	authHandler := auth.NewHandler(authService, log)

	workspaceRepo := workspace.NewPostgresRepository(dbClient.Pool())
	workspaceService := workspace.NewService(workspaceRepo)
	workspaceHandler := workspace.NewHandler(workspaceService, log)

	monitorRepo := monitor.NewPostgresRepository(dbClient.Pool())
	monitorService := monitor.NewService(monitorRepo)
	monitorHandler := monitor.NewHandler(monitorService, log)

	incidentRepo := incident.NewPostgresRepository(dbClient.Pool())
	incidentService := incident.NewService(incidentRepo)
	incidentHandler := incident.NewHandler(incidentService, log)

	analyticsRepo := analytics.NewPostgresRepository(dbClient.Pool())
	analyticsService := analytics.NewService(analyticsRepo)
	analyticsHandler := analytics.NewHandler(analyticsService, log)

	notifRepo := notification.NewPostgresRepository(dbClient.Pool())
	notifService := notification.NewService(notifRepo, notification.NewDefaultSender(cfg.SMTP), log)
	notifHandler := notification.NewHandler(notifService, log)

	router := httpserver.NewRouter(cfg.App, log, httpserver.Dependencies{
		Postgres:      dbClient,
		Redis:         redisClient,
		TokenVerifier: authService,
		RoleChecker:   workspaceService,
		Auth:          authHandler,
		Workspace:     workspaceHandler,
		Monitor:       monitorHandler,
		Incident:      incidentHandler,
		Analytics:     analyticsHandler,
		Notification:  notifHandler,
	})
	srv := httpserver.NewServer(cfg, router)

	errCh := make(chan error, 1)
	go func() {
		log.Info("http server listening", slog.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("http server error: %w", err)
		}
		return nil
	case <-ctx.Done():
		log.Info("shutdown signal received, draining http server")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("http server shutdown: %w", err)
	}

	log.Info("uptrix api stopped cleanly")
	return nil
}
