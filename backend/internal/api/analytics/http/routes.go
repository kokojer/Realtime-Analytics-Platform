package analyticshttp

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/sse"

	"realtime-analytics-platform/backend/internal/api/analytics"
	"realtime-analytics-platform/backend/internal/domain"
)

const liveEventName = "analytics_live"

func Register(api huma.API, service *analytics.Service, logger *slog.Logger) {
	huma.Register(api, huma.Operation{
		OperationID: "analytics-summary",
		Method:      http.MethodGet,
		Path:        "/api/analytics/summary",
		Summary:     "Получить сводку аналитики",
		Tags:        []string{"Аналитика"},
	}, func(ctx context.Context, input *AnalyticsInput) (*SummaryOutput, error) {
		summary, err := service.Summary(ctx, input.analyticsFilter())
		if err != nil {
			return nil, analyticsError(err, logger)
		}

		return &SummaryOutput{Body: summary}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "analytics-events-series",
		Method:      http.MethodGet,
		Path:        "/api/analytics/events-series",
		Summary:     "Получить временной ряд событий",
		Tags:        []string{"Аналитика"},
	}, func(ctx context.Context, input *EventsSeriesInput) (*EventsSeriesOutput, error) {
		result, err := service.EventsSeries(ctx, input.AnalyticsInput.analyticsFilter(), input.Period)
		if err != nil {
			return nil, analyticsError(err, logger)
		}

		return &EventsSeriesOutput{
			Body: EventsSeriesResponse{
				Period:     input.Period,
				From:       result.From,
				To:         result.To,
				BucketSize: result.BucketSize,
				Points:     result.Points,
			},
		}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "analytics-latest-events",
		Method:      http.MethodGet,
		Path:        "/api/analytics/latest-events",
		Summary:     "Получить последние события",
		Tags:        []string{"Аналитика"},
	}, func(ctx context.Context, input *LatestEventsInput) (*LatestEventsOutput, error) {
		result, err := service.LatestEvents(ctx, input.analyticsFilter())
		if err != nil {
			return nil, analyticsError(err, logger)
		}

		return &LatestEventsOutput{
			Body: LatestEventsResponse{
				Items:      result.Items,
				Limit:      result.Limit,
				NextCursor: result.NextCursor,
				HasNext:    result.HasNext,
				Total:      result.Total,
			},
		}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "analytics-dimensions",
		Method:      http.MethodGet,
		Path:        "/api/analytics/dimensions",
		Summary:     "Получить источники и события для фильтров",
		Tags:        []string{"Аналитика"},
	}, func(ctx context.Context, input *AnalyticsInput) (*DimensionsOutput, error) {
		result, err := service.Dimensions(ctx, input.analyticsFilter())
		if err != nil {
			return nil, analyticsError(err, logger)
		}

		return &DimensionsOutput{
			Body: DimensionsResponse{Sources: result.Sources},
		}, nil
	})
}

func RegisterLive(api huma.API, service *analytics.Service, logger *slog.Logger) {
	sse.Register(api, huma.Operation{
		OperationID: "analytics-live",
		Method:      http.MethodGet,
		Path:        "/api/analytics/live",
		Summary:     "Получить live-обновления аналитики",
		Tags:        []string{"Аналитика"},
	}, map[string]any{
		liveEventName: domain.LiveSnapshot{},
	}, func(ctx context.Context, input *struct{}, send sse.Sender) {
		err := service.StreamLiveSnapshots(ctx, func(snapshot domain.LiveSnapshot) error {
			return send.Data(snapshot)
		})
		if err != nil && !errors.Is(err, context.Canceled) {
			logLiveError(err, logger)
		}
	})
}

func analyticsError(err error, logger *slog.Logger) error {
	if errors.Is(err, analytics.ErrInvalidRequest) {
		return huma.Error400BadRequest(err.Error())
	}

	logger.Error("analytics request failed", slog.Any("error", err))
	return huma.Error500InternalServerError("internal server error")
}

func logLiveError(err error, logger *slog.Logger) {
	if errors.Is(err, analytics.ErrLiveUnavailable) {
		logger.Warn("analytics live data is unavailable")
		return
	}

	logger.Error("analytics live snapshot failed", slog.Any("error", err))
}
