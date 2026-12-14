package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/IvanZhutyaev/vector/backend/internal/aiclient"
	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
)

var (
	ErrDiagnosticStream      = errors.New("Связь с помощником прервалась. Отправьте сообщение ещё раз.")
	ErrDiagnosticNotFound    = repository.ErrDiagnosticNotFound
	ErrDiagnosticForbidden   = errors.New("diagnostic belongs to another user")
	ErrDiagnosticState       = repository.ErrDiagnosticState
	ErrDiagnosticIncomplete  = errors.New("diagnostic result is incomplete")
	ErrDiagnosticUnavailable = errors.New("Сервис диагностики временно недоступен. Ответы сохранены. Повторите формирование отчёта.")
	ErrDiagnosticInvalid     = errors.New("invalid diagnostic input")
)

const (
	MaxDiagnosticMessageLength = 10_000
	// MaxDiagnosticUserMessages — потолок ответов пользователя за одну диагностику.
	// После него диалог принудительно завершается: дальше вопросы не нужны для ТЗ.
	MaxDiagnosticUserMessages = 15
)

type DiagnosticService struct {
	repo          *repository.DiagnosticRepository
	companies     *repository.CompanyRepository
	ai            *aiclient.Client
	aiUsage       *repository.AIUsageRepository
	pricing       AIUsagePricing
	notifications *NotificationService
}

func NewDiagnosticService(repo *repository.DiagnosticRepository, companies *repository.CompanyRepository, ai *aiclient.Client, aiUsage *repository.AIUsageRepository, pricing AIUsagePricing, notifications *NotificationService) *DiagnosticService {
	return &DiagnosticService{repo: repo, companies: companies, ai: ai, aiUsage: aiUsage, pricing: pricing, notifications: notifications}
}

func (s *DiagnosticService) recordAIUsage(ctx context.Context, userID, serviceType, source string, usage *aiclient.AIUsage, demo bool) {
	if s.aiUsage == nil {
		return
	}
	provider := source
	if provider == "" && usage != nil {
		provider = usage.Source
	}
	if provider == "" {
		provider = "unknown"
	}
	entry := &model.AIUsageLog{
		UserID:      &userID,
		ServiceType: serviceType,
		Provider:    provider,
		Calls:       1,
		Status:      "ok",
	}
	if demo || provider == "mock" || provider == "demo" {
		entry.Status = "demo"
	}
	if usage != nil {
		entry.Calls = usage.Calls
		if usage.Calls <= 0 {
			entry.Calls = 1
		}
		entry.Model = usage.Model
		entry.InputTokens = usage.PromptTokens
		entry.OutputTokens = usage.CompletionTokens
		entry.TotalTokens = usage.TotalTokens
		if provider == "gigachat" {
			entry.EstimatedCost = s.pricing.Estimate(usage.PromptTokens, usage.CompletionTokens)
		}
		entry.CostCurrency = "RUB"
		latency := int(usage.LatencyMs + 0.5)
		entry.LatencyMs = &latency
	}
	_ = s.aiUsage.Insert(ctx, entry)
}

