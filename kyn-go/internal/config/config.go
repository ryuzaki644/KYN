package config

import (
	"errors"
	"os"
)

type Config struct {
	Port    string
	Env     string
	Version string
}

func Load() (Config, error) {
	version := os.Getenv("APP_VERSION")
	if version == "" {
		// Fail fast: return an empty Config plus an error.
		return Config{}, errors.New("APP_VERSION is required")
	}

	return Config{
		Port:    getEnv("PORT", "8080"),
		Env:     getEnv("APP_ENV", "dev"),
		Version: version,
	}, nil // nil error = success
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
