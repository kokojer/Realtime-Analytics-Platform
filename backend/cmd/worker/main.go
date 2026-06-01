package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"

	"realtime-analytics-platform/backend/internal/platform/config"
	"realtime-analytics-platform/backend/internal/worker"
	workerservice "realtime-analytics-platform/backend/internal/worker/service"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := config.LoadDotEnv(); err != nil {
		logger.Error("env file loading failed", slog.Any("error", err))
		os.Exit(1)
	}

	cfg := worker.LoadConfig()

	service := workerservice.New(cfg, logger)
	if err := service.Run(ctx); err != nil {
		logger.Error("worker service stopped with error", slog.Any("error", err))
		os.Exit(1)
	}
}
