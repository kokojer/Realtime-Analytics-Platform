package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"realtime-analytics-platform/backend/internal/domain"
)

const (
	secondLayout          = "2006-01-02T15:04:05Z"
	latestEventsMaxIndex = 199
)

type LiveRepository struct {
	client *Client
}

func NewLiveRepository(client *Client) *LiveRepository {
	return &LiveRepository{client: client}
}

func (repo *LiveRepository) Snapshot(ctx context.Context, from time.Time, to time.Time) (domain.LiveSnapshot, error) {
	from = from.UTC().Truncate(time.Second)
	to = to.UTC().Truncate(time.Second)
	if !from.Before(to) {
		return domain.LiveSnapshot{}, fmt.Errorf("from must be before to")
	}

	dimensions := make(map[string]map[string]struct{})
	counters := make([]domain.LiveCounter, 0, int(to.Sub(from)/time.Second))
	latestEvents := make([]domain.EventRecord, 0)

	for second := from; second.Before(to); second = second.Add(time.Second) {
		keySecond := second.Format(secondLayout)
		counter, err := repo.counter(ctx, keySecond, second)
		if err != nil {
			return domain.LiveSnapshot{}, err
		}
		if len(counter.Series) > 0 || counter.TotalDelta > 0 {
			counters = append(counters, counter)
		}

		if err := repo.addDimensions(ctx, keySecond, dimensions); err != nil {
			return domain.LiveSnapshot{}, err
		}

		events, err := repo.latestEvents(ctx, keySecond)
		if err != nil {
			return domain.LiveSnapshot{}, err
		}
		latestEvents = append(latestEvents, events...)
	}

	sort.Slice(latestEvents, func(i int, j int) bool {
		return latestEvents[i].EventTime.After(latestEvents[j].EventTime)
	})

	return domain.LiveSnapshot{
		ServerTime:   to,
		From:         from,
		To:           to,
		Counters:     counters,
		Dimensions:   dimensionSources(dimensions),
		LatestEvents: latestEvents,
	}, nil
}

func (repo *LiveRepository) counter(ctx context.Context, keySecond string, second time.Time) (domain.LiveCounter, error) {
	values, err := repo.client.HGetAll(ctx, liveKey(keySecond, "series"))
	if err != nil {
		return domain.LiveCounter{}, err
	}

	seriesByKey := make(map[string]domain.LiveCounterPoint)
	for field, rawCount := range values {
		parts := strings.Split(field, "|")
		if len(parts) != 3 {
			continue
		}

		count, err := strconv.ParseUint(rawCount, 10, 64)
		if err != nil {
			continue
		}

		seriesKey := parts[0] + "|" + parts[1]
		point := seriesByKey[seriesKey]
		point.EventSource = parts[0]
		point.EventName = parts[1]
		switch parts[2] {
		case "accepted":
			point.Accepted += count
		case "error":
			point.Error += count
		default:
			continue
		}
		seriesByKey[seriesKey] = point
	}

	series := make([]domain.LiveCounterPoint, 0, len(seriesByKey))
	for _, point := range seriesByKey {
		series = append(series, point)
	}
	sort.Slice(series, func(i int, j int) bool {
		if series[i].EventSource == series[j].EventSource {
			return series[i].EventName < series[j].EventName
		}
		return series[i].EventSource < series[j].EventSource
	})

	totalDelta, err := repo.totalDelta(ctx, keySecond)
	if err != nil {
		return domain.LiveCounter{}, err
	}

	return domain.LiveCounter{
		BucketStart: second,
		BucketEnd:   second.Add(time.Second),
		TotalDelta:  totalDelta,
		Series:      series,
	}, nil
}

func (repo *LiveRepository) addDimensions(ctx context.Context, keySecond string, dimensions map[string]map[string]struct{}) error {
	values, err := repo.client.SMembers(ctx, liveKey(keySecond, "dimensions"))
	if err != nil {
		return err
	}

	for _, value := range values {
		parts := strings.Split(value, "|")
		if len(parts) != 2 {
			continue
		}
		if dimensions[parts[0]] == nil {
			dimensions[parts[0]] = make(map[string]struct{})
		}
		dimensions[parts[0]][parts[1]] = struct{}{}
	}

	return nil
}

func (repo *LiveRepository) latestEvents(ctx context.Context, keySecond string) ([]domain.EventRecord, error) {
	values, err := repo.client.LRange(ctx, liveKey(keySecond, "latest_events"), 0, latestEventsMaxIndex)
	if err != nil {
		return nil, err
	}

	events := make([]domain.EventRecord, 0, len(values))
	for _, value := range values {
		var event domain.EventRecord
		if err := json.Unmarshal([]byte(value), &event); err != nil {
			continue
		}
		events = append(events, event)
	}

	return events, nil
}

func (repo *LiveRepository) totalDelta(ctx context.Context, keySecond string) (uint64, error) {
	value, err := repo.client.Get(ctx, liveKey(keySecond, "total_events"))
	if err != nil {
		if errors.Is(err, ErrNil) {
			return 0, nil
		}
		return 0, err
	}
	if value == "" {
		return 0, nil
	}

	totalDelta, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return 0, nil
	}

	return totalDelta, nil
}

func liveKey(second string, suffix string) string {
	return fmt.Sprintf("live:sec:%s:%s", second, suffix)
}

func dimensionSources(dimensions map[string]map[string]struct{}) []domain.DimensionSource {
	sources := make([]domain.DimensionSource, 0, len(dimensions))
	for source, eventNames := range dimensions {
		names := make([]string, 0, len(eventNames))
		for eventName := range eventNames {
			names = append(names, eventName)
		}
		sort.Strings(names)
		sources = append(sources, domain.DimensionSource{EventSource: source, EventNames: names})
	}
	sort.Slice(sources, func(i int, j int) bool {
		return sources[i].EventSource < sources[j].EventSource
	})

	return sources
}
