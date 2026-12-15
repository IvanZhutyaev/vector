package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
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

const maxSimulatedPilotAmount = 9999999999.99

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

func validateAgreedPilotAmount(amount float64, task *model.Task) error {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) || amount > maxSimulatedPilotAmount {
		return invalidPilot("agreed_amount must be a positive finite number within the supported range")
	}
	if math.Abs(amount-math.Round(amount*100)/100) > 1e-8 {
		return invalidPilot("agreed_amount may have at most two decimal places")
	}
	if task.BudgetMin != nil && amount < *task.BudgetMin {
		return invalidPilot("agreed_amount is below task budget_min")
	}
	if task.BudgetMax != nil && amount > *task.BudgetMax {
		return invalidPilot("agreed_amount exceeds task budget_max")
	}
	return nil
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
	if err := s.pilots.Submit(ctx, userID, pilotID, results); err != nil {
		return nil, err
	}
	if task, err := s.tasks.GetByID(ctx, pilot.TaskID); err == nil {
		s.notifications.NotifyBestEffort(ctx, task.CustomerID, "pilot",
			"Результаты пилота переданы на проверку",
			fmt.Sprintf("Исполнитель отправил фактические значения KPI по задаче «%s».", task.Title),
			"/request/"+pilot.TaskID)
	}
	return s.pilots.GetByID(ctx, userID, pilotID)
}

