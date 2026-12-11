package handler

import (
	"errors"
	"net/http"

	"github.com/IvanZhutyaev/vector/backend/internal/middleware"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
	"github.com/IvanZhutyaev/vector/backend/internal/service"
)

type MatchingHandler struct {
	service *service.MatchingService
}

func NewMatchingHandler(matchingService *service.MatchingService) *MatchingHandler {
	return &MatchingHandler{service: matchingService}
}

func (h *MatchingHandler) MatchTask(w http.ResponseWriter, r *http.Request) {
	response, err := h.service.MatchTask(
		r.Context(),
		r.Context().Value(middleware.UserIDKey).(string),
		r.PathValue("id"),
	)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": response, "error": nil})
}

func (h *MatchingHandler) ListTaskMatches(w http.ResponseWriter, r *http.Request) {
	matches, err := h.service.ListTaskMatches(
		r.Context(),
		r.Context().Value(middleware.UserIDKey).(string),
		r.PathValue("id"),
	)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": matches, "error": nil})
}

func (h *MatchingHandler) ListMyInvitations(w http.ResponseWriter, r *http.Request) {
	invitations, err := h.service.ListMyInvitations(r.Context(), r.Context().Value(middleware.UserIDKey).(string))
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": invitations, "error": nil})
}

func (h *MatchingHandler) writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrTaskNotFound), errors.Is(err, repository.ErrUserNotFound), errors.Is(err, repository.ErrExecutorNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
	case errors.Is(err, repository.ErrTaskForbidden), errors.Is(err, service.ErrMatchingForbidden):
		writeError(w, http.StatusForbidden, "FORBIDDEN", err.Error(), nil)
	case errors.Is(err, repository.ErrTaskState):
		writeError(w, http.StatusConflict, "INVALID_TASK_STATE", err.Error(), nil)
	case errors.Is(err, service.ErrMatchingInvalid):
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
	default:
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error(), nil)
	}
}
