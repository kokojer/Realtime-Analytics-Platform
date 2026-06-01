package api

import (
	"strconv"
	"strings"

	"realtime-analytics-platform/backend/internal/platform/config"
)

const defaultAddr = ":5001"

type Config struct {
	Addr               string
	PostgresDSN        string
	ClickHouseDSN      string
	APIKeyIssuerSecret string
	APIKeyHashSecret   string
	APIKeyPrefix       string
	RedisAddr          string
	RedisPassword      string
	RedisDB            int
	CORSAllowedOrigins []string
}

func LoadConfig() Config {
	return Config{
		Addr:               config.GetEnv("API_ADDR", defaultAddr),
		PostgresDSN:        config.GetEnv("POSTGRES_DSN", ""),
		ClickHouseDSN:      config.GetEnv("CLICKHOUSE_DSN", ""),
		APIKeyIssuerSecret: config.GetEnv("API_KEY_ISSUER_SECRET", ""),
		APIKeyHashSecret:   config.GetEnv("API_KEY_HASH_SECRET", ""),
		APIKeyPrefix:       config.GetEnv("API_KEY_PREFIX", "rap_live"),
		RedisAddr:          config.GetEnv("REDIS_ADDR", ""),
		RedisPassword:      config.GetEnv("REDIS_PASSWORD", ""),
		RedisDB:            parseInt(config.GetEnv("REDIS_DB", "0"), 0),
		CORSAllowedOrigins: splitCSV(config.GetEnv("CORS_ALLOWED_ORIGINS", "")),
	}
}

func parseInt(value string, fallback int) int {
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func splitCSV(value string) []string {
	if value == "" {
		return nil
	}

	parts := strings.Split(value, ",")
	items := make([]string, 0, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(part)
		if item != "" {
			items = append(items, item)
		}
	}

	return items
}
