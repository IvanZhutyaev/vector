package service

import (
	"context"
	"errors"
	"strings"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
)

type ExecutorService struct {
	repo     *repository.ExecutorRepository
	evidence *repository.ExecutorEvidenceRepository
	trust    *TrustService
}

func NewExecutorService(repo *repository.ExecutorRepository, evidence *repository.ExecutorEvidenceRepository, trust *TrustService) *ExecutorService {
	return &ExecutorService{repo: repo, evidence: evidence, trust: trust}
}

func (s *ExecutorService) Create(ctx context.Context, p *model.ExecutorProfile) error {
	_, err := s.repo.GetByUserID(ctx, p.UserID)
	if err == nil {
		return ErrExecutorAlreadyExists
	}
	if !errors.Is(err, repository.ErrExecutorNotFound) {
		return err
	}
	p.LegalForm = strings.ToLower(strings.TrimSpace(p.LegalForm))
	if !validExecutorLegalForm(p.LegalForm) {
		return ErrExecutorInvalid
	}
	return s.repo.Create(ctx, p)
}

func (s *ExecutorService) GetByID(ctx context.Context, id string) (*model.ExecutorProfile, error) {
	profile, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.attachTrustScores(ctx, []*model.ExecutorProfile{profile}); err != nil {
		return nil, err
	}
	return profile, nil
}

func (s *ExecutorService) GetByUserID(ctx context.Context, userID string) (*model.ExecutorProfile, error) {
	profile, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if err := s.attachTrustScores(ctx, []*model.ExecutorProfile{profile}); err != nil {
		return nil, err
	}
	return profile, nil
}

func (s *ExecutorService) Update(ctx context.Context, id string, p *model.ExecutorProfile) error {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if existing.UserID != p.UserID {
		return errors.New("forbidden: not your profile")
	}
	p.LegalForm = strings.ToLower(strings.TrimSpace(p.LegalForm))
	if !validExecutorLegalForm(p.LegalForm) {
		return ErrExecutorInvalid
	}
	p.ID = id
	return s.repo.Update(ctx, p)
}

func (s *ExecutorService) SubmitVerification(ctx context.Context, userID, legalForm, inn, portfolioURL string) (*model.ExecutorProfile, error) {
	legalForm = strings.ToLower(strings.TrimSpace(legalForm))
	inn = NormalizeINN(inn)
	portfolioURL = strings.TrimSpace(portfolioURL)
	var legalFormPtr, innPtr, portfolioURLPtr *string
	if legalForm != "" {
		if !validExecutorLegalForm(legalForm) {
			return nil, ErrExecutorInvalid
		}
		legalFormPtr = &legalForm
	}
	if inn != "" {
		if !ValidateINN(inn) {
			return nil, ErrExecutorInvalid
		}
		innPtr = &inn
	}
	if portfolioURL != "" {
		if len(portfolioURL) > 500 {
			return nil, ErrExecutorInvalid
		}
		portfolioURLPtr = &portfolioURL
	}
	if err := s.repo.SubmitVerification(ctx, userID, legalFormPtr, innPtr, portfolioURLPtr); err != nil {
		return nil, err
	}
	return s.GetByUserID(ctx, userID)
}

func (s *ExecutorService) List(ctx context.Context, limit, offset int) ([]*model.ExecutorProfile, error) {
	profiles, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	if err := s.attachTrustScores(ctx, profiles); err != nil {
		return nil, err
	}
	return profiles, nil
}

func (s *ExecutorService) attachTrustScores(ctx context.Context, profiles []*model.ExecutorProfile) error {
	if len(profiles) == 0 {
		return nil
	}
	userIDs := make([]string, 0, len(profiles))
	for _, profile := range profiles {
		userIDs = append(userIDs, profile.UserID)
	}
	scores, err := s.trust.GetScoresByUserIDs(ctx, userIDs)
	if err != nil {
		return err
	}
	for _, profile := range profiles {
		score := scores[profile.UserID]
		profile.TrustRating = &score
		profile.TrustScore = score.Score
	}
	if s.evidence != nil {
		if err := s.attachEvidence(ctx, profiles); err != nil {
			return err
		}
	}
	return nil
}

func (s *ExecutorService) attachEvidence(ctx context.Context, profiles []*model.ExecutorProfile) error {
	userIDs := make([]string, 0, len(profiles))
	for _, profile := range profiles {
		userIDs = append(userIDs, profile.UserID)
	}
	skills, err := s.evidence.ListSkillsByUserIDs(ctx, userIDs)
	if err != nil {
		return err
	}
	projects, err := s.evidence.ListProjectsByUserIDs(ctx, userIDs)
	if err != nil {
		return err
	}
	for _, profile := range profiles {
		profile.Skills = skills[profile.UserID]
		profile.Projects = projects[profile.UserID]
	}
	return nil
}

var ErrExecutorNotFound = repository.ErrExecutorNotFound
var ErrExecutorAlreadyExists = errors.New("executor profile already exists")
var ErrExecutorInvalid = errors.New("invalid executor profile")

func validExecutorLegalForm(value string) bool {
	switch value {
	case "", "individual", "self_employed", "individual_entrepreneur", "company":
		return true
	default:
		return false
	}
}
