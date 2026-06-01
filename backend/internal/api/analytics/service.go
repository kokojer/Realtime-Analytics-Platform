package analytics

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"realtime-analytics-platform/backend/internal/domain"
	platformclickhouse "realtime-analytics-platform/backend/internal/platform/clickhouse"
	platformredis "realtime-analytics-platform/backend/internal/platform/redis"
	clickhousequeries "realtime-analytics-platform/backend/sql/clickhouse/queries"
)

var (
	ErrInvalidRequest  = errors.New("invalid request")
	ErrLiveUnavailable = errors.New("live data is unavailable")
)

const liveReadLag = time.Second

type latestEventsCursor struct {
	EventTime time.Time `json:"event_time"`
	ID        string    `json:"id"`
}

type Service struct {
	repo     *platformclickhouse.AnalyticsRepository
	liveRepo *platformredis.LiveRepository
}

func NewService(repo *platformclickhouse.AnalyticsRepository) *Service {
	return &Service{
		repo: repo,
	}
}

func (service *Service) WithLiveRepository(liveRepo *platformredis.LiveRepository) *Service {
	service.liveRepo = liveRepo

	return service
}

func (service *Service) Summary(ctx context.Context, filter Filter) (domain.AnalyticsSummary, error) {
	filter, err := service.normalizeFilter(filter)
	if err != nil {
		return domain.AnalyticsSummary{}, err
	}
	if !hasPositiveWindow(filter) {
		return domain.AnalyticsSummary{}, nil
	}

	summary, err := service.repo.Summary(ctx, analyticsQuery(filter))
	if err != nil {
		return domain.AnalyticsSummary{}, err
	}

	minutes := filter.To.Sub(filter.From).Minutes()
	if minutes > 0 {
		summary.EventsPerMinute = roundDecimal(float64(summary.TotalEvents)/minutes, 2)
	}

	return summary, nil
}

func (service *Service) EventsSeries(ctx context.Context, filter Filter, period string) (EventsSeriesResult, error) {
	filter, bucketSize, step, err := service.normalizeSeriesFilter(filter, period)
	if err != nil {
		return EventsSeriesResult{}, err
	}
	if !hasPositiveWindow(filter) {
		return EventsSeriesResult{
			Points:     []domain.SeriesPoint{},
			BucketSize: bucketSize,
			From:       filter.From.UTC(),
			To:         filter.To.UTC(),
		}, nil
	}

	points, err := service.repo.EventsSeries(ctx, analyticsQuery(filter), step)
	if err != nil {
		return EventsSeriesResult{}, err
	}

	pointsByStart := make(map[time.Time]domain.SeriesPoint, len(points))
	for _, point := range points {
		pointsByStart[point.BucketStart.UTC()] = point
	}

	filledPoints := make([]domain.SeriesPoint, 0, int(filter.To.Sub(filter.From)/step))
	for bucketStart := filter.From; bucketStart.Before(filter.To); bucketStart = bucketStart.Add(step) {
		point, ok := pointsByStart[bucketStart.UTC()]
		if !ok {
			point = domain.SeriesPoint{
				BucketStart: bucketStart.UTC(),
				BucketEnd:   bucketStart.Add(step).UTC(),
			}
		}
		if point.BucketEnd.After(filter.To) {
			point.BucketEnd = filter.To.UTC()
		}
		filledPoints = append(filledPoints, point)
	}

	return EventsSeriesResult{
		Points:     filledPoints,
		BucketSize: bucketSize,
		From:       filter.From.UTC(),
		To:         filter.To.UTC(),
	}, nil
}

func (service *Service) LatestEvents(ctx context.Context, filter Filter) (LatestEventsResult, error) {
	filter, err := service.normalizeFilter(filter)
	if err != nil {
		return LatestEventsResult{}, err
	}
	limit := normalizeLimit(filter.Limit, MaxApiKeysLimit)
	if !hasPositiveWindow(filter) {
		return LatestEventsResult{
			Items:   []domain.EventRecord{},
			Limit:   limit,
			HasNext: false,
			Total:   0,
		}, nil
	}
	filter.Limit = limit + 1
	cursor, err := decodeLatestEventsCursor(filter.Cursor)
	if err != nil {
		return LatestEventsResult{}, err
	}
	filter.CursorTime = cursor.EventTime
	filter.CursorID = cursor.ID

	items, err := service.repo.LatestEvents(ctx, analyticsQuery(filter))
	if err != nil {
		return LatestEventsResult{}, err
	}
	total, err := service.repo.CountEvents(ctx, analyticsQuery(filter))
	if err != nil {
		return LatestEventsResult{}, err
	}

	hasNext := len(items) > limit
	if hasNext {
		items = items[:limit]
	}

	nextCursor := ""
	if hasNext && len(items) > 0 {
		nextCursor, err = encodeLatestEventsCursor(latestEventsCursor{
			EventTime: items[len(items)-1].EventTime,
			ID:        items[len(items)-1].ID,
		})
		if err != nil {
			return LatestEventsResult{}, err
		}
	}

	return LatestEventsResult{Items: items, Limit: limit, NextCursor: nextCursor, HasNext: hasNext, Total: total}, nil
}

