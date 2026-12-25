package main

import (
	"context"
	"errors"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const schema = `CREATE TABLE IF NOT EXISTS messages (
	id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
	text       TEXT NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
)`

type postgresStore struct {
	pool        *pgxpool.Pool
	schemaReady atomic.Bool
}

// openPostgres reads the standard PGHOST, PGUSER, PGPASSWORD and PGDATABASE
// variables. It does not wait for the database: the API starts anyway and
// reports itself as not ready until the database answers.
func openPostgres(ctx context.Context) (*postgresStore, error) {
	pool, err := pgxpool.New(ctx, "")
	if err != nil {
		return nil, err
	}
	s := &postgresStore{pool: pool}
	go s.createSchema(ctx)
	return s, nil
}

func (s *postgresStore) createSchema(ctx context.Context) {
	for {
		attempt, cancel := context.WithTimeout(ctx, storeTimeout)
		_, err := s.pool.Exec(attempt, schema)
		cancel()
		if err == nil {
			s.schemaReady.Store(true)
			slog.Info("database ready")
			return
		}
		slog.Warn("waiting for the database", "error", err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
}

func (s *postgresStore) Close() { s.pool.Close() }

func (s *postgresStore) Ready(ctx context.Context) error {
	if !s.schemaReady.Load() {
		return errors.New("tables not created yet")
	}
	return s.pool.Ping(ctx)
}

func (s *postgresStore) List(ctx context.Context) ([]message, error) {
	rows, err := s.pool.Query(ctx, "SELECT id, text, created_at FROM messages ORDER BY id DESC LIMIT 50")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[message])
}

func (s *postgresStore) Add(ctx context.Context, text string) (message, error) {
	m := message{Text: text}
	err := s.pool.QueryRow(ctx, "INSERT INTO messages (text) VALUES ($1) RETURNING id, created_at", text).Scan(&m.ID, &m.CreatedAt)
	return m, err
}
