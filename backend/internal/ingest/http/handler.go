package ingesthttp

import (
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"realtime-analytics-platform/backend/internal/ingest/events"
	eventshttp "realtime-analytics-platform/backend/internal/ingest/events/http"
	"realtime-analytics-platform/backend/internal/ingest/readiness"
	readinesshttp "realtime-analytics-platform/backend/internal/ingest/readiness/http"
)

type Handler struct {
	events              *events.Service
	readiness           *readiness.Service
	logger              *slog.Logger
	maxRequestBodyBytes int64
}

func NewHandler(events *events.Service, readiness *readiness.Service, logger *slog.Logger, maxRequestBodyBytes int64) *Handler {
	return &Handler{
		events:              events,
		readiness:           readiness,
		logger:              logger,
		maxRequestBodyBytes: maxRequestBodyBytes,
	}
}

func (handler *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	config := huma.DefaultConfig("Realtime Analytics Platform Ingest API", "0.1.0")
	config.Info.Description = "HTTP Ingest service для приема внешних событий."
	config.CreateHooks = nil

	api := humago.New(mux, config)
	readinesshttp.Register(api, handler.readiness, handler.logger)
	eventshttp.Register(api, handler.events, handler.logger)

	if handler.maxRequestBodyBytes > 0 {
		return http.MaxBytesHandler(mux, handler.maxRequestBodyBytes)
	}

	return mux
}
