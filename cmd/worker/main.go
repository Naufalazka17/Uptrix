package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/hibiken/asynq"

	"github.com/uptrix/uptrix/internal/config"
	"github.com/uptrix/uptrix/internal/healthcheck"
	"github.com/uptrix/uptrix/internal/incident"
	"github.com/uptrix/uptrix/internal/monitor"
	"github.com/uptrix/uptrix/internal/notification"
	"github.com/uptrix/uptrix/internal/platform/database"
	"github.com/uptrix/uptrix/internal/platform/logger"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load worker config", slog.String("error", err.Error()))
		os.Exit(1)
	}

	log := logger.New(cfg.App.Env, cfg.App.LogLevel)
	log.Info("starting uptrix worker", slog.Any("redis", cfg.Redis))

	dbClient, err := database.New(ctx, cfg.Database)
	if err != nil {
		log.Error("failed to initialize postgres for worker", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer dbClient.Close()

	srv := asynq.NewServer(
		asynq.RedisClientOpt{
			Addr:     cfg.Redis.Addr(),
			Password: cfg.Redis.Password,
			DB:       cfg.Redis.DB,
		},
		asynq.Config{
			Concurrency: 10,
		},
	)

	monitorRepo := monitor.NewPostgresRepository(dbClient.Pool())
	incidentRepo := incident.NewPostgresRepository(dbClient.Pool())
	incidentService := incident.NewService(incidentRepo)

	notifRepo := notification.NewPostgresRepository(dbClient.Pool())
	notifService := notification.NewService(notifRepo, notification.NewDefaultSender(cfg.SMTP), log)

	worker := healthcheck.NewWorker(healthcheck.NewCheckerWithOptions(cfg.App.AllowLocalMonitors), monitorRepo, incidentService, notifService, log)

	mux := asynq.NewServeMux()
	mux.HandleFunc(healthcheck.TypeMonitorCheck, worker.HandleMonitorCheck)

	go func() {
		if err := srv.Run(mux); err != nil {
			log.Error("asynq worker server exited with error", slog.String("error", err.Error()))
		}
	}()

	<-ctx.Done()
	log.Info("shutdown signal received, stopping uptrix worker")
	srv.Shutdown()
	log.Info("uptrix worker stopped cleanly")
}
