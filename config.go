package main

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
)

// config holds the settings that differ between environments. They come from
// environment variables, so one image can run anywhere.
type config struct {
	Environment string
	Greeting    string
	LogLevel    slog.Level
	// APIKeys may hold several keys, so that a new one can be introduced before
	// the old one is removed. Never log these.
	APIKeys []string
	// UseDatabase is true when PGHOST is set.
	UseDatabase bool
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
		UseDatabase: os.Getenv("PGHOST") != "",
	}
	if err := cfg.LogLevel.UnmarshalText([]byte(envOr("LOG_LEVEL", "info"))); err != nil {
		return config{}, fmt.Errorf("LOG_LEVEL: %w", err)
	}
	for key := range strings.SplitSeq(os.Getenv("API_KEYS"), ",") {
		if key = strings.TrimSpace(key); key != "" {
			cfg.APIKeys = append(cfg.APIKeys, key)
		}
	}
	return cfg, nil
}
