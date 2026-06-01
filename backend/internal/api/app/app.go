package app

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	"realtime-analytics-platform/backend/internal/api"
	"realtime-analytics-platform/backend/internal/api/analytics"
	"realtime-analytics-platform/backend/internal/api/apikeys"
	apihttp "realtime-analytics-platform/backend/internal/api/http"
	"realtime-analytics-platform/backend/internal/api/readiness"
	platformclickhouse "realtime-analytics-platform/backend/internal/platform/clickhouse"
	"realtime-analytics-platform/backend/internal/platform/httpserver"
	platformpostgres "realtime-analytics-platform/backend/internal/platform/postgres"
	platformredis "realtime-analytics-platform/backend/internal/platform/redis"
)

type App struct {
	server       *httpserver.Server
	postgresPool *pgxpool.Pool
	clickHouse   *sql.DB
	redisClient  *platformredis.Client
}

func New(ctx context.Context, cfg api.Config, logger *slog.Logger) (*App, error) {
	postgresPool, err := platformpostgres.Open(ctx, cfg.PostgresDSN)
	if err != nil {
		return nil, err
	}

	clickHouseDB, err := platformclickhouse.Open(cfg.ClickHouseDSN)
	if err != nil {
		postgresPool.Close()
		return nil, err
	}

	apiKeyRepository := platformpostgres.NewAPIKeyRepository(postgresPool)
	analyticsRepository := platformclickhouse.NewAnalyticsRepository(clickHouseDB)
	apiKeyService := apikeys.NewService(apiKeyRepository, cfg.APIKeyIssuerSecret, cfg.APIKeyHashSecret, cfg.APIKeyPrefix)
	analyticsService := analytics.NewService(analyticsRepository)
	var redisClient *platformredis.Client
	if cfg.RedisAddr != "" {
		redisClient, err = platformredis.NewClientFromURL(cfg.RedisAddr)
		if err != nil {
			postgresPool.Close()
			_ = clickHouseDB.Close()
			return nil, err
		}
		analyticsService.WithLiveRepository(platformredis.NewLiveRepository(redisClient))
	}
	readinessService := readiness.NewService(postgresPool, clickHouseDB)
	handler := apihttp.NewHandler(apiKeyService, analyticsService, readinessService, logger, cfg.CORSAllowedOrigins)

	return &App{
		server:       httpserver.New(cfg.Addr, handler.Routes(), logger),
		postgresPool: postgresPool,
		clickHouse:   clickHouseDB,
		redisClient:  redisClient,
	}, nil
}

func (app *App) Run(ctx context.Context) error {
	defer app.Close()
	return app.server.Run(ctx)
}

func (app *App) Close() {
	if app.postgresPool != nil {
		app.postgresPool.Close()
	}
	if app.clickHouse != nil {
		_ = app.clickHouse.Close()
	}
	if app.redisClient != nil {
		_ = app.redisClient.Close()
	}
}
