package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/IvanZhutyaev/vector/backend/internal/middleware"
	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
	"github.com/IvanZhutyaev/vector/backend/internal/service"
)

type ExecutorEvidenceHandler struct {
	service *service.ExecutorEvidenceService
}

func NewExecutorEvidenceHandler(evidenceService *service.ExecutorEvidenceService) *ExecutorEvidenceHandler {
	return &ExecutorEvidenceHandler{service: evidenceService}
}

func (h *ExecutorEvidenceHandler) ListSkills(w http.ResponseWriter, r *http.Request) {
	skills, err := h.service.ListSkills(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": skills, "error": nil})
}

func (h *ExecutorEvidenceHandler) ListMySkills(w http.ResponseWriter, r *http.Request) {
	skills, err := h.service.ListMySkills(r.Context(), r.Context().Value(middleware.UserIDKey).(string))
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": skills, "error": nil})
}

func (h *ExecutorEvidenceHandler) ReplaceMySkills(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Skills *[]model.ExecutorSkillInput `json:"skills"`
	}
	if err := decodeEvidenceJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	if request.Skills == nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "skills is required", nil)
		return
	}
	skills, err := h.service.ReplaceMySkills(r.Context(), r.Context().Value(middleware.UserIDKey).(string), *request.Skills)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": skills, "error": nil})
}

func (h *ExecutorEvidenceHandler) ListMyProjects(w http.ResponseWriter, r *http.Request) {
	projects, err := h.service.ListMyProjects(r.Context(), r.Context().Value(middleware.UserIDKey).(string))
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": projects, "error": nil})
}

func (h *ExecutorEvidenceHandler) CreateProject(w http.ResponseWriter, r *http.Request) {
	var input model.CreatePortfolioProjectInput
	if err := decodeEvidenceJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	project, err := h.service.CreateProject(r.Context(), r.Context().Value(middleware.UserIDKey).(string), input)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "data": project, "error": nil})
}

func (h *ExecutorEvidenceHandler) writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrExecutorEvidenceInvalid):
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
	case errors.Is(err, service.ErrExecutorEvidenceRoleRequired):
		writeError(w, http.StatusForbidden, "FORBIDDEN", err.Error(), nil)
	case errors.Is(err, repository.ErrExecutorNotFound), errors.Is(err, repository.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
	case errors.Is(err, repository.ErrSkillNotFound):
		writeError(w, http.StatusBadRequest, "SKILL_NOT_FOUND", err.Error(), nil)
	default:
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error(), nil)
	}
}

func decodeEvidenceJSON(w http.ResponseWriter, r *http.Request, target any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("request body must contain a single JSON value")
		}
		return err
	}
	return nil
}
