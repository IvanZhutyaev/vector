package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/IvanZhutyaev/vector/backend/internal/aiclient"
	"github.com/IvanZhutyaev/vector/backend/internal/middleware"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
	"github.com/IvanZhutyaev/vector/backend/internal/service"
)

type AdminHandler struct {
	service *service.AdminService
	ai      *aiclient.Client
}

func NewAdminHandler(adminService *service.AdminService, ai *aiclient.Client) *AdminHandler {
	return &AdminHandler{service: adminService, ai: ai}
}

func (h *AdminHandler) userID(r *http.Request) string {
	return r.Context().Value(middleware.UserIDKey).(string)
}

func pageParams(r *http.Request) (int, int) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

func (h *AdminHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	limit, offset := pageParams(r)
	users, total, err := h.service.ListUsers(
		r.Context(), h.userID(r),
		r.URL.Query().Get("role"), r.URL.Query().Get("status"), limit, offset,
	)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    map[string]any{"items": users, "total": total, "limit": limit, "offset": offset},
		"error":   nil,
	})
}

func (h *AdminHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	limit, offset := pageParams(r)
	tasks, total, err := h.service.ListTasks(r.Context(), h.userID(r), limit, offset)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    map[string]any{"items": tasks, "total": total, "limit": limit, "offset": offset},
		"error":   nil,
	})
}

func (h *AdminHandler) ListPilots(w http.ResponseWriter, r *http.Request) {
	limit, offset := pageParams(r)
	pilots, total, err := h.service.ListPilots(r.Context(), h.userID(r), limit, offset)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    map[string]any{"items": pilots, "total": total, "limit": limit, "offset": offset},
		"error":   nil,
	})
}

func (h *AdminHandler) Stats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.service.Stats(r.Context(), h.userID(r))
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": stats, "error": nil})
}

func (h *AdminHandler) AIUsage(w http.ResponseWriter, r *http.Request) {
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	data, err := h.service.AIUsage(r.Context(), h.userID(r), days, limit)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": data, "error": nil})
}

func (h *AdminHandler) Moderate(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Action string `json:"action"`
	}
	if err := decodeEvidenceJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	err := h.service.Moderate(r.Context(), h.userID(r), r.PathValue("id"), strings.TrimSpace(input.Action))
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": map[string]any{"moderated": true}, "error": nil})
}

func (h *AdminHandler) ListVerifications(w http.ResponseWriter, r *http.Request) {
	queue, err := h.service.ListVerifications(r.Context(), h.userID(r))
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": queue, "error": nil})
}

func (h *AdminHandler) ModerateCompany(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Action string `json:"action"`
		Note   string `json:"note,omitempty"`
	}
	if err := decodeEvidenceJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	err := h.service.ModerateCompany(r.Context(), h.userID(r), r.PathValue("id"), input.Action, input.Note)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": map[string]any{"moderated": true}, "error": nil})
}

func (h *AdminHandler) writeError(w http.ResponseWriter, err error) {
	var invalid service.ModerationError
	switch {
	case errors.Is(err, repository.ErrAdminForbidden), errors.Is(err, service.ErrAdminForbidden):
		writeError(w, http.StatusForbidden, "FORBIDDEN", err.Error(), nil)
	case errors.Is(err, repository.ErrUserNotFound), errors.Is(err, repository.ErrExecutorNotFound), errors.Is(err, repository.ErrCompanyNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
	case errors.As(err, &invalid):
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
	default:
		writeError(w, http.StatusServiceUnavailable, "ADMIN_UNAVAILABLE", "", nil)
	}
}

func (h *AdminHandler) Models(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if err := h.service.RequireAdmin(r.Context(), h.userID(r)); err != nil {
		h.writeError(w, err)
		return
	}
	var out aiclient.Catalog
	var err error
	if r.Method == http.MethodPost {
		var input struct {
			Model string `json:"model"`
		}
		if decodeEvidenceJSON(w, r, &input) != nil || input.Model == "" {
			writeError(w, 400, "INVALID_MODEL", "Выберите доступную модель.", nil)
			return
		}
		out, err = h.ai.Select(r.Context(), input.Model)
	} else {
		out, err = h.ai.Models(r.Context())
	}
	if errors.Is(err, aiclient.ErrInvalidModel) {
		writeError(w, 409, "INVALID_MODEL", "Модель недоступна или задана конфигурацией сервера.", nil)
		return
	}
	if err != nil {
		writeError(w, 503, "AI_UNAVAILABLE", "Нет связи с ИИ-ядром.", nil)
		return
	}
	writeJSON(w, 200, map[string]any{"success": true, "data": out, "error": nil})
}
