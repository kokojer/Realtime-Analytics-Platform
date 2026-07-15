package api

import "realtime-analytics-platform/backend/internal/platform/config"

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
		RedisDB:            config.GetEnvInt("REDIS_DB", 0),
		CORSAllowedOrigins: config.SplitCSV(config.GetEnv("CORS_ALLOWED_ORIGINS", "")),
	}
}
