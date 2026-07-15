package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"

	"realtime-analytics-platform/backend/internal/ingest"
	ingestapp "realtime-analytics-platform/backend/internal/ingest/app"
	"realtime-analytics-platform/backend/internal/platform/config"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := config.LoadDotEnv(); err != nil {
		logger.Error("env file loading failed", slog.Any("error", err))
		os.Exit(1)
	}

	cfg := ingest.LoadConfig()

	app, err := ingestapp.New(ctx, cfg, logger)
	if err != nil {
		logger.Error("ingest service initialization failed", slog.Any("error", err))
		os.Exit(1)
	}

	if err := app.Run(ctx); err != nil {
		logger.Error("ingest service stopped with error", slog.Any("error", err))
		os.Exit(1)
	}
}
