package readinesshttp

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"realtime-analytics-platform/backend/internal/api/readiness"
)

func Register(api huma.API, service *readiness.Service, logger *slog.Logger) {
	huma.Register(api, huma.Operation{
		OperationID: "health",
		Method:      http.MethodGet,
		Path:        "/healthz",
		Summary:     "Проверить, что API service жив",
		Tags:        []string{"System"},
	}, func(ctx context.Context, input *struct{}) (*ProbeStatusOutput, error) {
		return &ProbeStatusOutput{
			Body: ProbeStatus{
				Service: "api",
				Status:  "ok",
			},
		}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "ready",
		Method:      http.MethodGet,
		Path:        "/readyz",
		Summary:     "Проверить готовность API service",
		Tags:        []string{"System"},
	}, func(ctx context.Context, input *struct{}) (*ProbeStatusOutput, error) {
		if err := service.Check(ctx); err != nil {
			logger.Warn("api service is not ready", slog.Any("error", err))
			return nil, huma.Error503ServiceUnavailable("service is not ready")
		}

		return &ProbeStatusOutput{
			Body: ProbeStatus{
				Service: "api",
				Status:  "ready",
			},
		}, nil
	})
}
