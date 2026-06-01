package ingest

import "realtime-analytics-platform/backend/internal/platform/config"

const defaultAddr = ":8081"

type Config struct {
	Addr string
}

func LoadConfig() Config {
	return Config{
		Addr: config.GetEnv("INGEST_ADDR", defaultAddr),
	}
}
