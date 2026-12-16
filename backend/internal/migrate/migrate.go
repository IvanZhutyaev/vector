package migrate

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

func versions() ([]string, error) {
	entries, err := migrationFS.ReadDir("migrations")
	if err != nil {
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	return files, nil // ReadDir is sorted by filename.
}

func checkHistory(ctx context.Context, tx pgx.Tx, production bool) error {
	if !production {
		return nil
	}
	var demo bool
	err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM schema_migrations
 WHERE left(version,3) IN ('010','015','016','019','021','022','025'))`).Scan(&demo)
	if err != nil {
		return err
	}
	if demo {
		return errors.New("demo migration history detected: use a clean production database and a reviewed data import")
	}
	return nil
}

// Check runs under the unprivileged API role. Only the release job migrates production.
func Check(ctx context.Context, pool *pgxpool.Pool) error {
	return pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		if err := checkHistory(ctx, tx, true); err != nil {
			return err
		}
		files, err := versions()
		if err != nil {
			return err
		}
		var ready bool
		if err := tx.QueryRow(ctx, `SELECT current_user='vector_app' AND count(*)=$2
      FROM schema_migrations WHERE version=ANY($1::text[])`, files, len(files)).Scan(&ready); err != nil {
			return err
		}
		if !ready {
			return errors.New("wrong runtime role or pending migrations")
		}
		return nil
	})
}

// Apply the schema and grants atomically, serializing concurrent release jobs.
func ApplyMigrations(ctx context.Context, pool *pgxpool.Pool, production bool, password string) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(1872334201);
    CREATE TABLE IF NOT EXISTS schema_migrations (
     version VARCHAR(255) PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    )`)
		if err != nil {
			return err
		}
		if err := checkHistory(ctx, tx, production); err != nil {
			return err
		}
		files, err := versions()
		if err != nil {
			return err
		}
		for _, f := range files {
			var applied bool
			if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1)", f).Scan(&applied); err != nil {
				return err
			}
			if applied {
				continue
			}
			content, err := migrationFS.ReadFile("migrations/" + f)
			if err != nil {
				return err
			}
			sql, _, _ := strings.Cut(string(content), "-- DOWN")
			if _, err := tx.Exec(ctx, sql); err != nil {
				return fmt.Errorf("%s: %w", f, err)
			}
			if _, err := tx.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", f); err != nil {
				return err
			}
			slog.Info("migration staged", "file", f)
		}
		if !production {
			return nil
		}
		// Credentials are validated by the release command. PostgreSQL does not
		// support bind parameters in CREATE ROLE. Quote the literal on the server.
		var exists bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT FROM pg_roles WHERE rolname='vector_app')").Scan(&exists); err != nil {
			return err
		}
		if !exists {
			if len(password) < 32 {
				return errors.New("missing runtime role password")
			}
			var statement string
			if err := tx.QueryRow(ctx, "SELECT format('CREATE ROLE vector_app LOGIN PASSWORD %L', $1::text)", password).Scan(&statement); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, statement); err != nil {
				return errors.New("could not initialize runtime role")
			}
		}
		_, err = tx.Exec(ctx, `REVOKE CREATE ON SCHEMA public FROM PUBLIC;
    GRANT USAGE ON SCHEMA public TO vector_app;
    GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO vector_app;
    REVOKE INSERT, UPDATE, DELETE ON schema_migrations FROM vector_app;
    REVOKE UPDATE, DELETE ON activity_log FROM vector_app;
    GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO vector_app`)
		return err
	})
}
