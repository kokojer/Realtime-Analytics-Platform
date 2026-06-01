package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"

	"realtime-analytics-platform/backend/internal/ingest"
	ingestapp "realtime-analytics-platform/backend/internal/ingest/app"
	"realtime-analytics-platform/backend/internal/platform/config"
	"realtime-analytics-platform/backend/internal/platform/httpserver"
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

	handler := ingestapp.NewHandler()
	server := httpserver.New(cfg.Addr, handler.Routes(), logger)

	if err := server.Run(ctx); err != nil {
		logger.Error("ingest service stopped with error", slog.Any("error", err))
		os.Exit(1)
	}
}
