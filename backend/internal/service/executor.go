package service

import (
	"context"
	"errors"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
)

type ExecutorService struct {
	repo *repository.ExecutorRepository
}

func NewExecutorService(repo *repository.ExecutorRepository) *ExecutorService {
	return &ExecutorService{repo: repo}
}

func (s *ExecutorService) Create(ctx context.Context, p *model.ExecutorProfile) error {
	_, err := s.repo.GetByUserID(ctx, p.UserID)
	if err == nil {
		return errors.New("executor profile already exists")
	}
	return s.repo.Create(ctx, p)
}

func (s *ExecutorService) GetByID(ctx context.Context, id string) (*model.ExecutorProfile, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *ExecutorService) GetByUserID(ctx context.Context, userID string) (*model.ExecutorProfile, error) {
	return s.repo.GetByUserID(ctx, userID)
}

func (s *ExecutorService) Update(ctx context.Context, id string, p *model.ExecutorProfile) error {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if existing.UserID != p.UserID {
		return errors.New("forbidden: not your profile")
	}
	p.ID = id
	return s.repo.Update(ctx, p)
}

func (s *ExecutorService) List(ctx context.Context, limit, offset int) ([]*model.ExecutorProfile, error) {
	return s.repo.List(ctx, limit, offset)
}

var ErrExecutorNotFound = errors.New("executor not found")
var ErrExecutorAlreadyExists = errors.New("executor profile already exists")