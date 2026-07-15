package ingest

import (
	"time"

	"realtime-analytics-platform/backend/internal/platform/config"
)

const defaultAddr = ":5002"

type Config struct {
	Addr                string
	PostgresDSN         string
	APIKeyHashSecret    string
	RedisAddr           string
	KafkaBrokers        []string
	KafkaTopic          string
	MaxRequestBodyBytes int64
	MaxBatchEvents      int
	MaxEventBytes       int
	RateLimitPerMinute  int
	ReadinessTimeout    time.Duration
}

func LoadConfig() Config {
	return Config{
		Addr:                config.GetEnv("INGEST_ADDR", defaultAddr),
		PostgresDSN:         config.GetEnv("POSTGRES_DSN", ""),
		APIKeyHashSecret:    config.GetEnv("API_KEY_HASH_SECRET", ""),
		RedisAddr:           config.GetEnv("REDIS_ADDR", ""),
		KafkaBrokers:        config.SplitCSV(config.GetEnv("KAFKA_BROKERS", "localhost:9092")),
		KafkaTopic:          config.GetEnv("KAFKA_TOPIC", "events.raw"),
		MaxRequestBodyBytes: int64(config.GetEnvInt("INGEST_MAX_REQUEST_BODY_BYTES", 1048576)),
		MaxBatchEvents:      config.GetEnvInt("INGEST_MAX_BATCH_EVENTS", 100),
		MaxEventBytes:       config.GetEnvInt("INGEST_MAX_EVENT_BYTES", 65536),
		RateLimitPerMinute:  config.GetEnvInt("INGEST_RATE_LIMIT_PER_MINUTE", 1000),
		ReadinessTimeout:    time.Duration(config.GetEnvInt("INGEST_READINESS_TIMEOUT_SECONDS", 3)) * time.Second,
	}
}
