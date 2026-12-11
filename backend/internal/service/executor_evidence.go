package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
)

var (
	ErrExecutorEvidenceRoleRequired = errors.New("executor role is required")
	ErrExecutorEvidenceInvalid      = errors.New("invalid executor evidence")
)

type ExecutorEvidenceService struct {
	evidence  *repository.ExecutorEvidenceRepository
	executors *repository.ExecutorRepository
	users     *repository.UserRepository
}

func NewExecutorEvidenceService(
	evidence *repository.ExecutorEvidenceRepository,
	executors *repository.ExecutorRepository,
	users *repository.UserRepository,
) *ExecutorEvidenceService {
	return &ExecutorEvidenceService{evidence: evidence, executors: executors, users: users}
}

func (s *ExecutorEvidenceService) ListSkills(ctx context.Context) ([]model.ExecutorSkillView, error) {
	return s.evidence.ListSkills(ctx)
}

func (s *ExecutorEvidenceService) ListMySkills(ctx context.Context, userID string) ([]model.ExecutorSkillView, error) {
	if err := s.ensureExecutor(ctx, userID); err != nil {
		return nil, err
	}
	return s.evidence.ListExecutorSkills(ctx, userID)
}

func (s *ExecutorEvidenceService) ReplaceMySkills(ctx context.Context, userID string, skills []model.ExecutorSkillInput) ([]model.ExecutorSkillView, error) {
	if err := s.ensureExecutor(ctx, userID); err != nil {
		return nil, err
	}
	if len(skills) > 50 {
		return nil, invalidExecutorEvidence("at most 50 skills may be selected")
	}
	seen := make(map[string]struct{}, len(skills))
	for _, skill := range skills {
		skill.SkillID = strings.TrimSpace(skill.SkillID)
		if skill.SkillID == "" || skill.ProficiencyLevel < 1 || skill.ProficiencyLevel > 5 {
			return nil, invalidExecutorEvidence("each skill requires a skill_id and proficiency_level from 1 to 5")
		}
		if _, ok := seen[skill.SkillID]; ok {
			return nil, invalidExecutorEvidence("skill_id values must be unique")
		}
		seen[skill.SkillID] = struct{}{}
	}
	if err := s.evidence.ReplaceExecutorSkills(ctx, userID, skills); err != nil {
		return nil, err
	}
	return s.evidence.ListExecutorSkills(ctx, userID)
}

func (s *ExecutorEvidenceService) ListMyProjects(ctx context.Context, userID string) ([]model.PortfolioProject, error) {
	if err := s.ensureExecutor(ctx, userID); err != nil {
		return nil, err
	}
	return s.evidence.ListProjects(ctx, userID)
}

func (s *ExecutorEvidenceService) CreateProject(ctx context.Context, userID string, input model.CreatePortfolioProjectInput) (*model.PortfolioProject, error) {
	if err := s.ensureExecutor(ctx, userID); err != nil {
		return nil, err
	}
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	input.Industry = strings.TrimSpace(input.Industry)
	input.Technologies = normalizeStrings(input.Technologies)
	if input.Title == "" || len(input.Title) > 255 {
		return nil, invalidExecutorEvidence("title is required and must be at most 255 characters")
	}
	if len(input.Description) > 5000 || len(input.Industry) > 100 {
		return nil, invalidExecutorEvidence("description must be at most 5000 characters and industry at most 100")
	}
	if len(input.Technologies) > 30 {
		return nil, invalidExecutorEvidence("at most 30 technologies may be listed")
	}
	for _, technology := range input.Technologies {
		if len(technology) > 100 {
			return nil, invalidExecutorEvidence("technology names must be at most 100 characters")
		}
	}
	return s.evidence.CreateProject(ctx, userID, input)
}

func (s *ExecutorEvidenceService) ensureExecutor(ctx context.Context, userID string) error {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if user.Role != model.RoleExecutor || (user.Status != model.StatusActive && user.Status != model.StatusDemo) {
		return ErrExecutorEvidenceRoleRequired
	}
	_, err = s.executors.GetByUserID(ctx, userID)
	return err
}

func invalidExecutorEvidence(message string) error {
	return fmt.Errorf("%w: %s", ErrExecutorEvidenceInvalid, message)
}