func (s *PilotService) Decide(ctx context.Context, userID, pilotID string, input model.PilotDecisionInput) (*model.Pilot, error) {
	if err := s.ensureRole(ctx, userID, model.RoleCustomer); err != nil {
		return nil, err
	}
	input.Decision = strings.ToLower(strings.TrimSpace(input.Decision))
	input.Note = strings.TrimSpace(input.Note)
	input.DeadlineExceptionReason = strings.ToUpper(strings.TrimSpace(input.DeadlineExceptionReason))
	switch input.Decision {
	case "accept":
		if input.DeadlineExceptionReason == "" {
			input.DeadlineExceptionReason = "NONE"
		}
		if input.DeadlineExceptionReason != "NONE" &&
			input.DeadlineExceptionReason != "CUSTOMER_DELAY" &&
			input.DeadlineExceptionReason != "SCOPE_CHANGE" {
			return nil, invalidPilot("deadline_exception_reason must be NONE, CUSTOMER_DELAY or SCOPE_CHANGE")
		}
		if input.DeadlineExceptionReason != "NONE" && input.Note == "" {
			return nil, invalidPilot("note is required when recording a deadline exception")
		}
	case "revise", "cancel":
		if input.DeadlineExceptionReason != "" {
			return nil, invalidPilot("deadline_exception_reason is only accepted with accept")
		}
		if input.Note == "" {
			return nil, invalidPilot("note is required for revise or cancel")
		}
	default:
		return nil, invalidPilot("decision must be accept, revise or cancel")
	}
	if len(input.Note) > 2000 {
		return nil, invalidPilot("note must be at most 2000 characters")
	}
	if err := s.pilots.Decide(ctx, userID, pilotID, input, s.commissionPct); err != nil {
		return nil, err
	}
	updated, err := s.pilots.GetByID(ctx, userID, pilotID)
	if err == nil {
		if profile, perr := s.executors.GetByID(ctx, updated.ExecutorID); perr == nil {
			verb := map[string]string{"accept": "принял", "revise": "вернул на доработку", "cancel": "отменил"}[input.Decision]
			if task, terr := s.tasks.GetByID(ctx, updated.TaskID); terr == nil {
				s.notifications.NotifyBestEffort(ctx, profile.UserID, "pilot",
					"Решение по пилоту",
					fmt.Sprintf("Заказчик %s результат пилота по задаче «%s».", verb, task.Title),
					"/opportunity/"+updated.TaskID)
			}
		}
		if input.Decision == "cancel" {
			if task, terr := s.tasks.GetByID(ctx, updated.TaskID); terr == nil {
				s.notifications.NotifyAdminsBestEffort(ctx, "admin",
					"Пилот отменён",
					fmt.Sprintf("Заказчик отменил пилот по задаче «%s»: %s", task.Title, input.Note),
					"/admin")
			}
		}
	}
	return updated, nil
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

func validatePilotKPIs(raw json.RawMessage) ([]model.KPI, error) {
	var kpis []model.KPI
	if err := json.Unmarshal(raw, &kpis); err != nil || len(kpis) == 0 || len(kpis) > 50 {
		return nil, invalidPilot("the task must define between 1 and 50 structured KPIs")
	}
	seen := make(map[string]struct{}, len(kpis))
	for i := range kpis {
		kpis[i].Name = strings.TrimSpace(kpis[i].Name)
		kpis[i].Unit = strings.TrimSpace(kpis[i].Unit)
		kpis[i].Direction = strings.ToLower(strings.TrimSpace(kpis[i].Direction))
		kpis[i].MeasurementMethod = strings.TrimSpace(kpis[i].MeasurementMethod)
		if kpis[i].Name == "" || len(kpis[i].Name) > 200 || kpis[i].Target == nil || kpis[i].Unit == "" {
			return nil, invalidPilot("each KPI requires a name, unit and target before the pilot")
		}
		hasScoringFields := kpis[i].Baseline != nil && kpis[i].Direction != "" && kpis[i].MeasurementMethod != ""
		if hasScoringFields {
			if len(kpis[i].MeasurementMethod) > 500 {
				return nil, invalidPilot("KPI measurement_method must be at most 500 characters")
			}
			switch kpis[i].Direction {
			case "increase":
				if *kpis[i].Target <= *kpis[i].Baseline {
					return nil, invalidPilot("increase KPI target must be greater than baseline")
				}
			case "decrease":
				if *kpis[i].Target >= *kpis[i].Baseline {
					return nil, invalidPilot("decrease KPI target must be less than baseline")
				}
			default:
				return nil, invalidPilot("KPI direction must be increase or decrease")
			}
		}
		key := strings.ToLower(kpis[i].Name)
		if _, exists := seen[key]; exists {
			return nil, invalidPilot("task KPI names must be unique")
		}
		seen[key] = struct{}{}
	}
	return kpis, nil
}

func validateKPIResults(results []model.KPIResult, kpis []model.KPI) ([]byte, error) {
	if len(kpis) == 0 || len(results) != len(kpis) {
		return nil, invalidPilot("results must include exactly one value for every task KPI")
	}
	expected := make(map[string]model.KPI, len(kpis))
	for _, kpi := range kpis {
		expected[strings.ToLower(strings.TrimSpace(kpi.Name))] = kpi
	}
	seen := make(map[string]struct{}, len(results))
	for i := range results {
		results[i].Name = strings.TrimSpace(results[i].Name)
		results[i].Notes = strings.TrimSpace(results[i].Notes)
		if results[i].Name == "" || len(results[i].Name) > 200 {
			return nil, invalidPilot("each KPI result requires a name of at most 200 characters")
		}
		key := strings.ToLower(results[i].Name)
		if _, exists := seen[key]; exists {
			return nil, invalidPilot("KPI result names must be unique")
		}
		seen[key] = struct{}{}
		if _, ok := expected[key]; !ok {
			return nil, invalidPilot("KPI result names must match the task KPI names")
		}
		if results[i].ActualValue == nil || math.IsNaN(*results[i].ActualValue) || math.IsInf(*results[i].ActualValue, 0) {
			return nil, invalidPilot("each KPI result requires a finite numeric actual_value")
		}
		kpi := expected[key]
		unit := strings.ToLower(strings.TrimSpace(kpi.Unit))
		v := *results[i].ActualValue
		switch unit {
		case "%", "процент", "проценты", "percent":
			if v < 0 || v > 100 {
				return nil, invalidPilot("Доля должна быть от 0 до 100%.")
			}
		case "мин", "мин.", "минут", "minutes", "час", "ч", "сек", "сек.", "seconds", "hours":
			if v < 0 {
				return nil, invalidPilot("Время не может быть отрицательным.")
			}
		}
		results[i].Name = kpi.Name
		if len(results[i].Notes) > 1000 {
			return nil, invalidPilot("KPI result notes must be at most 1000 characters")
		}
	}
	return json.Marshal(results)
}

func invalidPilot(message string) error {
	return fmt.Errorf("%w: %s", ErrPilotInvalid, message)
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
