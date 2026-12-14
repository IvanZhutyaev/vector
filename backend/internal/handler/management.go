package handler

import (
	_ "embed"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/IvanZhutyaev/vector/backend/internal/middleware"
	"github.com/IvanZhutyaev/vector/backend/internal/response"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// One statement keeps all dashboard panels on the same PostgreSQL snapshot.
//
//go:embed management.sql
var managementSQL string

func Management(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		owner, _ := r.Context().Value(middleware.UserIDKey).(string)
		if owner == "" {
			response.Error(w, 401, "UNAUTHORIZED", "Войдите в аккаунт.", nil)
			return
		}
		var payload json.RawMessage
		if db != nil {
			err := db.QueryRow(r.Context(), managementSQL, owner).Scan(&payload)
			switch {
			case errors.Is(err, pgx.ErrNoRows):
				response.Error(w, 403, "COMPANY_REQUIRED", "Аналитика доступна владельцу компании.", nil)
				return
			case err == nil:
				response.OK(w, payload)
				return
			default:
				slog.Error("management dashboard query failed", "error", err)
			}
		}
		response.Error(w, 503, "MANAGEMENT_UNAVAILABLE", "Не удалось загрузить аналитику.", nil)
	}
}
