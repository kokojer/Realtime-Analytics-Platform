package eventshttp

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"realtime-analytics-platform/backend/internal/ingest/events"
)

func Register(api huma.API, service *events.Service, logger *slog.Logger) {
	huma.Register(api, huma.Operation{
		OperationID: "accept-events",
		Method:      http.MethodPost,
		Path:        "/events",
		Summary:     "Принять массив событий",
		Tags:        []string{"Events"},
	}, func(ctx context.Context, input *AcceptEventsInput) (*AcceptEventsOutput, error) {
		fullKey, err := bearerToken(input.Authorization)
		if err != nil {
			return nil, huma.Error401Unauthorized("missing or invalid bearer token")
		}

		result, err := service.Accept(ctx, fullKey, input.CorrelationID, input.Body)
		if err != nil {
			switch {
			case errors.Is(err, events.ErrUnauthorized):
				return nil, huma.Error401Unauthorized("invalid api key")
			case errors.Is(err, events.ErrInvalidRequest):
				return nil, huma.Error400BadRequest(err.Error())
			case errors.Is(err, events.ErrRateLimited):
				return nil, huma.Error429TooManyRequests("rate limit exceeded")
			case errors.Is(err, events.ErrDependencyFailed):
				logger.Error("event accepting dependency failed", slog.String("correlation_id", result.CorrelationID), slog.Any("error", err))
				return nil, huma.Error503ServiceUnavailable("service is temporarily unavailable")
			default:
				logger.Error("event accepting failed", slog.Any("error", err))
				return nil, huma.Error500InternalServerError("internal server error")
			}
		}

		logger.Info(
			"events accepted",
			slog.Int("accepted", result.Accepted),
			slog.String("correlation_id", result.CorrelationID),
		)

		return &AcceptEventsOutput{
			CorrelationID: result.CorrelationID,
			Body: AcceptEventsBody{
				Status:        "accepted",
				Accepted:      result.Accepted,
				CorrelationID: result.CorrelationID,
			},
		}, nil
	})
}

func bearerToken(header string) (string, error) {
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return "", events.ErrUnauthorized
	}

	token := strings.TrimSpace(strings.TrimPrefix(header, prefix))
	if token == "" {
		return "", events.ErrUnauthorized
	}

	return token, nil
}
