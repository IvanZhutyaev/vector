package migrate

import (
	"context"
	"embed"
	"log/slog"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// ApplyMigrations применяет все не применённые SQL-миграции из встроенного вложения.
// Миграции отслеживаются через таблицу schema_migrations.
func ApplyMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)
	if err != nil {
		return err
	}

	entries, err := migrationFS.ReadDir("migrations")
	if err != nil {
		return err
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)

	for _, f := range files {
		var applied bool
		err := pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = $1)", f).Scan(&applied)
		if err != nil {
			return err
		}
		if applied {
			continue
		}

		content, err := migrationFS.ReadFile("migrations/" + f)
		if err != nil {
			return err
		}

		sql := string(content)
		// Берём только UP-часть (до "-- DOWN")
		if parts := strings.Split(sql, "-- DOWN"); len(parts) > 1 {
			sql = strings.TrimSpace(parts[0])
		} else {
			sql = strings.TrimSpace(sql)
		}
		if sql == "" {
			continue
		}

		tx, err := pool.Begin(ctx)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, sql)
		if err != nil {
			if rbErr := tx.Rollback(ctx); rbErr != nil {
				slog.Error("migration rollback failed", "file", f, "err", rbErr)
			}
			return err
		}
		_, err = tx.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", f)
		if err != nil {
			if rbErr := tx.Rollback(ctx); rbErr != nil {
				slog.Error("migration rollback failed", "file", f, "err", rbErr)
			}
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}

		slog.Info("migration applied", "file", f)
	}

	return nil
}
