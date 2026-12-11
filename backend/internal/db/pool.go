package db

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Pool wraps pgxpool.Pool and provides a nil-safe health check.
type Pool struct {
	*pgxpool.Pool
}

// New creates a connection pool if databaseURL is non-empty.
// If the pool cannot be created or the database does not answer ping,
// the error is logged and a nil pool is returned. The caller must not crash.
func New(databaseURL string) (*Pool, error) {
	if databaseURL == "" {
		slog.Info("database URL is empty, running without Postgres")
		return nil, nil
	}

	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		slog.Warn("failed to create database pool", "err", err)
		return nil, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		slog.Warn("database ping failed", "err", err)
		pool.Close()
		return nil, nil
	}

	slog.Info("database pool connected")
	return &Pool{Pool: pool}, nil
}

// Healthy returns true when the pool exists and can ping the database.
func (p *Pool) Healthy(ctx context.Context) bool {
	if p == nil || p.Pool == nil {
		return false
	}
	return p.Ping(ctx) == nil
}