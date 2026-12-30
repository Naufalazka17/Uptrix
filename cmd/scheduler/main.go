package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/uptrix/uptrix/internal/config"
	"github.com/uptrix/uptrix/internal/platform/logger"
	"github.com/uptrix/uptrix/internal/platform/redis"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load scheduler config", slog.String("error", err.Error()))
		os.Exit(1)
	}

	log := logger.New(cfg.App.Env, cfg.App.LogLevel)
	log.Info("starting uptrix scheduler (phase 0 foundation)", slog.Any("redis", cfg.Redis))

	redisClient, err := redis.New(ctx, cfg.Redis)
	if err != nil {
		log.Error("failed to initialize redis for scheduler", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer func() {
		if closeErr := redisClient.Close(); closeErr != nil {
			log.Error("failed to close redis client", slog.String("error", closeErr.Error()))
		}
	}()

	// Future Phase: Initialize Asynq periodic task scheduler here.
	<-ctx.Done()
	log.Info("uptrix scheduler stopped cleanly")
}
