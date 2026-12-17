package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
)

var (
	ErrPilotInvalid      = errors.New("invalid pilot request")
	ErrPilotRoleRequired = errors.New("customer or assigned executor role is required")
	ErrPilotNotFound     = repository.ErrPilotNotFound
	ErrPilotForbidden    = repository.ErrPilotForbidden
	ErrPilotState        = repository.ErrPilotState
)

type PilotService struct {
	pilots        *repository.PilotRepository
	tasks         *repository.TaskRepository
	users         *repository.UserRepository
	executors     *repository.ExecutorRepository
	notifications *NotificationService
	commissionPct float64
}

func NewPilotService(
	pilots *repository.PilotRepository,
	tasks *repository.TaskRepository,
	users *repository.UserRepository,
	executors *repository.ExecutorRepository,
	notifications *NotificationService,
	commissionPct float64,
) *PilotService {
	return &PilotService{pilots: pilots, tasks: tasks, users: users, executors: executors, notifications: notifications, commissionPct: commissionPct}
}

func (s *PilotService) Start(ctx context.Context, userID, taskID string, input model.CreatePilotInput) (*model.Pilot, error) {
	if err := s.ensureRole(ctx, userID, model.RoleCustomer); err != nil {
		return nil, err
	}
	task, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if task.CustomerID != userID {
		return nil, repository.ErrTaskForbidden
	}
	if task.Status != model.TaskStatusAssigned || task.AssignedExecutorID == nil {
		return nil, repository.ErrTaskState
	}
	if _, err := validatePilotKPIs(task.KPIData); err != nil {
		return nil, err
	}
	if err := validateAgreedPilotAmount(input.AgreedAmount, task); err != nil {
		return nil, err
	}
	pilot, err := s.pilots.Create(ctx, userID, taskID, input)
	if err != nil {
		return nil, err
	}
	if profile, err := s.executors.GetByID(ctx, pilot.ExecutorID); err == nil {
		s.notifications.NotifyBestEffort(ctx, profile.UserID, "pilot",
			"Запущен пилотный проект",
			fmt.Sprintf("По задаче «%s» создан пилот на %.0f %s — проверьте условия и NDA.", task.Title, input.AgreedAmount, pilot.Currency),
			"/opportunity/"+taskID)
	}
	s.notifications.NotifyAdminsBestEffort(ctx, "admin",
		"Запущен пилот",
		fmt.Sprintf("По задаче «%s» запущен пилот на %.0f %s.", task.Title, input.AgreedAmount, pilot.Currency),
		"/admin")
	return pilot, nil
}

func (s *PilotService) GetByTask(ctx context.Context, userID, taskID string) (*model.Pilot, error) {
	return s.pilots.GetByTask(ctx, userID, taskID)
}

// ListByMentor — пилоты, где пользователь является наставником junior-исполнителя.
func (s *PilotService) ListByMentor(ctx context.Context, userID string) ([]*model.MentorPilotItem, error) {
	if err := s.ensureRole(ctx, userID, model.RoleExecutor); err != nil {
		return nil, err
	}
	profile, err := s.executors.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.pilots.ListByMentor(ctx, profile.ID)
}

func (s *PilotService) ListEvents(ctx context.Context, userID, pilotID string) ([]model.PilotEvent, error) {
	return s.pilots.ListEvents(ctx, userID, pilotID)
}

func (s *PilotService) GetNDA(ctx context.Context, userID, pilotID string) (*model.NDAAgreement, error) {
	return s.pilots.GetNDA(ctx, userID, pilotID)
}

func (s *PilotService) AcceptNDA(ctx context.Context, userID, pilotID string, input model.NDAAcceptInput) (*model.NDAAgreement, error) {
	input.DocumentReference = strings.TrimSpace(input.DocumentReference)
	if len(input.DocumentReference) > 500 {
		return nil, invalidPilot("document_reference must be at most 500 characters")
	}
	return s.pilots.AcceptNDA(ctx, userID, pilotID, input.DocumentReference)
}

