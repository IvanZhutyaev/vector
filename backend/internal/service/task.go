package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
)

var (
	ErrTaskNotFound     = repository.ErrTaskNotFound
	ErrTaskState        = repository.ErrTaskState
	ErrTaskForbidden    = repository.ErrTaskForbidden
	ErrTaskInvalid      = errors.New("invalid task")
	ErrTaskRoleRequired = errors.New("customer role is required")
)

type TaskService struct {
	tasks     *repository.TaskRepository
	companies *repository.CompanyRepository
	users     *repository.UserRepository
}

func NewTaskService(tasks *repository.TaskRepository, companies *repository.CompanyRepository, users *repository.UserRepository) *TaskService {
	return &TaskService{tasks: tasks, companies: companies, users: users}
}

func (s *TaskService) Create(ctx context.Context, customerID string, input model.TaskCreateInput) (*model.Task, error) {
	user, err := s.users.GetByID(ctx, customerID)
	if err != nil {
		return nil, err
	}
	if user.Role != model.RoleCustomer || (user.Status != model.StatusActive && user.Status != model.StatusDemo) {
		return nil, ErrTaskRoleRequired
	}
	if strings.TrimSpace(input.CompanyID) == "" {
		// Как в DiagnosticService.Start: пустой company_id → компания владельца.
		// Это убирает класс ошибок «company belongs to another user» из-за
		// устаревшего companyId на клиенте.
		owned, err := s.companies.GetByOwnerID(ctx, customerID)
		if err != nil {
			if errors.Is(err, repository.ErrCompanyNotFound) {
				return nil, invalidTask("company_id is required")
			}
			return nil, err
		}
		input.CompanyID = owned.ID
	}
	company, err := s.companies.GetByID(ctx, input.CompanyID)
	if err != nil {
		return nil, err
	}
	if company.OwnerID != customerID {
		return nil, ErrTaskForbidden
	}

	industry := strings.TrimSpace(input.Industry)
	if industry == "" {
		industry = strings.TrimSpace(company.Industry)
	}
	kpiData := input.KPIData
	if len(kpiData) == 0 {
		kpiData = json.RawMessage(`[]`)
	}
	task := &model.Task{
		CustomerID:         customerID,
		CompanyID:          input.CompanyID,
		Title:              strings.TrimSpace(input.Title),
		Description:        strings.TrimSpace(input.Description),
		Category:           strings.TrimSpace(input.Category),
		Industry:           industry,
		RequiredSkills:     normalizeStrings(input.RequiredSkills),
		Technologies:       normalizeStrings(input.Technologies),
		RequiredLegalForms: normalizeLegalForms(input.RequiredLegalForms),
		BudgetMin:          input.BudgetMin,
		BudgetMax:          input.BudgetMax,
		Currency:           normalizeCurrency(input.Currency),
		Deadline:           input.Deadline,
		Complexity:         normalizeComplexity(input.Complexity),
		KPIData:            kpiData,
		IsMicrotask:        input.IsMicrotask,
		Status:             model.TaskStatusDraft,
	}
	if err := validateTaskDraft(task); err != nil {
		return nil, err
	}
	if o := input.Copilot; o != nil {
		if !o.Confirmed || len(o.DocumentID) != 36 || strings.ContainsRune(o.DocumentID, 0) || o.Position < 1 || o.Position > 6 ||
			o.Version < 1 || o.Revision < 1 || task.Description == "" || len(task.RequiredSkills) == 0 {
			return nil, invalidTask("Подтвердите черновик, укажите версию процесса, описание и навыки.")
		}
	}
	if err := s.tasks.Create(ctx, task, input.Copilot); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *TaskService) Get(ctx context.Context, userID, id string) (*model.Task, error) {
	task, err := s.tasks.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if task.CustomerID != userID && !isOpenTaskStatus(task.Status) {
		canView, err := s.tasks.CanExecutorView(ctx, id, userID)
		if err != nil {
			return nil, err
		}
		if !canView {
			return nil, ErrTaskForbidden
		}
	}
	return task, nil
}

func (s *TaskService) List(ctx context.Context, userID string, filter model.TaskListFilter) ([]*model.Task, int64, error) {
	if filter.Status != "" && !isTaskStatus(filter.Status) {
		return nil, 0, invalidTask("unknown status")
	}
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	filter.Industry = strings.TrimSpace(filter.Industry)
	filter.Category = strings.TrimSpace(filter.Category)
	return s.tasks.ListVisible(ctx, userID, filter)
}

func (s *TaskService) UpdateDraft(ctx context.Context, userID, id string, patch model.TaskPatch) (*model.Task, error) {
	task, err := s.tasks.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if task.CustomerID != userID {
		return nil, ErrTaskForbidden
	}
	if task.Status != model.TaskStatusDraft {
		return nil, ErrTaskState
	}
	applyTaskPatch(task, patch)
	if err := validateTaskDraft(task); err != nil {
		return nil, err
	}
	if err := s.tasks.UpdateDraft(ctx, task); err != nil {
		return nil, err
	}
	return s.tasks.GetByID(ctx, id)
}

