package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/IvanZhutyaev/vector/backend/internal/aiclient"
	"github.com/IvanZhutyaev/vector/backend/internal/config"
	"github.com/IvanZhutyaev/vector/backend/internal/db"
	"github.com/IvanZhutyaev/vector/backend/internal/handler"
	"github.com/IvanZhutyaev/vector/backend/internal/migrate"
)

func main() {
	cfg := config.Load()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	database, err := db.New(cfg.DatabaseURL)
	if err != nil {
		slog.Warn("database setup failed", "err", err)
	}

	if database != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := migrate.ApplyMigrations(ctx, database.Pool); err != nil {
			slog.Warn("auto migration failed", "err", err)
		}
		defer database.Close()
	}

	client := aiclient.New(cfg.AIBaseURL)
	health := handler.NewHealth(client, database)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health.Backend)
	mux.HandleFunc("GET /health/dependencies", health.Dependencies)
	mux.HandleFunc("GET /health/ready", health.Ready)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           withCORS(cfg.CORSOrigin, mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	logger.Info("backend listening",
		"port", cfg.Port,
		"ai_base_url", cfg.AIBaseURL,
		"database_configured", cfg.DatabaseURL != "",
		"database_connected", database != nil,
	)

	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server stopped", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		logger.Error("shutdown", "err", err)
		os.Exit(1)
	}
	if database != nil {
		database.Close()
	}
}

func withCORS(origin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
