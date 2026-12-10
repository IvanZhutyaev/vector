package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/IvanZhutyaev/vector/backend/internal/aiclient"
)

type Health struct {
	ai *aiclient.Client
}

func NewHealth(ai *aiclient.Client) *Health {
	return &Health{ai: ai}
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

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
