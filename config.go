package main

import (
	"fmt"
	"log/slog"
	"os"
)

// config holds the settings that differ between environments. They come from
// environment variables, so one image can run anywhere.
type config struct {
	Environment string
	Greeting    string
	LogLevel    slog.Level
}

func envOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

// loadConfig rejects bad settings, so a mistake stops the app at startup
// instead of causing surprises later.
func loadConfig() (config, error) {
	cfg := config{
		Environment: envOr("ENVIRONMENT", "local"),
		Greeting:    envOr("GREETING", "Hello!"),
	}
	if err := cfg.LogLevel.UnmarshalText([]byte(envOr("LOG_LEVEL", "info"))); err != nil {
		return config{}, fmt.Errorf("LOG_LEVEL: %w", err)
	}
	return cfg, nil
}
