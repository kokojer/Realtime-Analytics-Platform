package worker

import (
	"os"

	"realtime-analytics-platform/backend/internal/platform/config"
)

const defaultKafkaTopic = "events.raw"

type Config struct {
	ClickHouse   string
	KafkaBrokers string
	KafkaTopic   string
}

func LoadConfig() Config {
	return Config{
		ClickHouse:   os.Getenv("CLICKHOUSE_DSN"),
		KafkaBrokers: os.Getenv("KAFKA_BROKERS"),
		KafkaTopic:   config.GetEnv("KAFKA_TOPIC", defaultKafkaTopic),
	}
}
