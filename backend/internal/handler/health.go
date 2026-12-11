package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/IvanZhutyaev/vector/backend/internal/aiclient"
	"github.com/IvanZhutyaev/vector/backend/internal/db"
	"github.com/IvanZhutyaev/vector/backend/internal/response"
)

type Health struct {
	ai  *aiclient.Client
	db  *db.Pool
}

func NewHealth(ai *aiclient.Client, database *db.Pool) *Health {
	return &Health{ai: ai, db: database}
}

func (h *Health) Backend(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"service": "backend",
	})
}

func (h *Health) Dependencies(w http.ResponseWriter, r *http.Request) {
	ai, err := h.ai.Health(r.Context())
	if err != nil {
		slog.Error("ai health check failed", "err", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"status": "unavailable",
			"error":  "ai core is unreachable",
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"ai":     ai,
	})
}

func (h *Health) Ready(w http.ResponseWriter, r *http.Request) {
	if h.db == nil || !h.db.Healthy(r.Context()) {
		response.Error(w, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "postgres is not reachable", nil)
		return
	}
	response.OK(w, map[string]string{
		"status":  "ok",
		"service": "postgres",
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
