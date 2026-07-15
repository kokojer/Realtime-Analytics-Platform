package readinesshttp

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"realtime-analytics-platform/backend/internal/ingest/readiness"
)

func Register(api huma.API, service *readiness.Service, logger *slog.Logger) {
	huma.Register(api, huma.Operation{
		OperationID: "ingest-health",
		Method:      http.MethodGet,
		Path:        "/healthz",
		Summary:     "Проверить, что Ingest service жив",
		Tags:        []string{"System"},
	}, func(ctx context.Context, input *struct{}) (*ProbeStatusOutput, error) {
		return &ProbeStatusOutput{
			Body: ProbeStatus{
				Service: "ingest",
				Status:  "ok",
			},
		}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "ingest-ready",
		Method:      http.MethodGet,
		Path:        "/readyz",
		Summary:     "Проверить готовность Ingest service",
		Tags:        []string{"System"},
	}, func(ctx context.Context, input *struct{}) (*ProbeStatusOutput, error) {
		if err := service.Check(ctx); err != nil {
			logger.Warn("ingest service is not ready", slog.Any("error", err))
			return nil, huma.Error503ServiceUnavailable("service is not ready")
		}

		return &ProbeStatusOutput{
			Body: ProbeStatus{
				Service: "ingest",
				Status:  "ready",
			},
		}, nil
	})
}
