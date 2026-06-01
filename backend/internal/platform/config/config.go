package config

import (
	"os"

	"github.com/joho/godotenv"
)

func LoadDotEnv() error {
	for _, path := range []string{".env", "backend/.env"} {
		if _, err := os.Stat(path); err == nil {
			return godotenv.Load(path)
		}
	}

	return nil
}

func GetEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
