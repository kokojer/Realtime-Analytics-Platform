package analytics

import (
	"time"

	"realtime-analytics-platform/backend/internal/domain"
)

type EventsSeriesResult struct {
	Points     []domain.SeriesPoint
	BucketSize string
	From       time.Time
	To         time.Time
}

type LatestEventsResult struct {
	Items      []domain.EventRecord
	Limit      int
	NextCursor string
	HasNext    bool
	Total      uint64
}

type DimensionsResult struct {
	Sources []domain.DimensionSource
}
