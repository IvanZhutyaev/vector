package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/IvanZhutyaev/vector/backend/internal/middleware"
	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
	"github.com/IvanZhutyaev/vector/backend/internal/service"
)

const maxTaskRequestSize = 1 << 20

type TaskHandler struct {
	service *service.TaskService
}

func NewTaskHandler(taskService *service.TaskService) *TaskHandler {
	return &TaskHandler{service: taskService}
}

func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input model.TaskCreateInput
	if err := decodeTaskJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	task, err := h.service.Create(r.Context(), r.Context().Value(middleware.UserIDKey).(string), input)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"success": true,
		"data":    task,
		"error":   nil,
	})
}

func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, err := queryInt(r, "limit", 20)
	if err != nil || limit <= 0 {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "limit must be a positive integer", nil)
		return
	}
	offset, err := queryInt(r, "offset", 0)
	if err != nil || offset < 0 {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "offset must be a non-negative integer", nil)
		return
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	filter := model.TaskListFilter{
		Status:   model.TaskStatus(r.URL.Query().Get("status")),
		Industry: r.URL.Query().Get("industry"),
		Category: r.URL.Query().Get("category"),
		Limit:    limit,
		Offset:   offset,
	}
	tasks, total, err := h.service.List(r.Context(), r.Context().Value(middleware.UserIDKey).(string), filter)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data": map[string]any{
			"items": tasks,
			"pagination": map[string]any{
				"total":  total,
				"limit":  limit,
				"offset": offset,
			},
		},
		"error": nil,
	})
}

func (h *TaskHandler) Get(w http.ResponseWriter, r *http.Request) {
	task, err := h.service.Get(r.Context(), r.Context().Value(middleware.UserIDKey).(string), r.PathValue("id"))
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    task,
		"error":   nil,
	})
}

func (h *TaskHandler) UpdateDraft(w http.ResponseWriter, r *http.Request) {
	var patch model.TaskPatch
	if err := decodeTaskJSON(w, r, &patch); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	if !hasTaskPatch(patch) {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "at least one task field must be provided", nil)
		return
	}
	task, err := h.service.UpdateDraft(r.Context(), r.Context().Value(middleware.UserIDKey).(string), r.PathValue("id"), patch)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    task,
		"error":   nil,
	})
}

func (h *TaskHandler) Publish(w http.ResponseWriter, r *http.Request) {
	task, err := h.service.Publish(r.Context(), r.Context().Value(middleware.UserIDKey).(string), r.PathValue("id"))
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    task,
		"error":   nil,
	})
}

func (h *TaskHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	task, err := h.service.Cancel(r.Context(), r.Context().Value(middleware.UserIDKey).(string), r.PathValue("id"))
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    task,
		"error":   nil,
	})
}

func (h *TaskHandler) writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrTaskInvalid):
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
	case errors.Is(err, service.ErrTaskNotFound),
		errors.Is(err, repository.ErrCompanyNotFound),
		errors.Is(err, repository.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
	case errors.Is(err, service.ErrTaskForbidden),
		errors.Is(err, service.ErrTaskRoleRequired):
		writeError(w, http.StatusForbidden, "FORBIDDEN", err.Error(), nil)
	case errors.Is(err, repository.ErrDraftConflict):
		writeError(w, http.StatusConflict, "DRAFT_CONFLICT", err.Error(), nil)
	case errors.Is(err, service.ErrTaskState):
		writeError(w, http.StatusConflict, "INVALID_TASK_STATE", err.Error(), nil)
	default:
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error(), nil)
	}
}

func decodeTaskJSON(w http.ResponseWriter, r *http.Request, target any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxTaskRequestSize)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("request body must contain a single JSON object")
		}
		return err
	}
	return nil
}

func queryInt(r *http.Request, key string, fallback int) (int, error) {
	value := r.URL.Query().Get(key)
	if value == "" {
		return fallback, nil
	}
	return strconv.Atoi(value)
}

func hasTaskPatch(patch model.TaskPatch) bool {
	return patch.Title != nil ||
		patch.Description != nil ||
		patch.Category != nil ||
		patch.Industry != nil ||
		patch.RequiredSkills != nil ||
		patch.Technologies != nil ||
		patch.RequiredLegalForms != nil ||
		patch.BudgetMin != nil ||
		patch.BudgetMax != nil ||
		patch.Currency != nil ||
		patch.Deadline != nil ||
		patch.Complexity != nil ||
		patch.KPIData != nil
}

func (h *TaskHandler) Launch(w http.ResponseWriter, r *http.Request) {
	var in model.LaunchInput
	if err := decodeTaskJSON(w, r, &in); err != nil {
		writeError(w, 400, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	task, err := h.service.Launch(r.Context(), r.Context().Value(middleware.UserIDKey).(string), r.PathValue("id"), in)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"success": true, "data": task})
}
