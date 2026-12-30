package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hibiken/asynq"

	"github.com/uptrix/uptrix/internal/config"
	"github.com/uptrix/uptrix/internal/healthcheck"
	"github.com/uptrix/uptrix/internal/monitor"
	"github.com/uptrix/uptrix/internal/platform/database"
	"github.com/uptrix/uptrix/internal/platform/logger"
)

const pollInterval = 10 * time.Second

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load scheduler config", slog.String("error", err.Error()))
		os.Exit(1)
	}

	log := logger.New(cfg.App.Env, cfg.App.LogLevel)
	log.Info("starting uptrix scheduler", slog.Any("redis", cfg.Redis))

	dbClient, err := database.New(ctx, cfg.Database)
	if err != nil {
		log.Error("failed to initialize postgres for scheduler", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer dbClient.Close()

	asynqClient := asynq.NewClient(asynq.RedisClientOpt{
		Addr:     cfg.Redis.Addr(),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	defer func() {
		if closeErr := asynqClient.Close(); closeErr != nil {
			log.Error("failed to close asynq client", slog.String("error", closeErr.Error()))
		}
	}()

	monitorRepo := monitor.NewPostgresRepository(dbClient.Pool())
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	enqueueDueMonitors(ctx, monitorRepo, asynqClient, log)

	for {
		select {
		case <-ctx.Done():
			log.Info("uptrix scheduler stopped cleanly")
			return
		case <-ticker.C:
			enqueueDueMonitors(ctx, monitorRepo, asynqClient, log)
		}
	}
}

func enqueueDueMonitors(ctx context.Context, repo monitor.Repository, client *asynq.Client, log *slog.Logger) {
	monitors, err := repo.ListDueMonitors(ctx)
	if err != nil {
		log.ErrorContext(ctx, "failed to query due monitors", slog.String("error", err.Error()))
		return
	}

	for _, m := range monitors {
		task, err := healthcheck.NewMonitorCheckTask(healthcheck.MonitorCheckPayload{
			MonitorID:      m.ID,
			WorkspaceID:    m.WorkspaceID,
			MonitorName:    m.Name,
			URL:            m.URL,
			Method:         m.Method,
			TimeoutMS:      m.TimeoutMS,
			ExpectedStatus: m.ExpectedStatus,
		})
		if err != nil {
			log.ErrorContext(ctx, "failed to create check task", slog.String("monitor_id", m.ID.String()), slog.String("error", err.Error()))
			continue
		}

		if _, err := client.EnqueueContext(ctx, task, asynq.MaxRetry(1), asynq.Unique(time.Duration(m.IntervalSeconds)*time.Second)); err != nil {
			log.DebugContext(ctx, "monitor task enqueue skipped or failed", slog.String("monitor_id", m.ID.String()), slog.String("error", err.Error()))
		}
	}
}
