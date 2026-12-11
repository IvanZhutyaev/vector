package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	"github.com/IvanZhutyaev/vector/backend/internal/config"
	"github.com/jackc/pgx/v5"
)

func main() {
	direction := flag.String("direction", "up", "migration direction: up or down")
	flag.Parse()

	cfg := config.Load()
	if cfg.DatabaseURL == "" {
		slog.Error("DATABASE_URL is not set")
		os.Exit(1)
	}

	conn, err := pgx.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		slog.Error("connect to postgres failed", "err", err)
		os.Exit(1)
	}
	defer conn.Close(context.Background())

	migrationsDir := "../internal/migrate/migrations"
	absDir, err := filepath.Abs(migrationsDir)
	if err != nil {
		slog.Error("resolve migrations dir", "err", err)
		os.Exit(1)
	}

	entries, err := os.ReadDir(absDir)
	if err != nil {
		slog.Error("read migrations dir", "err", err)
		os.Exit(1)
	}

	var files []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		files = append(files, e.Name())
	}
	sort.Strings(files)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	for _, f := range files {
		select {
		case <-ctx.Done():
			slog.Info("migration interrupted")
			os.Exit(0)
		default:
		}

		path := filepath.Join(absDir, f)
		raw, err := os.ReadFile(path)
		if err != nil {
			slog.Error("read migration", "file", f, "err", err)
			os.Exit(1)
		}
		sql := string(raw)

		if *direction == "down" {
			parts := strings.Split(sql, "-- DOWN")
			if len(parts) < 2 {
				slog.Warn("no DOWN section, skipping", "file", f)
				continue
			}
			sql = strings.TrimSpace(parts[1])
		} else {
			parts := strings.Split(sql, "-- DOWN")
			sql = strings.TrimSpace(parts[0])
		}

		if sql == "" {
			continue
		}

		if _, err := conn.Exec(ctx, sql); err != nil {
			slog.Error("apply migration failed", "file", f, "err", err)
			os.Exit(1)
		}
		slog.Info("migration applied", "file", f, "direction", *direction)
	}

	slog.Info("migrations complete")
}