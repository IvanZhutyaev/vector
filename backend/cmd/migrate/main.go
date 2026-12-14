package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"time"

	"github.com/IvanZhutyaev/vector/backend/internal/config"
	"github.com/IvanZhutyaev/vector/backend/internal/migrate"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	direction := flag.String("direction", "up", "only tracked forward migrations are supported")
	flag.Parse()
	cfg := config.Load()
	password := os.Getenv("APP_DB_PASSWORD")
	if cfg.DatabaseURL == "" || *direction != "up" || flag.NArg() != 0 || (cfg.Production && len(password) < 32) {
		slog.Error("check database credentials and migration direction")
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("invalid database configuration")
		os.Exit(1)
	}
	defer pool.Close()
	if err := migrate.ApplyMigrations(ctx, pool, cfg.Production, password); err != nil {
		slog.Error("migration failed", "err", err)
		os.Exit(1)
	}
	slog.Info("schema ready")
}
