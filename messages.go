package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxMessageLength = 500
	storeTimeout     = 5 * time.Second
)

type message struct {
	ID        int64     `json:"id"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

// messageStore is what the API needs from a database. Tests use a fake one.
type messageStore interface {
	Ready(ctx context.Context) error
	List(ctx context.Context) ([]message, error)
	Add(ctx context.Context, text string) (message, error)
}

func listMessages(store messageStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if store == nil {
			writeError(w, http.StatusServiceUnavailable, "no database configured")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), storeTimeout)
		defer cancel()
		messages, err := store.List(ctx)
		if err != nil {
			slog.Error("list messages", "error", err)
			writeError(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		writeJSON(w, http.StatusOK, messages)
	}
}

func addMessage(store messageStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if store == nil {
			writeError(w, http.StatusServiceUnavailable, "no database configured")
			return
		}
		var body struct {
			Text string `json:"text"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, `send JSON like {"text": "hello"}`)
			return
		}
		text := strings.TrimSpace(body.Text)
		if text == "" || utf8.RuneCountInString(text) > maxMessageLength || strings.ContainsRune(text, 0) {
			writeError(w, http.StatusBadRequest, "text must be 1 to 500 characters")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), storeTimeout)
		defer cancel()
		saved, err := store.Add(ctx, text)
		if err != nil {
			slog.Error("add message", "error", err)
			writeError(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		writeJSON(w, http.StatusCreated, saved)
	}
}
