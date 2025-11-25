package config

import (
	"errors"
	"os"
)

// Config drives the HTTP server and database connectivity.
type Config struct {
	ServerAddr  string
	DatabaseURL string
}

// Load builds the configuration from environment variables.
func Load() (Config, error) {
	cfg := Config{
		ServerAddr:  getEnv("SERVER_ADDR", ":8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL must be set")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
