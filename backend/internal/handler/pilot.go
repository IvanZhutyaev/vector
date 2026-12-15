package handler

import (
	"errors"
	"net/http"

	"github.com/IvanZhutyaev/vector/backend/internal/middleware"
	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
	"github.com/IvanZhutyaev/vector/backend/internal/service"
)

type PilotHandler struct {
	service *service.PilotService
}

func NewPilotHandler(pilotService *service.PilotService) *PilotHandler {
	return &PilotHandler{service: pilotService}
}

func (h *PilotHandler) Start(w http.ResponseWriter, r *http.Request) {
	var input model.CreatePilotInput
	if err := decodeEvidenceJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	pilot, err := h.service.Start(
		r.Context(),
		r.Context().Value(middleware.UserIDKey).(string),
		r.PathValue("id"),
		input,
	)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "data": pilot, "error": nil})
}

func (h *PilotHandler) MentorList(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ListByMentor(
		r.Context(),
		r.Context().Value(middleware.UserIDKey).(string),
	)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": items, "error": nil})
}

func (h *PilotHandler) GetByTask(w http.ResponseWriter, r *http.Request) {
	pilot, err := h.service.GetByTask(
		r.Context(),
		r.Context().Value(middleware.UserIDKey).(string),
		r.PathValue("id"),
	)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": pilot, "error": nil})
}

func (h *PilotHandler) Submit(w http.ResponseWriter, r *http.Request) {
	var input model.SubmitPilotInput
	if err := decodeEvidenceJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	pilot, err := h.service.Submit(
		r.Context(),
		r.Context().Value(middleware.UserIDKey).(string),
		r.PathValue("pilotId"),
		input,
	)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": pilot, "error": nil})
}

func (h *PilotHandler) Decide(w http.ResponseWriter, r *http.Request) {
	var input model.PilotDecisionInput
	if err := decodeEvidenceJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	pilot, err := h.service.Decide(
		r.Context(),
		r.Context().Value(middleware.UserIDKey).(string),
		r.PathValue("pilotId"),
		input,
	)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": pilot, "error": nil})
}

func (h *PilotHandler) Events(w http.ResponseWriter, r *http.Request) {
	events, err := h.service.ListEvents(
		r.Context(),
		r.Context().Value(middleware.UserIDKey).(string),
		r.PathValue("pilotId"),
	)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": events, "error": nil})
}

func (h *PilotHandler) GetNDA(w http.ResponseWriter, r *http.Request) {
	nda, err := h.service.GetNDA(
		r.Context(),
		r.Context().Value(middleware.UserIDKey).(string),
		r.PathValue("pilotId"),
	)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": nda, "error": nil})
}

func (h *PilotHandler) AcceptNDA(w http.ResponseWriter, r *http.Request) {
	var input model.NDAAcceptInput
	if err := decodeEvidenceJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	nda, err := h.service.AcceptNDA(
		r.Context(),
		r.Context().Value(middleware.UserIDKey).(string),
		r.PathValue("pilotId"),
		input,
	)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": nda, "error": nil})
}

func (h *PilotHandler) writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrTaskNotFound), errors.Is(err, repository.ErrUserNotFound),
		errors.Is(err, repository.ErrExecutorNotFound), errors.Is(err, repository.ErrPilotNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
	case errors.Is(err, repository.ErrTaskForbidden), errors.Is(err, repository.ErrPilotForbidden),
		errors.Is(err, service.ErrPilotRoleRequired):
		writeError(w, http.StatusForbidden, "FORBIDDEN", err.Error(), nil)
	case errors.Is(err, repository.ErrTaskState), errors.Is(err, repository.ErrPilotState):
		writeError(w, http.StatusConflict, "INVALID_PILOT_STATE", err.Error(), nil)
	case errors.Is(err, repository.ErrPilotQuota):
		writeError(w, http.StatusTooManyRequests, "PILOT_QUOTA_EXCEEDED", err.Error(), nil)
	case errors.Is(err, service.ErrPilotInvalid), errors.Is(err, repository.ErrPilotInvalid):
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
	default:
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error(), nil)
	}
}

func (h *PilotHandler) ReportMilestone(w http.ResponseWriter, r *http.Request) {
	var in model.MilestoneReport
	if err := decodeEvidenceJSON(w, r, &in); err != nil {
		writeError(w, 400, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	if err := h.service.ReportMilestone(r.Context(), r.Context().Value(middleware.UserIDKey).(string), r.PathValue("pilotId"), in); err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, 201, map[string]any{"success": true, "data": in})
}
