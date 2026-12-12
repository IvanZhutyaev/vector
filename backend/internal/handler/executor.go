package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/IvanZhutyaev/vector/backend/internal/middleware"
	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/service"
)

type ExecutorHandler struct {
	executorService *service.ExecutorService
}

func NewExecutorHandler(executorService *service.ExecutorService) *ExecutorHandler {
	return &ExecutorHandler{executorService: executorService}
}

type createExecutorProfileRequest struct {
	Headline        string   `json:"headline"`
	Description     string   `json:"description"`
	ExperienceYears int      `json:"experience_years"`
	Specialization  string   `json:"specialization"`
	HourlyRate      *float64 `json:"hourly_rate,omitempty"`
	Availability    string   `json:"availability"`
	LegalForm       string   `json:"legal_form"`
	Level           string   `json:"level"`
	MentorID        *string  `json:"mentor_id"`
}

type updateExecutorProfileRequest struct {
	Headline        string   `json:"headline,omitempty"`
	Description     string   `json:"description,omitempty"`
	ExperienceYears int      `json:"experience_years,omitempty"`
	Specialization  string   `json:"specialization,omitempty"`
	HourlyRate      *float64 `json:"hourly_rate,omitempty"`
	Availability    string   `json:"availability,omitempty"`
	LegalForm       *string  `json:"legal_form,omitempty"`
	Level           *string  `json:"level,omitempty"`
	MentorID        *string  `json:"mentor_id,omitempty"`
}

func (h *ExecutorHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)

	var req createExecutorProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}

	p := &model.ExecutorProfile{
		UserID:                  userID,
		Headline:                req.Headline,
		Description:             req.Description,
		ExperienceYears:         req.ExperienceYears,
		Specialization:          req.Specialization,
		HourlyRate:              req.HourlyRate,
		Availability:            req.Availability,
		LegalForm:               req.LegalForm,
		VerificationStatus:      "unverified",
		StoredTrustScore:        0,
		LegalVerificationStatus: "unverified",
		Level:                   req.Level,
		MentorID:                req.MentorID,
	}
	if p.Level != "junior" {
		p.Level = "specialist"
	}
	if err := h.executorService.Create(r.Context(), p); err != nil {
		if errors.Is(err, service.ErrExecutorAlreadyExists) {
			writeError(w, http.StatusConflict, "PROFILE_EXISTS", err.Error(), nil)
		} else if errors.Is(err, service.ErrExecutorInvalid) {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		} else {
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to create profile", nil)
		}
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"success": true,
		"data":    p,
		"error":   nil,
	})
}

func (h *ExecutorHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, err := h.executorService.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrExecutorNotFound) {
			writeError(w, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
		} else {
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error(), nil)
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    p,
		"error":   nil,
	})
}

func (h *ExecutorHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)
	p, err := h.executorService.GetByUserID(r.Context(), userID)
	if err != nil {
		if errors.Is(err, service.ErrExecutorNotFound) {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "executor profile not found", nil)
		} else {
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error(), nil)
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    p,
		"error":   nil,
	})
}

func (h *ExecutorHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	userID := r.Context().Value(middleware.UserIDKey).(string)

	var req updateExecutorProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}

	existing, err := h.executorService.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrExecutorNotFound) {
			writeError(w, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
		} else {
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error(), nil)
		}
		return
	}
	if existing.UserID != userID {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "not your profile", nil)
		return
	}
	legalForm := existing.LegalForm
	if req.LegalForm != nil {
		legalForm = *req.LegalForm
	}

	p := &model.ExecutorProfile{
		ID:                      id,
		UserID:                  userID,
		Headline:                req.Headline,
		Description:             req.Description,
		ExperienceYears:         req.ExperienceYears,
		Specialization:          req.Specialization,
		HourlyRate:              req.HourlyRate,
		Availability:            req.Availability,
		LegalForm:               legalForm,
		StoredTrustScore:        existing.StoredTrustScore,
		TrustScore:              existing.TrustScore,
		TrustRating:             existing.TrustRating,
		VerificationStatus:      existing.VerificationStatus,
		LegalVerificationStatus: existing.LegalVerificationStatus,
		Level:                   existing.Level,
		MentorID:                existing.MentorID,
	}
	if req.Level != nil {
		p.Level = *req.Level
	}
	if req.MentorID != nil {
		if *req.MentorID == "" {
			p.MentorID = nil
		} else {
			p.MentorID = req.MentorID
		}
	}
	if err := h.executorService.Update(r.Context(), id, p); err != nil {
		if errors.Is(err, service.ErrExecutorInvalid) {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
			return
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    p,
		"error":   nil,
	})
}

func (h *ExecutorHandler) Verification(w http.ResponseWriter, r *http.Request) {
	p, err := h.executorService.GetByID(r.Context(), r.PathValue("id"))
	if err != nil {
		if errors.Is(err, service.ErrExecutorNotFound) {
			writeError(w, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
		} else {
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error(), nil)
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data": map[string]any{
			"executor_id":               p.ID,
			"verification_status":       p.VerificationStatus,
			"legal_form":                p.LegalForm,
			"legal_verification_status": p.LegalVerificationStatus,
		},
		"error": nil,
	})
}

type submitVerificationRequest struct {
	LegalForm    string `json:"legal_form,omitempty"`
	Inn          string `json:"inn,omitempty"`
	PortfolioURL string `json:"portfolio_url,omitempty"`
}

func (h *ExecutorHandler) SubmitVerification(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)
	var req submitVerificationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	p, err := h.executorService.SubmitVerification(r.Context(), userID, req.LegalForm, req.Inn, req.PortfolioURL)
	if err != nil {
		if errors.Is(err, service.ErrExecutorNotFound) {
			writeError(w, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
		} else if errors.Is(err, service.ErrExecutorInvalid) {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		} else {
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error(), nil)
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": p, "error": nil})
}

func (h *ExecutorHandler) List(w http.ResponseWriter, r *http.Request) {
	list, err := h.executorService.List(r.Context(), 20, 0)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    list,
		"error":   nil,
	})
}
