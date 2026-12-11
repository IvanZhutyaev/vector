package service

import (
	"context"
	"errors"
	"time"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
)

var ErrTrustRoleRequired = errors.New("executor role is required")

type TrustService struct {
	users     *repository.UserRepository
	executors *repository.ExecutorRepository
	evidence  *repository.TrustRepository
}

func NewTrustService(
	users *repository.UserRepository,
	executors *repository.ExecutorRepository,
	evidence *repository.TrustRepository,
) *TrustService {
	return &TrustService{users: users, executors: executors, evidence: evidence}
}

func (s *TrustService) GetMySummary(ctx context.Context, userID string) (*model.ExecutorTrustSummary, error) {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user.Role != model.RoleExecutor || (user.Status != model.StatusActive && user.Status != model.StatusDemo) {
		return nil, ErrTrustRoleRequired
	}
	summary, err := s.executors.GetTrustSummary(ctx, userID)
	if err != nil {
		return nil, err
	}
	scores, err := s.GetScoresByUserIDs(ctx, []string{userID})
	if err != nil {
		return nil, err
	}
	summary.TrustScore = scores[userID]
	return summary, nil
}

func (s *TrustService) GetScoresByUserIDs(ctx context.Context, userIDs []string) (map[string]model.TrustScore, error) {
	evidence, err := s.evidence.GetEvidence(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	scores := make(map[string]model.TrustScore, len(userIDs))
	now := time.Now()
	for _, userID := range userIDs {
		scores[userID] = calculateTrustScore(evidence[userID], now)
	}
	return scores, nil
}
