package service

import (
	"context"
	"errors"
	"strings"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
)

var ErrAdminForbidden = repository.ErrAdminForbidden

type AdminService struct {
	users   *repository.UserRepository
	admin   *repository.AdminRepository
	aiUsage *repository.AIUsageRepository
}

func NewAdminService(users *repository.UserRepository, admin *repository.AdminRepository, aiUsage *repository.AIUsageRepository) *AdminService {
	return &AdminService{users: users, admin: admin, aiUsage: aiUsage}
}

func (s *AdminService) requireAdmin(ctx context.Context, userID string) error {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if user.Role != model.RoleAdmin {
		return ErrAdminForbidden
	}
	return nil
}

func (s *AdminService) ListUsers(ctx context.Context, userID, role, status string, limit, offset int) ([]model.AdminUserView, int64, error) {
	if err := s.requireAdmin(ctx, userID); err != nil {
		return nil, 0, err
	}
	return s.admin.ListUsers(ctx, strings.ToLower(strings.TrimSpace(role)), strings.ToLower(strings.TrimSpace(status)), limit, offset)
}

func (s *AdminService) ListTasks(ctx context.Context, userID string, limit, offset int) ([]model.AdminTaskView, int64, error) {
	if err := s.requireAdmin(ctx, userID); err != nil {
		return nil, 0, err
	}
	return s.admin.ListTasks(ctx, limit, offset)
}

func (s *AdminService) ListPilots(ctx context.Context, userID string, limit, offset int) ([]model.AdminPilotView, int64, error) {
	if err := s.requireAdmin(ctx, userID); err != nil {
		return nil, 0, err
	}
	return s.admin.ListPilots(ctx, limit, offset)
}

func (s *AdminService) Stats(ctx context.Context, userID string) (*model.AdminStats, error) {
	if err := s.requireAdmin(ctx, userID); err != nil {
		return nil, err
	}
	return s.admin.Stats(ctx)
}

func (s *AdminService) AIUsage(ctx context.Context, userID string, days, limit int) (map[string]any, error) {
	if err := s.requireAdmin(ctx, userID); err != nil {
		return nil, err
	}
	stats, err := s.aiUsage.Stats(ctx, days)
	if err != nil {
		return nil, err
	}
	logs, err := s.aiUsage.ListRecent(ctx, limit)
	if err != nil {
		return nil, err
	}

	// Юнит-экономика AI (ТЗ 1.1 §27.5): стоимость на диагностику, задачу и пользователя.
	var diagnosticsCost, matchingCost float64
	for _, serviceStat := range stats.ByService {
		switch {
		case strings.HasPrefix(serviceStat.ServiceType, "diagnostics"):
			diagnosticsCost += serviceStat.Cost
		case serviceStat.ServiceType == "match_explain":
			matchingCost += serviceStat.Cost
		}
	}
	economics := map[string]any{"currency": "RUB", "period_days": days}
	if platformStats, serr := s.admin.Stats(ctx); serr == nil {
		economics["diagnostics_completed"] = platformStats.DiagnosticsDone
		economics["tasks_published"] = platformStats.TasksPublished
		if platformStats.DiagnosticsDone > 0 {
			economics["cost_per_diagnostic"] = diagnosticsCost / float64(platformStats.DiagnosticsDone)
		}
		if platformStats.TasksPublished > 0 {
			economics["cost_per_task"] = matchingCost / float64(platformStats.TasksPublished)
		}
	}
	if aiUsers, uerr := s.aiUsage.DistinctUsers(ctx, days); uerr == nil && aiUsers > 0 {
		economics["ai_users"] = aiUsers
		economics["cost_per_user"] = stats.TotalCost / float64(aiUsers)
	}
	return map[string]any{"stats": stats, "logs": logs, "economics": economics}, nil
}

func (s *AdminService) Moderate(ctx context.Context, userID, targetID, action string) error {
	if err := s.requireAdmin(ctx, userID); err != nil {
		return err
	}
	target, err := s.users.GetByID(ctx, targetID)
	if err != nil {
		return err
	}
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "block":
		if target.ID == userID {
			return errors.New("admin cannot block own account")
		}
		return s.admin.SetUserStatus(ctx, targetID, "blocked")
	case "unblock":
		return s.admin.SetUserStatus(ctx, targetID, model.StatusActive)
	case "verify":
		if target.Role != model.RoleExecutor {
			return errors.New("verify action requires an executor account")
		}
		return s.admin.SetExecutorVerification(ctx, targetID, "verified")
	case "reject":
		if target.Role != model.RoleExecutor {
			return errors.New("reject action requires an executor account")
		}
		return s.admin.SetExecutorVerification(ctx, targetID, "rejected")
	default:
		return errors.New("unsupported moderation action")
	}
}
