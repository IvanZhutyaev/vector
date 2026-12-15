package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/IvanZhutyaev/vector/backend/internal/middleware"
	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
	"github.com/IvanZhutyaev/vector/backend/internal/service"
)

type MatchingHandler struct {
	service *service.MatchingService
}

func NewMatchingHandler(matchingService *service.MatchingService) *MatchingHandler {
	return &MatchingHandler{service: matchingService}
}

func (h *MatchingHandler) RespondToInvitation(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Decision string `json:"decision"`
	}
	if err := decodeEvidenceJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	if err := h.service.RespondToInvitation(
		r.Context(),
		r.Context().Value(middleware.UserIDKey).(string),
		r.PathValue("matchId"),
		request.Decision,
	); err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": map[string]string{"decision": request.Decision}, "error": nil})
}

func (h *MatchingHandler) ApplyToTask(w http.ResponseWriter, r *http.Request) {
	match, err := h.service.ApplyToTask(
		r.Context(),
		r.Context().Value(middleware.UserIDKey).(string),
		r.PathValue("id"),
	)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "data": match, "error": nil})
}

func (h *MatchingHandler) AssignExecutor(w http.ResponseWriter, r *http.Request) {
	var request struct {
		MatchID       string `json:"match_id"`
		OfferRevision int    `json:"offer_revision"`
	}
	if err := decodeEvidenceJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	task, err := h.service.AssignExecutor(
		r.Context(),
		r.Context().Value(middleware.UserIDKey).(string),
		r.PathValue("id"),
		request.MatchID, request.OfferRevision,
	)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": task, "error": nil})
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

func (h *MatchingHandler) ExplainMatch(w http.ResponseWriter, r *http.Request) {
	data, err := h.service.ExplainMatch(
		r.Context(),
		r.Context().Value(middleware.UserIDKey).(string),
		r.PathValue("matchId"),
	)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": data, "error": nil})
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

func (h *MatchingHandler) ListMatchMessages(w http.ResponseWriter, r *http.Request) {
	messages, err := h.service.ListMatchMessages(
		r.Context(),
		r.Context().Value(middleware.UserIDKey).(string),
		r.PathValue("matchId"),
	)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": messages, "error": nil})
}

func (h *MatchingHandler) SendMatchMessage(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Content string `json:"content"`
	}
	if err := decodeEvidenceJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	message, err := h.service.SendMatchMessage(
		r.Context(),
		r.Context().Value(middleware.UserIDKey).(string),
		r.PathValue("matchId"),
		request.Content,
	)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "data": message, "error": nil})
}

func (h *MatchingHandler) writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrTaskNotFound), errors.Is(err, repository.ErrUserNotFound), errors.Is(err, repository.ErrExecutorNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
	case errors.Is(err, repository.ErrMatchNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
	case errors.Is(err, repository.ErrMatchForbidden):
		writeError(w, http.StatusForbidden, "FORBIDDEN", err.Error(), nil)
	case errors.Is(err, repository.ErrTaskForbidden), errors.Is(err, service.ErrMatchingForbidden):
		writeError(w, http.StatusForbidden, "FORBIDDEN", err.Error(), nil)
	case errors.Is(err, repository.ErrTaskState), errors.Is(err, repository.ErrMatchState):
		writeError(w, http.StatusConflict, "INVALID_TASK_STATE", err.Error(), nil)
	case errors.Is(err, service.ErrMatchingInvalid), errors.Is(err, service.ErrMatchChatInvalid):
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
	case strings.Contains(err.Error(), "invalid input syntax"):
		// Невалидный UUID в path-параметре — ошибка клиента, а не сервера.
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "invalid identifier", nil)
	default:
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error(), nil)
	}
}

func (h *MatchingHandler) SaveOffer(w http.ResponseWriter, r *http.Request) {
	var in model.Offer
	if err := decodeEvidenceJSON(w, r, &in); err != nil {
		writeError(w, 400, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	offer, err := h.service.SaveOffer(r.Context(), r.Context().Value(middleware.UserIDKey).(string), r.PathValue("matchId"), in)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"success": true, "data": offer})
}