func (service *Service) Dimensions(ctx context.Context, filter Filter) (DimensionsResult, error) {
	filter, err := service.normalizeFilter(filter)
	if err != nil {
		return DimensionsResult{}, err
	}
	if !hasPositiveWindow(filter) {
		return DimensionsResult{Sources: []domain.DimensionSource{}}, nil
	}

	sources, err := service.repo.Dimensions(ctx, analyticsQuery(filter))
	if err != nil {
		return DimensionsResult{}, err
	}

	return DimensionsResult{Sources: sources}, nil
}

func (service *Service) LiveSnapshot(ctx context.Context, from time.Time, to time.Time) (domain.LiveSnapshot, error) {
	if service.liveRepo == nil {
		return domain.LiveSnapshot{}, ErrLiveUnavailable
	}

	snapshot, err := service.liveRepo.Snapshot(ctx, from, to)
	if err != nil {
		return domain.LiveSnapshot{}, err
	}

	return snapshot, nil
}

func (service *Service) StreamLiveSnapshots(ctx context.Context, send func(domain.LiveSnapshot) error) error {
	lastTo := time.Now().UTC().Truncate(time.Second)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			currentTo := time.Now().UTC().Truncate(time.Second).Add(-liveReadLag)
			if !lastTo.Before(currentTo) {
				continue
			}

			snapshot, err := service.LiveSnapshot(ctx, lastTo, currentTo)
			if err != nil {
				return err
			}
			lastTo = currentTo
			if !hasLiveSnapshotData(snapshot) {
				continue
			}
			if err := send(snapshot); err != nil {
				return err
			}
		}
	}
}

func hasLiveSnapshotData(snapshot domain.LiveSnapshot) bool {
	return len(snapshot.Counters) > 0 || len(snapshot.Dimensions) > 0 || len(snapshot.LatestEvents) > 0
}

func (service *Service) normalizeSeriesFilter(filter Filter, period string) (Filter, string, time.Duration, error) {
	step, bucketSize, duration, err := periodSettings(period)
	if err != nil {
		return Filter{}, "", 0, err
	}

	if filter.To.IsZero() {
		filter.To = time.Now().UTC()
	}
	if filter.From.IsZero() {
		filter.From = filter.To.Add(-duration)
	}
	filter.From = filter.From.UTC().Truncate(step)
	filter.To = filter.To.UTC()

	if filter.EventType != "" && filter.EventType != "accepted" && filter.EventType != "error" {
		return Filter{}, "", 0, fmt.Errorf("%w: unsupported event_type", ErrInvalidRequest)
	}

	return filter, bucketSize, step, nil
}

func (service *Service) normalizeFilter(filter Filter) (Filter, error) {
	if filter.To.IsZero() {
		filter.To = time.Now().UTC()
	}
	if filter.From.IsZero() {
		filter.From = filter.To.Add(-24 * time.Hour)
	}
	filter.From = filter.From.UTC()
	filter.To = filter.To.UTC()

	if filter.EventType != "" && filter.EventType != "accepted" && filter.EventType != "error" {
		return Filter{}, fmt.Errorf("%w: unsupported event_type", ErrInvalidRequest)
	}

	return filter, nil
}

func periodSettings(period string) (time.Duration, string, time.Duration, error) {
	switch period {
	case "1h":
		return 5 * time.Minute, "5m", time.Hour, nil
	case "24h", "":
		return time.Hour, "1h", 24 * time.Hour, nil
	case "7d":
		return 12 * time.Hour, "12h", 7 * 24 * time.Hour, nil
	default:
		return 0, "", 0, errors.New("invalid period")
	}
}

func normalizeLimit(limit int, maxLimit int) int {
	if limit <= 0 {
		limit = DefaultApiKeysLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}

	return limit
}

func hasPositiveWindow(filter Filter) bool {
	return filter.From.Before(filter.To)
}

func roundDecimal(value float64, places int) float64 {
	multiplier := math.Pow10(places)
	return math.Round(value*float64(multiplier)) / float64(multiplier)
}

func analyticsQuery(filter Filter) clickhousequeries.AnalyticsQuery {
	return clickhousequeries.AnalyticsQuery{
		From:        filter.From,
		To:          filter.To,
		EventSource: filter.EventSource,
		EventName:   filter.EventName,
		EventType:   filter.EventType,
		Limit:       filter.Limit,
		CursorTime:  filter.CursorTime,
		CursorID:    filter.CursorID,
	}
}

func encodeLatestEventsCursor(cursor latestEventsCursor) (string, error) {
	payload, err := json.Marshal(cursor)
	if err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(payload), nil
}

func decodeLatestEventsCursor(value string) (latestEventsCursor, error) {
	if value == "" {
		return latestEventsCursor{}, nil
	}

	payload, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return latestEventsCursor{}, fmt.Errorf("%w: invalid cursor", ErrInvalidRequest)
	}

	var cursor latestEventsCursor
	if err := json.Unmarshal(payload, &cursor); err != nil {
		return latestEventsCursor{}, fmt.Errorf("%w: invalid cursor", ErrInvalidRequest)
	}
	if cursor.EventTime.IsZero() || cursor.ID == "" {
		return latestEventsCursor{}, fmt.Errorf("%w: invalid cursor", ErrInvalidRequest)
	}

	return cursor, nil
}
