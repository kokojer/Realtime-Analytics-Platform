package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	platformclickhouse "realtime-analytics-platform/backend/internal/platform/clickhouse"
	"realtime-analytics-platform/backend/internal/platform/config"
)

const secondLayout = "2006-01-02T15:04:05Z"
const seedAPIKeyID = "00000000-0000-4000-8000-000000000001"

type eventRecord struct {
	ID          string         `json:"id"`
	EventTime   time.Time      `json:"event_time"`
	EventSource string         `json:"event_source"`
	EventName   string         `json:"event_name"`
	EventType   string         `json:"event_type"`
	Payload     map[string]any `json:"payload"`
}

func main() {
	at := flag.String("at", "", "UTC second in RFC3339 format, for example 2026-05-29T08:20:30Z")
	ttl := flag.Duration("ttl", 2*time.Minute, "TTL for generated Redis keys")
	flag.Parse()

	if *at == "" {
		log.Fatal("missing required -at value, for example: go run ./cmd/seed-live-redis -at 2026-05-29T08:20:30Z")
	}

	second, err := time.Parse(time.RFC3339, *at)
	if err != nil {
		log.Fatalf("invalid -at value: %v", err)
	}
	second = second.UTC().Truncate(time.Second)

	if err := config.LoadDotEnv(); err != nil {
		log.Printf("env file loading skipped: %v", err)
	}

	redisURL := os.Getenv("REDIS_ADDR")
	if redisURL == "" {
		log.Fatal("REDIS_ADDR is empty")
	}

	options, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Fatalf("invalid REDIS_ADDR: %v", err)
	}

	ctx := context.Background()
	client := redis.NewClient(options)
	defer func() {
		_ = client.Close()
	}()

	clickHouseDSN := os.Getenv("CLICKHOUSE_DSN")
	if clickHouseDSN == "" {
		log.Fatal("CLICKHOUSE_DSN is empty")
	}

	clickHouseDB, err := platformclickhouse.Open(clickHouseDSN)
	if err != nil {
		log.Fatalf("open ClickHouse: %v", err)
	}
	defer func() {
		_ = clickHouseDB.Close()
	}()

	if err := clickHouseDB.PingContext(ctx); err != nil {
		log.Fatalf("ping ClickHouse: %v", err)
	}

	keySecond := second.Format(secondLayout)
	events := buildEvents(second)
	keys := []string{
		liveKey(keySecond, "series"),
		liveKey(keySecond, "dimensions"),
		liveKey(keySecond, "latest_events"),
		liveKey(keySecond, "total_events"),
	}

	if err := client.Del(ctx, keys...).Err(); err != nil {
		log.Fatalf("delete old live keys: %v", err)
	}

	if err := client.HSet(ctx, liveKey(keySecond, "series"), map[string]any{
		"website|page_view|accepted":        12,
		"website|checkout_failed|error":     2,
		"mobile|app_open|accepted":          7,
		"backend|webhook_received|accepted": 4,
	}).Err(); err != nil {
		log.Fatalf("write live series: %v", err)
	}

	if err := client.SAdd(ctx, liveKey(keySecond, "dimensions"),
		"website|page_view",
		"website|checkout_failed",
		"mobile|app_open",
		"backend|webhook_received",
	).Err(); err != nil {
		log.Fatalf("write live dimensions: %v", err)
	}

	encodedEvents, err := encodeEvents(events)
	if err != nil {
		log.Fatalf("encode live events: %v", err)
	}
	if err := client.LPush(ctx, liveKey(keySecond, "latest_events"), encodedEvents...).Err(); err != nil {
		log.Fatalf("write latest events: %v", err)
	}

	if err := client.Set(ctx, liveKey(keySecond, "total_events"), "25", *ttl).Err(); err != nil {
		log.Fatalf("write total events: %v", err)
	}
	for _, key := range keys[:3] {
		if err := client.Expire(ctx, key, *ttl).Err(); err != nil {
			log.Fatalf("set key ttl: %v", err)
		}
	}

	if err := seedClickHouse(ctx, clickHouseDB, second, events); err != nil {
		log.Fatalf("seed ClickHouse events_raw: %v", err)
	}

	fmt.Printf("Seeded live Redis data for %s\n", keySecond)
	fmt.Printf("Seeded ClickHouse events_raw rows: %d\n", len(events))
	fmt.Println("Keys:")
	for _, key := range keys {
		fmt.Printf("- %s\n", key)
	}
}

