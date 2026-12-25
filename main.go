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

func writeJSON(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("write response", "error", err)
	}
}

func writeError(w http.ResponseWriter, code int, message string) {
	writeJSON(w, code, map[string]string{"error": message})
}

// newHandler builds the public API. store is nil when no database is configured.
func newHandler(cfg config, store messageStore) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		host, _ := os.Hostname()
		writeJSON(w, http.StatusOK, map[string]string{"message": cfg.Greeting, "environment": cfg.Environment, "version": version, "pod": host})
	})

	// Liveness: is this process working? It must not depend on the database,
	// because restarting the API does not repair a database.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	// Readiness: can this pod serve requests right now?
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if store != nil {
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer cancel()
			if err := store.Ready(ctx); err != nil {
				slog.Warn("not ready", "error", err)
				writeError(w, http.StatusServiceUnavailable, "database not ready")
				return
			}
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	mux.HandleFunc("GET /messages", listMessages(store))
	mux.HandleFunc("POST /messages", requireAPIKey(cfg.APIKeys, addMessage(store)))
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
		slog.Warn("no API keys set, so new messages are rejected")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var store messageStore
	if cfg.UseDatabase {
		pg, err := openPostgres(ctx)
		if err != nil {
			slog.Error("invalid database settings", "error", err)
			os.Exit(1)
		}
		defer pg.Close()
		store = pg
	} else {
		slog.Warn("no database configured, so /messages is unavailable")
	}

	srv := &http.Server{Addr: ":8080", Handler: newHandler(cfg, store), ReadHeaderTimeout: 5 * time.Second}
	// Metrics get their own port so they are not exposed with the public API.
	metricsSrv := &http.Server{Addr: ":9090", Handler: newMetricsHandler(), ReadHeaderTimeout: 5 * time.Second}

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