func (s *DiagnosticService) Start(ctx context.Context, userID string, companyID *string, contextData map[string]any) (*model.Diagnostic, error) {
	if companyID == nil || strings.TrimSpace(*companyID) == "" {
		owned, err := s.companies.GetByOwnerID(ctx, userID)
		if err != nil {
			if errors.Is(err, repository.ErrCompanyNotFound) {
				return nil, ErrDiagnosticInvalid
			}
			return nil, err
		}
		id := owned.ID
		companyID = &id
	}
	company, err := s.companies.GetByID(ctx, *companyID)
	if err != nil {
		return nil, err
	}
	if company.OwnerID != userID {
		return nil, ErrDiagnosticForbidden
	}
	if contextData == nil {
		contextData = map[string]any{}
	}
	raw, err := json.Marshal(contextData)
	if err != nil {
		return nil, err
	}
	d := &model.Diagnostic{
		CompanyID:       companyID,
		UserID:          userID,
		Status:          model.DiagnosticInProgress,
		BusinessContext: raw,
		AISource:        "demo",
	}
	if err := s.repo.Create(ctx, d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *DiagnosticService) Get(ctx context.Context, userID, id string) (*model.Diagnostic, error) {
	d, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if d.UserID != userID {
		return nil, ErrDiagnosticForbidden
	}
	return d, nil
}

func (s *DiagnosticService) List(ctx context.Context, userID string, limit, offset int) ([]*model.Diagnostic, error) {
	return s.repo.ListByUser(ctx, userID, limit, offset)
}

func (s *DiagnosticService) ListMessages(ctx context.Context, userID, diagnosticID string) ([]*model.DiagnosticMessage, error) {
	d, err := s.Get(ctx, userID, diagnosticID)
	if err != nil {
		return nil, err
	}
	return s.repo.ListMessages(ctx, d.ID)
}

func (s *DiagnosticService) AddMessage(ctx context.Context, userID, id, content string, preview func(string) error) (*model.DiagnosticMessage, error) {
	d, err := s.Get(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if d.Status != model.DiagnosticInProgress {
		return nil, ErrDiagnosticState
	}
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, fmt.Errorf("%w: content is required", ErrDiagnosticInvalid)
	}
	if len([]rune(content)) > MaxDiagnosticMessageLength {
		return nil, fmt.Errorf("%w: content exceeds %d characters", ErrDiagnosticInvalid, MaxDiagnosticMessageLength)
	}

	userMessage := &model.DiagnosticMessage{
		DiagnosticID: id,
		SenderType:   "user",
		Content:      content,
		Metadata:     json.RawMessage(`{"demo":false}`),
	}
	messages, err := s.repo.ListMessages(ctx, id)
	if err != nil {
		return nil, err
	}
	expected := len(messages)
	messages = append(messages, userMessage)
	userMessageCount := 0
	aiMessages := make([]any, 0, len(messages))
	for _, message := range messages {
		aiMessages = append(aiMessages, map[string]any{
			"sender_type": message.SenderType,
			"content":     message.Content,
		})
		if message.SenderType == "user" {
			userMessageCount++
		}
	}

	// Лимит вопросов исчерпан — не дёргаем LLM, сразу помечаем диалог готовым.
	// Отчёт соберётся из всей истории на /complete в любом случае.
	if userMessageCount > MaxDiagnosticUserMessages {
		return nil, ErrDiagnosticState
	}
	if userMessageCount == MaxDiagnosticUserMessages {
		assistantMessage := &model.DiagnosticMessage{
			DiagnosticID: id,
			SenderType:   "assistant",
			Content:      "Спасибо! Достаточно данных — формирую отчёт диагностики.",
			Metadata:     json.RawMessage(`{"missing":[],"ready":true,"demo":false,"source":"limit"}`),
		}
		if err := s.repo.AppendTurn(ctx, userMessage, assistantMessage, expected); err != nil {
			return nil, err
		}
		return assistantMessage, nil
	}

	company := s.diagnosticCompanyView(ctx, d)
	input := aiclient.DiagnosticMessageRequest{
		DiagnosticID: id,
		Company:      company,
		Messages:     aiMessages,
		Message:      content,
	}
	var assistantResponse aiclient.DiagnosticMessageResponse
	var aiErr error
	if preview != nil {
		assistantResponse, aiErr = s.ai.StreamDiagnosticMessage(ctx, input, preview)
		if aiErr != nil {
			return nil, ErrDiagnosticStream
		}
	} else {
		assistantResponse, aiErr = s.ai.DiagnosticMessage(ctx, input)
	}
	if aiErr != nil || strings.TrimSpace(assistantResponse.Message) == "" {
		assistantResponse = aiclient.DiagnosticMessageResponse{
			Message: "Помощник временно недоступен. Опишите процесс, объём работы и желаемый результат. Затем повторите формирование отчёта.",
			Missing: []string{}, Source: "demo", Demo: true,
		}
	}

	s.recordAIUsage(ctx, userID, "diagnostics.message", assistantResponse.Source, assistantResponse.Usage, assistantResponse.Demo || aiErr != nil)
	messageInfo := map[string]any{
		"missing": assistantResponse.Missing,
		"ready":   assistantResponse.Ready,
		"demo":    assistantResponse.Demo,
		"source":  assistantResponse.Source,
	}
	if usage := assistantResponse.Usage; usage != nil && !assistantResponse.Demo {
		messageInfo["model"] = usage.Model
		messageInfo["latency_ms"] = usage.LatencyMs
	}
	metadata, _ := json.Marshal(messageInfo)
	assistantMessage := &model.DiagnosticMessage{
		DiagnosticID: id,
		SenderType:   "assistant",
		Content:      assistantResponse.Message,
		Metadata:     metadata,
	}
	if err := s.repo.AppendTurn(ctx, userMessage, assistantMessage, expected); err != nil {
		return nil, err
	}
	assistantMessage.Metadata = metadata
	return assistantMessage, nil
}

func (s *DiagnosticService) Complete(ctx context.Context, userID, id string) (*model.Diagnostic, error) {
	d, err := s.Get(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if d.Status == model.DiagnosticCompleted {
		return d, nil
	}
	if d.Status != model.DiagnosticInProgress {
		return nil, ErrDiagnosticState
	}
	messages, err := s.repo.ListMessages(ctx, id)
	if err != nil {
		return nil, err
	}
	if len(messages) == 0 {
		return nil, fmt.Errorf("%w: сначала опишите задачу", ErrDiagnosticInvalid)
	}
	aiMessages := make([]any, 0, len(messages))
	for _, message := range messages {
		aiMessages = append(aiMessages, map[string]any{
			"sender_type": message.SenderType,
			"content":     message.Content,
		})
	}
	company := s.diagnosticCompanyView(ctx, d)
	response, aiErr := s.ai.DiagnosticComplete(ctx, aiclient.DiagnosticCompleteRequest{
		DiagnosticID: id,
		Company:      company,
		Messages:     aiMessages,
	})
	if aiErr != nil || len(response.Result) == 0 {
		return nil, ErrDiagnosticUnavailable
	}

	result, err := validateDiagnosticResult(response.Result)
	if err != nil {
		return nil, err
	}
	taskDraftRaw := response.TaskDraft
	if len(taskDraftRaw) == 0 {
		taskDraftRaw, err = json.Marshal(result.TaskDraft)
		if err != nil {
			return nil, err
		}
	}
	source := response.Source
	if source == "" {
		source = "demo"
	}
	s.recordAIUsage(ctx, userID, "diagnostics.complete", source, response.Usage, response.Demo || aiErr != nil)
	if err := s.repo.Complete(ctx, id, mustMarshal(result), taskDraftRaw, source, len(messages)); err != nil {
		return nil, err
	}
	s.notifications.NotifyBestEffort(ctx, userID, "diagnostic",
		"Диагностика завершена",
		"Отчёт и черновик технического задания готовы. Откройте раздел «Диагностика».",
		"/diagnostics")
	return s.repo.GetByID(ctx, id)
}

func (s *DiagnosticService) UpdateTaskDraft(ctx context.Context, userID, id string, draft model.TaskDraft) (*model.TaskDraft, error) {
	d, err := s.Get(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if d.Status != model.DiagnosticCompleted {
		return nil, ErrDiagnosticState
	}
	draft.Title = strings.TrimSpace(draft.Title)
	draft.ProblemDescription = strings.TrimSpace(draft.ProblemDescription)
	draft.Goal = strings.TrimSpace(draft.Goal)
	if draft.Title == "" || draft.ProblemDescription == "" || draft.Goal == "" {
		return nil, fmt.Errorf("%w: title, problem_description and goal are required", ErrDiagnosticIncomplete)
	}
	raw, err := json.Marshal(draft)
	if err != nil {
		return nil, err
	}
	if err := s.repo.UpdateTaskDraft(ctx, id, raw); err != nil {
		return nil, err
	}
	draftCopy := draft
	return &draftCopy, nil
}

func (s *DiagnosticService) Cancel(ctx context.Context, userID, id string) (*model.Diagnostic, error) {
	d, err := s.Get(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if d.Status != model.DiagnosticInProgress {
		return nil, ErrDiagnosticState
	}
	if err := s.repo.Cancel(ctx, id); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

func validateDiagnosticResult(raw json.RawMessage) (*model.DiagnosticResult, error) {
	var result model.DiagnosticResult
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("%w: invalid JSON: %v", ErrDiagnosticIncomplete, err)
	}
	required := map[string]string{
		"company_summary":    result.CompanySummary,
		"identified_problem": result.IdentifiedProblem,
		"current_process":    result.CurrentProcess,
		"proposed_solution":  result.ProposedSolution,
		"ai_fit":             result.AIFit,
		"complexity":         result.Complexity,
	}
	for field, value := range required {
		if strings.TrimSpace(value) == "" {
			return nil, fmt.Errorf("%w: missing %s", ErrDiagnosticIncomplete, field)
		}
	}
	switch result.Complexity {
	case "low", "medium", "high":
	default:
		return nil, fmt.Errorf("%w: complexity must be low, medium or high", ErrDiagnosticIncomplete)
	}
	// ai_applications, limitations и missing_data могут честно быть пустыми
	// (например, ИИ неприменим или данные собраны полностью) — не требуем их.
	if len(result.RootCauses) == 0 ||
		len(result.ExpectedResults) == 0 ||
		len(result.PreliminaryKPIs) == 0 ||
		len(result.RequiredData) == 0 ||
		len(result.Risks) == 0 ||
		len(result.NextActions) == 0 {
		return nil, fmt.Errorf("%w: the diagnostic result is missing required arrays", ErrDiagnosticIncomplete)
	}
	if strings.TrimSpace(result.TaskDraft.Title) == "" ||
		strings.TrimSpace(result.TaskDraft.ProblemDescription) == "" ||
		strings.TrimSpace(result.TaskDraft.Goal) == "" {
		return nil, fmt.Errorf("%w: task_draft title, problem_description and goal are required", ErrDiagnosticIncomplete)
	}
	return &result, nil
}

func (s *DiagnosticService) companyView(ctx context.Context, companyID *string) map[string]any {
	if companyID == nil {
		return nil
	}
	company, err := s.companies.GetByID(ctx, *companyID)
	if err != nil {
		return nil
	}
	view := map[string]any{
		"id":             company.ID,
		"name":           company.Name,
		"industry":       company.Industry,
		"description":    company.Description,
		"employee_count": company.EmployeeCount,
	}
	if len(company.BusinessContext) > 0 {
		var ctx map[string]any
		if err := json.Unmarshal(company.BusinessContext, &ctx); err == nil && len(ctx) > 0 {
			view["business_context"] = ctx
		}
	}
	return view
}

// diagnosticCompanyView объединяет данные компании с контекстом,
// который заказчик указал при старте диагностики (из профиля регистрации).
func (s *DiagnosticService) diagnosticCompanyView(ctx context.Context, d *model.Diagnostic) map[string]any {
	view := s.companyView(ctx, d.CompanyID)
	if view == nil {
		view = map[string]any{}
	}
	if len(d.BusinessContext) > 0 {
		var sessionCtx map[string]any
		if err := json.Unmarshal(d.BusinessContext, &sessionCtx); err == nil && len(sessionCtx) > 0 {
			view["session_context"] = sessionCtx
		}
	}
	return view
}

func mustMarshal(value any) json.RawMessage {
	raw, err := json.Marshal(value)
	if err != nil {
		return json.RawMessage(`{}`)
	}
	return raw
}
