//go:build integration

// Package testdb confines integration fixtures to the disposable PostgreSQL database.
package testdb

import (
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Open(t testing.TB) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("VECTOR_TEST_DATABASE_URL")
	if url == "" {
		t.Fatal("set VECTOR_TEST_DATABASE_URL to the disposable vector_test database")
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal("invalid test database configuration")
	}
	c := cfg.ConnConfig
	if c.Host != "127.0.0.1" || c.Database != "vector_test" || c.User != "vector_app" || len(c.Fallbacks) != 0 {
		t.Fatal("expected the loopback CI database and application role")
	}
	pool, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func ID(t testing.TB, pool *pgxpool.Pool, sql string, args ...any) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func Company(t testing.TB, pool *pgxpool.Pool) (owner, company string) {
	t.Helper()
	owner = ID(t, pool, "INSERT INTO users(email) VALUES(gen_random_uuid()::text || '@example.org') RETURNING id")
	company = ID(t, pool, "INSERT INTO companies(owner_id,name) VALUES($1,'Test') RETURNING id", owner)
	return
}