func (s *PilotService) Submit(ctx context.Context, userID, pilotID string, input model.SubmitPilotInput) (*model.Pilot, error) {
	if err := s.ensureRole(ctx, userID, model.RoleExecutor); err != nil {
		return nil, err
	}
	pilot, err := s.pilots.GetByID(ctx, userID, pilotID)
	if err != nil {
		return nil, err
	}
	var kpis []model.KPI
	if err := json.Unmarshal(pilot.KPISnapshot, &kpis); err != nil {
		return nil, fmt.Errorf("decode pilot KPI snapshot: %w", err)
	}
	results, err := validateKPIResults(input.Results, kpis)
	if err != nil {
		return nil, err
	}
	updated, err := s.pilots.Submit(ctx, userID, pilotID, results)
	if err != nil {
		return nil, err
	}
	if task, err := s.tasks.GetByID(ctx, pilot.TaskID); err == nil {
		s.notifications.NotifyBestEffort(ctx, task.CustomerID, "pilot",
			"Результаты пилота переданы на проверку",
			fmt.Sprintf("Исполнитель отправил фактические значения KPI по задаче «%s».", task.Title),
			"/request/"+pilot.TaskID)
	}
	return updated, nil
}

func (s *PilotService) Decide(ctx context.Context, userID, pilotID string, input model.PilotDecisionInput) (*model.Pilot, error) {
	if err := s.ensureRole(ctx, userID, model.RoleCustomer); err != nil {
		return nil, err
	}
	input, err := normalizeDecision(input)
	if err != nil {
		return nil, err
	}
	updated, err := s.pilots.Decide(ctx, userID, pilotID, input, s.commissionPct)
	if err != nil {
		return nil, err
	}
	s.notifyDecision(ctx, updated, input)
	return updated, nil
}

func (s *PilotService) notifyDecision(ctx context.Context, pilot *model.Pilot, input model.PilotDecisionInput) {
	task, err := s.tasks.GetByID(ctx, pilot.TaskID)
	if err != nil {
		return
	}
	if profile, err := s.executors.GetByID(ctx, pilot.ExecutorID); err == nil {
		verb := map[string]string{"accept": "принял", "revise": "вернул на доработку", "cancel": "отменил"}[input.Decision]
		s.notifications.NotifyBestEffort(ctx, profile.UserID, "pilot", "Решение по пилоту",
			fmt.Sprintf("Заказчик %s результат пилота по задаче «%s».", verb, task.Title), "/opportunity/"+pilot.TaskID)
	}
	if input.Decision == "cancel" {
		s.notifications.NotifyAdminsBestEffort(ctx, "admin", "Пилот отменён",
			fmt.Sprintf("Заказчик отменил пилот по задаче «%s»: %s", task.Title, input.Note), "/admin")
	}
}

func (s *PilotService) ensureRole(ctx context.Context, userID, role string) error {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if user.Role != role || (user.Status != model.StatusActive && user.Status != model.StatusDemo) {
		return ErrPilotRoleRequired
	}
	if role == model.RoleExecutor {
		_, err := s.executors.GetByUserID(ctx, userID)
		return err
	}
	return nil
}

func (s *PilotService) ReportMilestone(ctx context.Context, userID, id string, in model.MilestoneReport) error {
	if err := s.ensureRole(ctx, userID, model.RoleExecutor); err != nil {
		return err
	}
	in.Note = strings.TrimSpace(in.Note)
	if in.Position < 1 || in.Position > 8 || in.Note == "" || len([]rune(in.Note)) > 1000 {
		return invalidPilot("Укажите номер этапа и результат до 1000 символов.")
	}
	owner, task, err := s.pilots.ReportMilestone(ctx, userID, id, in)
	if err != nil {
		return err
	}
	s.notifications.NotifyBestEffort(ctx, owner, "pilot", "Отчёт по внедрению", fmt.Sprintf("Исполнитель передал результат этапа №%d.", in.Position), "/request/"+task)
	return nil
}
