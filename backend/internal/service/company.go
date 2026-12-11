package service

import (
	"context"
	"errors"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
)

type CompanyService struct {
	repo *repository.CompanyRepository
}

func NewCompanyService(repo *repository.CompanyRepository) *CompanyService {
	return &CompanyService{repo: repo}
}

func (s *CompanyService) Create(ctx context.Context, ownerID, name, industry, description string, employeeCount int, website string) (*model.Company, error) {
	c := &model.Company{
		OwnerID:      ownerID,
		Name:         name,
		Industry:     industry,
		Description:  description,
		EmployeeCount: employeeCount,
		Website:      website,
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
	return s.repo.Update(ctx, c)
}

func (s *CompanyService) List(ctx context.Context, limit, offset int) ([]*model.Company, error) {
	return s.repo.List(ctx, limit, offset)
}

var ErrCompanyNotFound = errors.New("company not found")