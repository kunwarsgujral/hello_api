package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// version is set at build time to the git commit.
var version = "dev"

func writeJSON(w http.ResponseWriter, body map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("write response", "error", err)
	}
}

func newHandler(cfg config) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		host, _ := os.Hostname()
		writeJSON(w, map[string]string{"message": cfg.Greeting, "environment": cfg.Environment, "version": version, "pod": host})
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /private", requireAPIKey(cfg.APIKeys, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"message": "You have a valid API key", "environment": cfg.Environment})
	}))
	return withMetrics(mux)
}

func main() {
	cfg, err := loadConfig()
	if err != nil {
		slog.Error("invalid configuration", "error", err)
		os.Exit(1)
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel})))

	if len(cfg.APIKeys) == 0 {
		slog.Warn("no API keys set, so /private rejects every request")
	}

	srv := &http.Server{Addr: ":8080", Handler: newHandler(cfg), ReadHeaderTimeout: 5 * time.Second}
	// Metrics get their own port so they are not exposed with the public API.
	metricsSrv := &http.Server{Addr: ":9090", Handler: newMetricsHandler(), ReadHeaderTimeout: 5 * time.Second}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	for _, server := range []*http.Server{srv, metricsSrv} {
		go func() {
			slog.Info("listening", "address", server.Addr, "version", version, "environment", cfg.Environment)
			if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
				slog.Error("server failed", "error", err)
				os.Exit(1)
			}
		}()
	}

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, server := range []*http.Server{srv, metricsSrv} {
		if err := server.Shutdown(shutdownCtx); err != nil {
			slog.Error("shutdown", "error", err)
		}
	}
}
