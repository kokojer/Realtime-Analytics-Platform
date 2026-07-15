package app

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	"realtime-analytics-platform/backend/internal/ingest"
	"realtime-analytics-platform/backend/internal/ingest/events"
	ingesthttp "realtime-analytics-platform/backend/internal/ingest/http"
	"realtime-analytics-platform/backend/internal/ingest/readiness"
	"realtime-analytics-platform/backend/internal/platform/httpserver"
	platformkafka "realtime-analytics-platform/backend/internal/platform/kafka"
	platformpostgres "realtime-analytics-platform/backend/internal/platform/postgres"
	platformredis "realtime-analytics-platform/backend/internal/platform/redis"
)

type App struct {
	server       *httpserver.Server
	postgresPool *pgxpool.Pool
	redisClient  *platformredis.Client
	producer     *platformkafka.Producer
}

func New(ctx context.Context, cfg ingest.Config, logger *slog.Logger) (*App, error) {
	postgresPool, err := platformpostgres.Open(ctx, cfg.PostgresDSN)
	if err != nil {
		return nil, err
	}

	redisClient, err := platformredis.NewClientFromURL(cfg.RedisAddr)
	if err != nil {
		postgresPool.Close()
		return nil, err
	}

	producer, err := platformkafka.NewProducer(cfg.KafkaBrokers, cfg.KafkaTopic)
	if err != nil {
		postgresPool.Close()
		_ = redisClient.Close()
		return nil, err
	}

	apiKeyVerifier := events.NewAPIKeyVerifier(platformpostgres.NewAPIKeyRepository(postgresPool), cfg.APIKeyHashSecret)
	limiter := platformredis.NewRateLimiter(redisClient, cfg.RateLimitPerMinute)
	eventService := events.NewService(apiKeyVerifier, limiter, producer, events.Limits{
		MaxBatchEvents: cfg.MaxBatchEvents,
		MaxEventBytes:  cfg.MaxEventBytes,
	})
	readinessService := readiness.NewService(postgresPool, redisClient, producer, cfg.ReadinessTimeout)
	handler := ingesthttp.NewHandler(eventService, readinessService, logger, cfg.MaxRequestBodyBytes)

	return &App{
		server:       httpserver.New(cfg.Addr, handler.Routes(), logger),
		postgresPool: postgresPool,
		redisClient:  redisClient,
		producer:     producer,
	}, nil
}

func (app *App) Run(ctx context.Context) error {
	defer app.Close()
	return app.server.Run(ctx)
}

func (app *App) Close() {
	if app.producer != nil {
		app.producer.Close()
	}
	if app.redisClient != nil {
		_ = app.redisClient.Close()
	}
	if app.postgresPool != nil {
		app.postgresPool.Close()
	}
}
