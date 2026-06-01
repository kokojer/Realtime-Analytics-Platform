package apihttp

import (
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"realtime-analytics-platform/backend/internal/api/analytics"
	analyticshttp "realtime-analytics-platform/backend/internal/api/analytics/http"
	"realtime-analytics-platform/backend/internal/api/apikeys"
	apikeyshttp "realtime-analytics-platform/backend/internal/api/apikeys/http"
	"realtime-analytics-platform/backend/internal/api/readiness"
	readinesshttp "realtime-analytics-platform/backend/internal/api/readiness/http"
)

type Handler struct {
	apiKeys     *apikeys.Service
	analytics   *analytics.Service
	readiness   *readiness.Service
	logger      *slog.Logger
	corsOrigins []string
}

func NewHandler(
	apiKeys *apikeys.Service,
	analytics *analytics.Service,
	readiness *readiness.Service,
	logger *slog.Logger,
	corsOrigins []string,
) *Handler {
	return &Handler{
		apiKeys:     apiKeys,
		analytics:   analytics,
		readiness:   readiness,
		logger:      logger,
		corsOrigins: corsOrigins,
	}
}

func (handler *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	config := huma.DefaultConfig("Realtime Analytics Platform API", "0.1.0")
	config.Info.Description = "HTTP API service для frontend Realtime Analytics Platform."
	config.CreateHooks = nil

	api := humago.New(mux, config)
	readinesshttp.Register(api, handler.readiness, handler.logger)
	apikeyshttp.Register(api, handler.apiKeys, handler.logger)
	analyticshttp.Register(api, handler.analytics, handler.logger)
	analyticshttp.RegisterLive(api, handler.analytics, handler.logger)

	return handler.withCORS(validateQueryParams(mux))
}
