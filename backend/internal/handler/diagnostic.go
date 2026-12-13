package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/IvanZhutyaev/vector/backend/internal/middleware"
	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
	"github.com/IvanZhutyaev/vector/backend/internal/service"
)

type DiagnosticHandler struct {
	service *service.DiagnosticService
}

func NewDiagnosticHandler(service *service.DiagnosticService) *DiagnosticHandler {
	return &DiagnosticHandler{service: service}
}

type startDiagnosticRequest struct {
	CompanyID *string        `json:"company_id"`
	Context   map[string]any `json:"context"`
}

type addDiagnosticMessageRequest struct {
	Content string `json:"content"`
}

func (h *DiagnosticHandler) Start(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)
	var req startDiagnosticRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	d, err := h.service.Start(r.Context(), userID, req.CompanyID, req.Context)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"success": true,
		"data":    d,
		"error":   nil,
	})
}

func (h *DiagnosticHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	list, err := h.service.List(r.Context(), userID, limit, offset)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    list,
		"error":   nil,
	})
}

func (h *DiagnosticHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)
	d, err := h.service.Get(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	messages, err := h.service.ListMessages(r.Context(), userID, d.ID)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data": map[string]any{
			"diagnostic": d,
			"messages":   messages,
		},
		"error": nil,
	})
}

func (h *DiagnosticHandler) AddMessage(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)
	var req addDiagnosticMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	if r.Header.Get("Accept") == "application/x-ndjson" {
		h.streamMessage(w, r, userID, req.Content)
		return
	}
	message, err := h.service.AddMessage(r.Context(), userID, r.PathValue("id"), req.Content, nil)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"success": true,
		"data":    message,
		"error":   nil,
	})
}

// Keep normal HTTP errors until the first preview. After flushing headers,
// report failures in-band. "done" is sent only after the transaction commits.
func (h *DiagnosticHandler) streamMessage(w http.ResponseWriter, r *http.Request, userID, content string) {
	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	encoder := json.NewEncoder(w)
	started := false
	preview := func(text string) error {
		started = true
		if err := encoder.Encode(map[string]string{"type": "preview", "text": text}); err != nil {
			return err
		}
		return http.NewResponseController(w).Flush()
	}
	msg, err := h.service.AddMessage(r.Context(), userID, r.PathValue("id"), content, preview)
	if err != nil {
		if !started {
			h.writeServiceError(w, err)
			return
		}
		_ = encoder.Encode(map[string]string{"type": "error", "message": "Ответ не подтверждён. Проверьте историю диалога перед повторной отправкой."})
		return
	}
	_ = encoder.Encode(map[string]any{"type": "done", "data": msg})
}

func (h *DiagnosticHandler) Complete(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)
	d, err := h.service.Complete(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    d,
		"error":   nil,
	})
}

func (h *DiagnosticHandler) GetResult(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)
	d, err := h.service.Get(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	if d.Status != model.DiagnosticCompleted {
		writeError(w, http.StatusConflict, "DIAGNOSTIC_NOT_COMPLETED", "diagnostic is not completed", nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data": map[string]any{
			"result":     d.ResultData,
			"task_draft": d.TaskDraft,
			"ai_source":  d.AISource,
		},
		"error": nil,
	})
}

func (h *DiagnosticHandler) UpdateTaskDraft(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)
	var draft model.TaskDraft
	if err := json.NewDecoder(r.Body).Decode(&draft); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	updated, err := h.service.UpdateTaskDraft(r.Context(), userID, r.PathValue("id"), draft)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    updated,
		"error":   nil,
	})
}

func (h *DiagnosticHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)
	d, err := h.service.Cancel(r.Context(), userID, r.PathValue("id"))
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    d,
		"error":   nil,
	})
}

func (h *DiagnosticHandler) writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrDiagnosticStream):
		writeError(w, http.StatusServiceUnavailable, "DIAGNOSTIC_STREAM", err.Error(), nil)
	case errors.Is(err, service.ErrDiagnosticUnavailable):
		writeError(w, http.StatusServiceUnavailable, "DIAGNOSTIC_UNAVAILABLE", err.Error(), nil)
	case errors.Is(err, service.ErrDiagnosticInvalid):
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
	case errors.Is(err, service.ErrDiagnosticNotFound),
		errors.Is(err, repository.ErrCompanyNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
	case errors.Is(err, service.ErrDiagnosticForbidden):
		writeError(w, http.StatusForbidden, "FORBIDDEN", err.Error(), nil)
	case errors.Is(err, service.ErrDiagnosticState):
		writeError(w, http.StatusConflict, "INVALID_DIAGNOSTIC_STATE", err.Error(), nil)
	case errors.Is(err, service.ErrDiagnosticIncomplete):
		writeError(w, http.StatusUnprocessableEntity, "INVALID_DIAGNOSTIC_RESULT", err.Error(), nil)
	default:
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error(), nil)
	}
}
