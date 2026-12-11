package service

import (
	"context"
	"errors"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
)

var ErrTrustRoleRequired = errors.New("executor role is required")

type TrustService struct {
	users     *repository.UserRepository
	executors *repository.ExecutorRepository
}

func NewTrustService(users *repository.UserRepository, executors *repository.ExecutorRepository) *TrustService {
	return &TrustService{users: users, executors: executors}
}

func (s *TrustService) GetMySummary(ctx context.Context, userID string) (*model.ExecutorTrustSummary, error) {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user.Role != model.RoleExecutor || (user.Status != model.StatusActive && user.Status != model.StatusDemo) {
		return nil, ErrTrustRoleRequired
	}
	return s.executors.GetTrustSummary(ctx, userID)
}
