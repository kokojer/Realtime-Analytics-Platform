package service

import (
	"context"
	"log/slog"
	"time"

	"realtime-analytics-platform/backend/internal/worker"
)

type Service struct {
	cfg    worker.Config
	logger *slog.Logger
}

func New(cfg worker.Config, logger *slog.Logger) *Service {
	return &Service{
		cfg:    cfg,
		logger: logger,
	}
}

func (service *Service) Run(ctx context.Context) error {
	service.logger.Info("worker service started", slog.String("topic", service.cfg.KafkaTopic))

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			service.logger.Info("worker service stopped")
			return nil
		case <-ticker.C:
			service.logger.Debug("worker service is waiting for Kafka adapter")
		}
	}
}
