package clickhouse

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"realtime-analytics-platform/backend/internal/domain"
	clickhousequeries "realtime-analytics-platform/backend/sql/clickhouse/queries"
)

type AnalyticsRepository struct {
	db *sql.DB
}

func NewAnalyticsRepository(db *sql.DB) *AnalyticsRepository {
	return &AnalyticsRepository{db: db}
}

func (repository *AnalyticsRepository) Summary(ctx context.Context, filter clickhousequeries.AnalyticsQuery) (domain.AnalyticsSummary, error) {
	query, args := clickhousequeries.Summary(filter)

	var summary domain.AnalyticsSummary
	if err := repository.db.QueryRowContext(ctx, query, args...).Scan(&summary.TotalEvents, &summary.Errors); err != nil {
		return domain.AnalyticsSummary{}, err
	}

	return summary, nil
}

func (repository *AnalyticsRepository) EventsSeries(ctx context.Context, filter clickhousequeries.AnalyticsQuery, step time.Duration) ([]domain.SeriesPoint, error) {
	query, args := clickhousequeries.EventsSeries(filter, step)

	rows, err := repository.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	points := make([]domain.SeriesPoint, 0)
	for rows.Next() {
		var point domain.SeriesPoint
		if err := rows.Scan(&point.BucketStart, &point.Accepted, &point.Error); err != nil {
			return nil, err
		}
		point.BucketStart = point.BucketStart.UTC()
		point.BucketEnd = point.BucketStart.Add(step).UTC()
		points = append(points, point)
	}

	return points, rows.Err()
}

func (repository *AnalyticsRepository) LatestEvents(ctx context.Context, filter clickhousequeries.AnalyticsQuery) ([]domain.EventRecord, error) {
	query, args := clickhousequeries.LatestEvents(filter)

	rows, err := repository.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	events := make([]domain.EventRecord, 0)
	for rows.Next() {
		var event domain.EventRecord
		var payload string
		if err := rows.Scan(&event.ID, &event.EventTime, &event.EventSource, &event.EventName, &event.EventType, &payload); err != nil {
			return nil, err
		}
		event.EventTime = event.EventTime.UTC()
		event.Payload = normalizePayload(payload)
		events = append(events, event)
	}

	return events, rows.Err()
}

func (repository *AnalyticsRepository) CountEvents(ctx context.Context, filter clickhousequeries.AnalyticsQuery) (uint64, error) {
	query, args := clickhousequeries.CountEvents(filter)

	var total uint64
	if err := repository.db.QueryRowContext(ctx, query, args...).Scan(&total); err != nil {
		return 0, err
	}

	return total, nil
}

func (repository *AnalyticsRepository) Dimensions(ctx context.Context, filter clickhousequeries.AnalyticsQuery) ([]domain.DimensionSource, error) {
	query, args := clickhousequeries.Dimensions(filter)

	rows, err := repository.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sources := make([]domain.DimensionSource, 0)
	for rows.Next() {
		var source domain.DimensionSource
		if err := rows.Scan(&source.EventSource, &source.EventNames); err != nil {
			return nil, err
		}
		sources = append(sources, source)
	}

	return sources, rows.Err()
}

func normalizePayload(payload string) json.RawMessage {
	if json.Valid([]byte(payload)) {
		return json.RawMessage(payload)
	}

	encoded, _ := json.Marshal(payload)
	return encoded
}