func buildEvents(second time.Time) []eventRecord {
	specs := []struct {
		source    string
		name      string
		eventType string
		count     int
		payload   map[string]any
	}{
		{
			source:    "website",
			name:      "page_view",
			eventType: "accepted",
			count:     12,
			payload: map[string]any{
				"url": "/dashboard",
			},
		},
		{
			source:    "website",
			name:      "checkout_failed",
			eventType: "error",
			count:     2,
			payload: map[string]any{
				"reason": "test_error",
			},
		},
		{
			source:    "mobile",
			name:      "app_open",
			eventType: "accepted",
			count:     7,
			payload: map[string]any{
				"platform": "ios",
			},
		},
		{
			source:    "backend",
			name:      "webhook_received",
			eventType: "accepted",
			count:     4,
			payload: map[string]any{
				"provider": "seed",
			},
		},
	}

	events := make([]eventRecord, 0, 25)
	index := 1
	for _, spec := range specs {
		for item := 0; item < spec.count; item++ {
			payload := make(map[string]any, len(spec.payload)+3)
			for key, value := range spec.payload {
				payload[key] = value
			}
			payload["manual"] = true
			payload["seed_index"] = index
			payload["seed_second"] = second.Format(secondLayout)

			events = append(events, eventRecord{
				ID:          seedEventID(second, index),
				EventTime:   second.Add(time.Duration(item) * time.Millisecond),
				EventSource: spec.source,
				EventName:   spec.name,
				EventType:   spec.eventType,
				Payload:     payload,
			})
			index++
		}
	}

	return events
}

func encodeEvents(events []eventRecord) ([]any, error) {
	values := make([]any, 0, len(events))
	for _, event := range events {
		value, err := json.Marshal(event)
		if err != nil {
			return nil, err
		}
		values = append(values, string(value))
	}

	return values, nil
}

func seedClickHouse(ctx context.Context, db *sql.DB, _ time.Time, events []eventRecord) error {
	apiKeyID, err := uuid.Parse(seedAPIKeyID)
	if err != nil {
		return fmt.Errorf("parse seed api key id: %w", err)
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin batch: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO events_raw
			(id, event_time, received_at, event_name, event_source, event_type, payload, api_key_id)
	`)
	if err != nil {
		return fmt.Errorf("prepare insert: %w", err)
	}
	defer func() {
		_ = stmt.Close()
	}()

	receivedAt := time.Now().UTC()
	for _, event := range events {
		eventID, err := uuid.Parse(event.ID)
		if err != nil {
			return fmt.Errorf("parse event id %s: %w", event.ID, err)
		}

		payload, err := json.Marshal(event.Payload)
		if err != nil {
			return fmt.Errorf("encode payload: %w", err)
		}

		if _, err := stmt.ExecContext(
			ctx,
			eventID,
			event.EventTime,
			receivedAt,
			event.EventName,
			event.EventSource,
			event.EventType,
			string(payload),
			apiKeyID,
		); err != nil {
			return fmt.Errorf("insert event %s: %w", event.ID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit batch: %w", err)
	}

	return nil
}

func seedEventID(second time.Time, index int) string {
	return fmt.Sprintf("00000000-0000-4000-8000-%012x", second.Unix()*1000+int64(index))
}

func liveKey(second string, suffix string) string {
	return fmt.Sprintf("live:sec:%s:%s", second, suffix)
}
