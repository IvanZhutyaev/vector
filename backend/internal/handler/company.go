package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/IvanZhutyaev/vector/backend/internal/middleware"
	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/service"
)

type CompanyHandler struct {
	companyService *service.CompanyService
}

func NewCompanyHandler(companyService *service.CompanyService) *CompanyHandler {
	return &CompanyHandler{companyService: companyService}
}

type createCompanyRequest struct {
	Name            string          `json:"name"`
	Industry        string          `json:"industry"`
	Description     string          `json:"description"`
	EmployeeCount   int             `json:"employee_count"`
	Website         string          `json:"website"`
	Inn             string          `json:"inn"`
	BusinessContext json.RawMessage `json:"business_context"`
}

type updateCompanyRequest struct {
	Name            string          `json:"name,omitempty"`
	Industry        string          `json:"industry,omitempty"`
	Description     string          `json:"description,omitempty"`
	EmployeeCount   int             `json:"employee_count,omitempty"`
	Website         string          `json:"website,omitempty"`
	Inn             string          `json:"inn,omitempty"`
	BusinessContext json.RawMessage `json:"business_context,omitempty"`
}

func (h *CompanyHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)

	var req createCompanyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "name required", nil)
		return
	}

	c, err := h.companyService.Create(r.Context(), userID, req.Name, req.Industry, req.Description, req.EmployeeCount, req.Website, req.Inn, req.BusinessContext)
	if err != nil {
		if errors.Is(err, service.ErrCompanyInvalid) {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "invalid INN: expected 10 or 12 digits with valid checksum", nil)
			return
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to create company", nil)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"success": true,
		"data": map[string]any{
			"id":                  c.ID,
			"owner_id":            c.OwnerID,
			"name":                c.Name,
			"industry":            c.Industry,
			"description":         c.Description,
			"employee_count":      c.EmployeeCount,
			"website":             c.Website,
			"inn":                 c.Inn,
			"verification_status": c.VerificationStatus,
			"created_at":          c.CreatedAt,
			"updated_at":          c.UpdatedAt,
		},
		"error": nil,
	})
}

func (h *CompanyHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	c, err := h.companyService.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrCompanyNotFound) {
			writeError(w, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
		} else {
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error(), nil)
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    c,
		"error":   nil,
	})
}

func (h *CompanyHandler) GetMy(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)
	c, err := h.companyService.GetByOwnerID(r.Context(), userID)
	if err != nil {
		if errors.Is(err, service.ErrCompanyNotFound) {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "company not found for this user", nil)
		} else {
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error(), nil)
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    c,
		"error":   nil,
	})
}

func (h *CompanyHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	userID := r.Context().Value(middleware.UserIDKey).(string)

	var req updateCompanyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}

	existing, err := h.companyService.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrCompanyNotFound) {
			writeError(w, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
		} else {
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error(), nil)
		}
		return
	}
	if existing.OwnerID != userID {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "not your company", nil)
		return
	}

	inn := req.Inn
	if inn == "" {
		inn = existing.Inn
	}
	c := &model.Company{
		ID:              id,
		OwnerID:         existing.OwnerID,
		Name:            req.Name,
		Industry:        req.Industry,
		Description:     req.Description,
		EmployeeCount:   req.EmployeeCount,
		Website:         req.Website,
		Inn:             inn,
		BusinessContext: req.BusinessContext,
	}
	if err := h.companyService.Update(r.Context(), id, c); err != nil {
		if errors.Is(err, service.ErrCompanyInvalid) {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "invalid INN: expected 10 or 12 digits with valid checksum", nil)
			return
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error(), nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    c,
		"error":   nil,
	})
}

func (h *CompanyHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit == 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	list, err := h.companyService.List(r.Context(), limit, offset)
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