func (s *TaskService) Publish(ctx context.Context, userID, id string) (*model.Task, error) {
	task, err := s.tasks.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if task.CustomerID != userID {
		return nil, ErrTaskForbidden
	}
	if task.Status != model.TaskStatusDraft {
		return nil, ErrTaskState
	}
	if err := validateTaskForPublish(task, time.Now()); err != nil {
		return nil, err
	}
	if !CanTransitionTask(task.Status, model.TaskStatusPublished) {
		return nil, ErrTaskState
	}
	if err := s.tasks.Transition(ctx, id, task.Status, model.TaskStatusPublished); err != nil {
		return nil, err
	}
	return s.tasks.GetByID(ctx, id)
}

func (s *TaskService) Cancel(ctx context.Context, userID, id string) (*model.Task, error) {
	task, err := s.tasks.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if task.CustomerID != userID {
		return nil, ErrTaskForbidden
	}
	if !CanTransitionTask(task.Status, model.TaskStatusCancelled) {
		return nil, ErrTaskState
	}
	if err := s.tasks.Transition(ctx, id, task.Status, model.TaskStatusCancelled); err != nil {
		return nil, err
	}
	return s.tasks.GetByID(ctx, id)
}

func CanTransitionTask(from, to model.TaskStatus) bool {
	switch from {
	case model.TaskStatusDraft:
		return to == model.TaskStatusPublished || to == model.TaskStatusCancelled
	case model.TaskStatusPublished:
		return to == model.TaskStatusMatching || to == model.TaskStatusCancelled
	case model.TaskStatusMatching:
		return to == model.TaskStatusInReview || to == model.TaskStatusCancelled
	case model.TaskStatusInReview:
		return to == model.TaskStatusAssigned || to == model.TaskStatusCancelled
	case model.TaskStatusAssigned:
		return to == model.TaskStatusPilotActive || to == model.TaskStatusCancelled
	case model.TaskStatusPilotActive:
		return to == model.TaskStatusCompleted
	default:
		return false
	}
}

func validateTaskForPublish(task *model.Task, now time.Time) error {
	if err := validateTaskDraft(task); err != nil {
		return err
	}
	if task.Title == "" || task.Description == "" {
		return invalidTask("title and description are required to publish")
	}
	if len(task.RequiredSkills) == 0 {
		return invalidTask("at least one required skill is required to publish")
	}
	if task.Deadline != nil && !task.Deadline.After(now) {
		return invalidTask("deadline must be in the future")
	}
	return nil
}

func validateTaskDraft(task *model.Task) error {
	if task.Title == "" {
		return invalidTask("title is required")
	}
	if utf8.RuneCountInString(task.Title) > 200 {
		return invalidTask("title must be at most 200 characters")
	}
	if task.BudgetMin != nil && *task.BudgetMin < 0 {
		return invalidTask("budget_min cannot be negative")
	}
	if task.BudgetMax != nil && *task.BudgetMax < 0 {
		return invalidTask("budget_max cannot be negative")
	}
	if task.BudgetMin != nil && task.BudgetMax != nil && *task.BudgetMin > *task.BudgetMax {
		return invalidTask("budget_min cannot exceed budget_max")
	}
	if !validCurrency(task.Currency) {
		return invalidTask("currency must be a three-letter ISO code")
	}
	switch task.Complexity {
	case "", "low", "medium", "high":
	default:
		return invalidTask("complexity must be low, medium or high")
	}
	if len(task.RequiredSkills) > 50 || len(task.Technologies) > 50 {
		return invalidTask("required_skills and technologies are limited to 50 entries")
	}
	if len(task.RequiredLegalForms) > 4 {
		return invalidTask("required_legal_forms is limited to 4 entries")
	}
	for _, form := range task.RequiredLegalForms {
		if !validLegalForm(form) {
			return invalidTask("required_legal_forms contains an unsupported legal form")
		}
	}
	var kpis []json.RawMessage
	if !json.Valid(task.KPIData) || json.Unmarshal(task.KPIData, &kpis) != nil || kpis == nil {
		return invalidTask("kpi_data must be a JSON array")
	}
	for _, kpi := range kpis {
		var object map[string]json.RawMessage
		if err := json.Unmarshal(kpi, &object); err != nil || object == nil {
			return invalidTask("each kpi_data item must be a JSON object")
		}
	}
	return nil
}

