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
	scoring   TrustScoring
}

func NewTrustService(
	users *repository.UserRepository,
	executors *repository.ExecutorRepository,
	evidence *repository.TrustRepository,
	scoring TrustScoring,
) *TrustService {
	defaults := DefaultTrustScoring()
	if scoring.CriterionWeights == nil {
		scoring.CriterionWeights = defaults.CriterionWeights
	}
	if scoring.MinKPIPilots <= 0 {
		scoring.MinKPIPilots = defaults.MinKPIPilots
	}
	if scoring.MinDeadlinePilots <= 0 {
		scoring.MinDeadlinePilots = defaults.MinDeadlinePilots
	}
	if scoring.MinRepeatCustomers <= 0 {
		scoring.MinRepeatCustomers = defaults.MinRepeatCustomers
	}
	if scoring.MinInvitations <= 0 {
		scoring.MinInvitations = defaults.MinInvitations
	}
	if scoring.FinalPilotCount <= 0 {
		scoring.FinalPilotCount = defaults.FinalPilotCount
	}
	return &TrustService{users: users, executors: executors, evidence: evidence, scoring: scoring}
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
		scores[userID] = calculateTrustScore(evidence[userID], now, s.scoring)
	}
	return scores, nil
}

// GetPublicTrust returns trust summary for an executor profile visible to any authenticated user.
func (s *TrustService) GetPublicTrust(ctx context.Context, profileID string) (*model.ExecutorTrustSummary, error) {
	profile, err := s.executors.GetByID(ctx, profileID)
	if err != nil {
		return nil, err
	}
	summary, err := s.executors.GetTrustSummaryByProfileID(ctx, profileID, model.TrustEventHistoryLimit)
	if err != nil {
		return nil, err
	}
	scores, err := s.GetScoresByUserIDs(ctx, []string{profile.UserID})
	if err != nil {
		return nil, err
	}
	summary.TrustScore = scores[profile.UserID]
	return summary, nil
}

func (s *TrustService) GetPublicScore(ctx context.Context, profileID string) (*model.TrustScore, error) {
	profile, err := s.executors.GetByID(ctx, profileID)
	if err != nil {
		return nil, err
	}
	scores, err := s.GetScoresByUserIDs(ctx, []string{profile.UserID})
	if err != nil {
		return nil, err
	}
	score := scores[profile.UserID]
	return &score, nil
}

func (s *TrustService) GetPublicHistory(ctx context.Context, profileID string) ([]model.TrustEvent, error) {
	if _, err := s.executors.GetByID(ctx, profileID); err != nil {
		return nil, err
	}
	summary, err := s.executors.GetTrustSummaryByProfileID(ctx, profileID, 100)
	if err != nil {
		return nil, err
	}
	return summary.Events, nil
}
