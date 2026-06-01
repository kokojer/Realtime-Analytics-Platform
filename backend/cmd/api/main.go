package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"

	"realtime-analytics-platform/backend/internal/api"
	apiapp "realtime-analytics-platform/backend/internal/api/app"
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

	cfg := api.LoadConfig()

	app, err := apiapp.New(ctx, cfg, logger)
	if err != nil {
		logger.Error("api service initialization failed", slog.Any("error", err))
		os.Exit(1)
	}

	if err := app.Run(ctx); err != nil {
		logger.Error("api service stopped with error", slog.Any("error", err))
		os.Exit(1)
	}
}
