package queries

import (
	"fmt"
	"strings"
	"time"
)

type AnalyticsQuery struct {
	From        time.Time
	To          time.Time
	EventSource string
	EventName   string
	EventType   string
	Limit       int
	CursorTime  time.Time
	CursorID    string
}

func Summary(filter AnalyticsQuery) (string, []any) {
	where, args := analyticsWhere(filter, "minute")

	return fmt.Sprintf(`
		SELECT
			coalesce(sum(events_count), 0) AS total_events,
			coalesce(sumIf(events_count, event_type = 'error'), 0) AS errors
		FROM events_by_minute
		%s
	`, where), args
}

func EventsSeries(filter AnalyticsQuery, step time.Duration) (string, []any) {
	where, args := analyticsWhere(filter, "minute")

	return fmt.Sprintf(`
		SELECT
			toStartOfInterval(minute, %s) AS bucket_start,
			coalesce(sumIf(events_count, event_type = 'accepted'), 0) AS accepted,
			coalesce(sumIf(events_count, event_type = 'error'), 0) AS error
		FROM events_by_minute
		%s
		GROUP BY bucket_start
		ORDER BY bucket_start ASC
	`, intervalExpression(step), where), args
}

func LatestEvents(filter AnalyticsQuery) (string, []any) {
	where, args := analyticsWhere(filter, "event_time")
	if !filter.CursorTime.IsZero() && filter.CursorID != "" {
		where += " AND (event_time < ? OR (event_time = ? AND id < toUUID(?)))"
		args = append(args, filter.CursorTime, filter.CursorTime, filter.CursorID)
	}
	args = append(args, filter.Limit)

	return fmt.Sprintf(`
		SELECT toString(id), event_time, event_source, event_name, event_type, payload
		FROM events_raw
		%s
		ORDER BY event_time DESC, id DESC
		LIMIT ?
	`, where), args
}

func CountEvents(filter AnalyticsQuery) (string, []any) {
	where, args := analyticsWhere(filter, "event_time")

	return fmt.Sprintf(`
		SELECT count()
		FROM events_raw
		%s
	`, where), args
}

func Dimensions(filter AnalyticsQuery) (string, []any) {
	return `
		SELECT event_source, groupArray(event_name) AS event_names
		FROM (
			SELECT DISTINCT event_source, event_name
			FROM events_by_source_name
			WHERE last_seen >= ?
			  AND first_seen < ?
			ORDER BY event_source ASC, event_name ASC
		)
		GROUP BY event_source
		ORDER BY event_source ASC
	`, []any{filter.From, filter.To}
}

func analyticsWhere(filter AnalyticsQuery, timeColumn string) (string, []any) {
	conditions := []string{timeColumn + " >= ?", timeColumn + " < ?"}
	args := []any{filter.From, filter.To}

	if filter.EventSource != "" {
		conditions = append(conditions, "event_source = ?")
		args = append(args, filter.EventSource)
	}
	if filter.EventName != "" {
		conditions = append(conditions, "event_name = ?")
		args = append(args, filter.EventName)
	}
	if filter.EventType != "" {
		conditions = append(conditions, "event_type = ?")
		args = append(args, filter.EventType)
	}

	return "WHERE " + strings.Join(conditions, " AND "), args
}

func intervalExpression(step time.Duration) string {
	switch step {
	case 5 * time.Minute:
		return "INTERVAL 5 minute"
	case time.Hour:
		return "INTERVAL 1 hour"
	case 12 * time.Hour:
		return "INTERVAL 12 hour"
	default:
		return "INTERVAL 1 hour"
	}
}