func applyTaskPatch(task *model.Task, patch model.TaskPatch) {
	if patch.Title != nil {
		task.Title = strings.TrimSpace(*patch.Title)
	}
	if patch.Description != nil {
		task.Description = strings.TrimSpace(*patch.Description)
	}
	if patch.Category != nil {
		task.Category = strings.TrimSpace(*patch.Category)
	}
	if patch.Industry != nil {
		task.Industry = strings.TrimSpace(*patch.Industry)
	}
	if patch.RequiredSkills != nil {
		task.RequiredSkills = normalizeStrings(*patch.RequiredSkills)
	}
	if patch.Technologies != nil {
		task.Technologies = normalizeStrings(*patch.Technologies)
	}
	if patch.RequiredLegalForms != nil {
		task.RequiredLegalForms = normalizeLegalForms(*patch.RequiredLegalForms)
	}
	if patch.BudgetMin != nil {
		task.BudgetMin = patch.BudgetMin
	}
	if patch.BudgetMax != nil {
		task.BudgetMax = patch.BudgetMax
	}
	if patch.Currency != nil {
		task.Currency = normalizeCurrency(*patch.Currency)
	}
	if patch.Deadline != nil {
		task.Deadline = patch.Deadline
	}
	if patch.Complexity != nil {
		task.Complexity = normalizeComplexity(*patch.Complexity)
	}
	if patch.KPIData != nil {
		task.KPIData = *patch.KPIData
	}
}

func normalizeStrings(values []string) []string {
	result := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		key := strings.ToLower(value)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, value)
	}
	return result
}

func normalizeCurrency(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "RUB"
	}
	return strings.ToUpper(value)
}

func normalizeComplexity(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func normalizeLegalForms(values []string) []string {
	result := normalizeStrings(values)
	for i := range result {
		result[i] = strings.ToLower(result[i])
	}
	return result
}

func validLegalForm(value string) bool {
	switch value {
	case "individual", "self_employed", "individual_entrepreneur", "company":
		return true
	default:
		return false
	}
}

func validCurrency(value string) bool {
	if len(value) != 3 {
		return false
	}
	for _, char := range value {
		if char < 'A' || char > 'Z' {
			return false
		}
	}
	return true
}

func isTaskStatus(status model.TaskStatus) bool {
	switch status {
	case model.TaskStatusDraft, model.TaskStatusPublished, model.TaskStatusMatching, model.TaskStatusInReview,
		model.TaskStatusAssigned, model.TaskStatusPilotActive, model.TaskStatusCompleted, model.TaskStatusCancelled:
		return true
	default:
		return false
	}
}

// isOpenTaskStatus — статусы, в которых задача открыта для откликов исполнителей.
func isOpenTaskStatus(status model.TaskStatus) bool {
	return status == model.TaskStatusPublished || status == model.TaskStatusMatching || status == model.TaskStatusInReview
}

func invalidTask(message string) error {
	return fmt.Errorf("%w: %s", ErrTaskInvalid, message)
}

// Launch writes the reviewed fields and publishes in one conditional UPDATE.
func (s *TaskService) Launch(ctx context.Context, userID, id string, in model.LaunchInput) (*model.Task, error) {
	task, err := s.tasks.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if task.CustomerID != userID {
		return nil, ErrTaskForbidden
	}
	if task.Status != model.TaskStatusDraft || !in.UpdatedAt.Equal(task.UpdatedAt) {
		return nil, ErrTaskState
	}
	if !in.Confirmed || in.Deadline.IsZero() || validateAgreedPilotAmount(in.BudgetMax, &model.Task{BudgetMin: task.BudgetMin}) != nil {
		return nil, invalidTask("Проверьте бюджет, срок и согласие на публикацию.")
	}
	task.Title = strings.TrimSpace(in.Title)
	task.Description = strings.TrimSpace(in.Description)
	task.RequiredSkills = normalizeStrings(in.RequiredSkills)
	task.BudgetMax = &in.BudgetMax
	task.Deadline = &in.Deadline
	for i := range in.KPIData {
		k := &in.KPIData[i]
		k.Direction = strings.ToLower(strings.TrimSpace(k.Direction))
		k.Name = strings.TrimSpace(k.Name)
		if k.Baseline == nil || k.Direction == "" || strings.TrimSpace(k.MeasurementMethod) == "" {
			return nil, invalidTask("Заполните исходные показатели, направление изменения и способ замера.")
		}
	}
	task.KPIData, err = json.Marshal(in.KPIData)
	if err != nil {
		return nil, err
	}
	if _, err = validatePilotKPIs(task.KPIData); err != nil {
		return nil, invalidTask("Проверьте названия KPI, единицы, исходные значения и цели.")
	}
	if err = validateTaskForPublish(task, time.Now()); err != nil {
		return nil, err
	}
	task.Status = model.TaskStatusPublished
	if err = s.tasks.UpdateDraft(ctx, task); err != nil {
		return nil, err
	}
	return s.tasks.GetByID(ctx, id)
}
