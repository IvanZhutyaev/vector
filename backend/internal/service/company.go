package service

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
)

var ErrCompanyInvalid = errors.New("invalid company data")

type CompanyService struct {
	repo *repository.CompanyRepository
}

func NewCompanyService(repo *repository.CompanyRepository) *CompanyService {
	return &CompanyService{repo: repo}
}

func (s *CompanyService) Create(ctx context.Context, ownerID, name, industry, description string, employeeCount int, website, inn string, businessContext json.RawMessage) (*model.Company, error) {
	inn = NormalizeINN(inn)
	status := "unverified"
	if inn != "" {
		if !ValidateINN(inn) {
			return nil, ErrCompanyInvalid
		}
		status = "pending"
	}
	c := &model.Company{
		OwnerID:            ownerID,
		Name:               name,
		Industry:           industry,
		Description:        description,
		EmployeeCount:      employeeCount,
		Website:            website,
		Inn:                inn,
		VerificationStatus: status,
		BusinessContext:    businessContext,
	}
	if err := s.repo.Create(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *CompanyService) GetByID(ctx context.Context, id string) (*model.Company, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *CompanyService) GetByOwnerID(ctx context.Context, ownerID string) (*model.Company, error) {
	return s.repo.GetByOwnerID(ctx, ownerID)
}

func (s *CompanyService) Update(ctx context.Context, id string, c *model.Company) error {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if existing.OwnerID != c.OwnerID {
		return errors.New("forbidden: not your company")
	}
	c.ID = id
	c.Inn = NormalizeINN(c.Inn)
	if c.Inn != "" && !ValidateINN(c.Inn) {
		return ErrCompanyInvalid
	}
	switch {
	case c.Inn == "":
		c.VerificationStatus = "unverified"
		c.VerificationNote = ""
	case c.Inn == existing.Inn && existing.VerificationStatus == "verified":
		// ИНН не менялся и компания уже подтверждена — статус сохраняем.
		c.VerificationStatus = "verified"
		c.VerificationNote = existing.VerificationNote
	default:
		c.VerificationStatus = "pending"
		c.VerificationNote = ""
	}
	return s.repo.Update(ctx, c)
}

func (s *CompanyService) List(ctx context.Context, limit, offset int) ([]*model.Company, error) {
	return s.repo.List(ctx, limit, offset)
}

var ErrCompanyNotFound = errors.New("company not found")
