package handler

import (
	"errors"
	"net/http"

	"github.com/IvanZhutyaev/vector/backend/internal/middleware"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
	"github.com/IvanZhutyaev/vector/backend/internal/service"
)

type TrustHandler struct {
	service *service.TrustService
}

func NewTrustHandler(trustService *service.TrustService) *TrustHandler {
	return &TrustHandler{service: trustService}
}

func (h *TrustHandler) GetMySummary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.service.GetMySummary(r.Context(), r.Context().Value(middleware.UserIDKey).(string))
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrUserNotFound), errors.Is(err, repository.ErrExecutorNotFound):
			writeError(w, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
		case errors.Is(err, service.ErrTrustRoleRequired):
			writeError(w, http.StatusForbidden, "FORBIDDEN", err.Error(), nil)
		default:
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error(), nil)
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": summary, "error": nil})
}

func (h *TrustHandler) CustomerReliability(w http.ResponseWriter, r *http.Request) {
	targetID := r.PathValue("userId")
	if targetID == "" || targetID == "me" {
		targetID = r.Context().Value(middleware.UserIDKey).(string)
	}
	score, err := h.service.GetCustomerReliability(r.Context(), targetID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": score, "error": nil})
}

func (h *TrustHandler) writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrUserNotFound), errors.Is(err, repository.ErrExecutorNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
	case errors.Is(err, service.ErrTrustRoleRequired):
		writeError(w, http.StatusForbidden, "FORBIDDEN", err.Error(), nil)
	default:
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error(), nil)
	}
}

func (h *TrustHandler) Score(w http.ResponseWriter, r *http.Request) {
	score, err := h.service.GetPublicScore(r.Context(), r.PathValue("id"))
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": score, "error": nil})
}

func (h *TrustHandler) Details(w http.ResponseWriter, r *http.Request) {
	summary, err := h.service.GetPublicTrust(r.Context(), r.PathValue("id"))
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": summary, "error": nil})
}

func (h *TrustHandler) History(w http.ResponseWriter, r *http.Request) {
	events, err := h.service.GetPublicHistory(r.Context(), r.PathValue("id"))
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": events, "error": nil})
}
