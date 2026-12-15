package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/IvanZhutyaev/vector/backend/internal/aiclient"
	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
)

var (
	ErrMatchingForbidden = errors.New("matching access is forbidden")
	ErrMatchingInvalid   = errors.New("task cannot be matched")
)

// MatchScoring — конфигурируемые веса алгоритма мэтчинга (ТЗ §8.15, доп. 1.1).
// Match Score = TaskFitWeight*TaskFit + ReliabilityWeight*Reliability.
// TaskFit по доп. 1.1: навыки / стек / отрасль / похожие задачи / бюджет-сроки.
type MatchScoring struct {
	TaskFitWeight      float64
	ReliabilityWeight  float64
	NeutralReliability float64
	RepeatCollabBonus  float64

	FitSkillsWeight          float64
	FitStackWeight           float64
	FitIndustryWeight        float64
	FitSimilarProjectsWeight float64
	FitBudgetTimelineWeight  float64
	TrustHistoryWeight       float64
}

func DefaultMatchScoring() MatchScoring {
	return MatchScoring{
		TaskFitWeight:      0.70,
		ReliabilityWeight:  0.30,
		NeutralReliability: 50.0,
		RepeatCollabBonus:  15.0,

		FitSkillsWeight:          30,
		FitStackWeight:           20,
		FitIndustryWeight:        15,
		FitSimilarProjectsWeight: 20,
		FitBudgetTimelineWeight:  15,
		TrustHistoryWeight:       5,
	}
}

const matchMaxReliabilityScore = 100.0

// Бонус к надёжности для исполнителей, прошедших верификацию платформы.
const matchVerifiedReliabilityBonus = 5.0

func resolveMatchScoring(scoring []MatchScoring) MatchScoring {
	if len(scoring) == 0 {
		return DefaultMatchScoring()
	}
	sc := scoring[0]
	defaults := DefaultMatchScoring()
	if sc.TaskFitWeight+sc.ReliabilityWeight <= 0 {
		sc.TaskFitWeight, sc.ReliabilityWeight = defaults.TaskFitWeight, defaults.ReliabilityWeight
	}
	if sc.NeutralReliability <= 0 {
		sc.NeutralReliability = defaults.NeutralReliability
	}
	if sc.FitSkillsWeight+sc.FitStackWeight+sc.FitIndustryWeight+
		sc.FitSimilarProjectsWeight+sc.FitBudgetTimelineWeight <= 0 {
		sc.FitSkillsWeight = defaults.FitSkillsWeight
		sc.FitStackWeight = defaults.FitStackWeight
		sc.FitIndustryWeight = defaults.FitIndustryWeight
		sc.FitSimilarProjectsWeight = defaults.FitSimilarProjectsWeight
		sc.FitBudgetTimelineWeight = defaults.FitBudgetTimelineWeight
	}
	if sc.TrustHistoryWeight <= 0 {
		sc.TrustHistoryWeight = defaults.TrustHistoryWeight
	}
	return sc
}

type MatchingService struct {
	tasks         *repository.TaskRepository
	matches       *repository.MatchingRepository
	evidence      *repository.ExecutorEvidenceRepository
	users         *repository.UserRepository
	executors     *repository.ExecutorRepository
	trust         *TrustService
	notifications *NotificationService
	ai            *aiclient.Client
	aiUsage       *repository.AIUsageRepository
	scoring       MatchScoring
	pricing       AIUsagePricing
}

type rankedMatchCandidate struct {
	candidate model.MatchCandidate
	score     float64
	coverage  float64
	details   model.MatchDetails
}

func NewMatchingService(
	tasks *repository.TaskRepository,
	matches *repository.MatchingRepository,
	evidence *repository.ExecutorEvidenceRepository,
	users *repository.UserRepository,
	executors *repository.ExecutorRepository,
	trust *TrustService,
	notifications *NotificationService,
	ai *aiclient.Client,
	aiUsage *repository.AIUsageRepository,
	scoring MatchScoring,
	pricing AIUsagePricing,
) *MatchingService {
	return &MatchingService{
		tasks: tasks, matches: matches, evidence: evidence, users: users, executors: executors, trust: trust,
		notifications: notifications, ai: ai, aiUsage: aiUsage, scoring: scoring, pricing: pricing,
	}
}

// ExplainMatch returns an AI-generated explanation of why a match was recommended.
// Available to the task owner (customer) and the invited executor.
func (s *MatchingService) ExplainMatch(ctx context.Context, userID, matchID string) (map[string]any, error) {
	taskID, _, customerID, err := s.matches.MatchContext(ctx, matchID)
	if err != nil {
		return nil, err
	}
	matches, err := s.matches.ListForTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	var match *model.Match
	for _, candidate := range matches {
		if candidate.ID == matchID {
			match = candidate
			break
		}
	}
	if match == nil {
		return nil, repository.ErrMatchNotFound
	}
	if userID != customerID && match.Executor.UserID != userID {
		return nil, repository.ErrTaskForbidden
	}
	task, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if s.ai == nil {
		return nil, errors.New("AI service is not configured")
	}
	var details model.MatchDetails
	_ = json.Unmarshal(match.Details, &details)

	var builder strings.Builder
	fmt.Fprintf(&builder, "Задача заказчика: «%s»\nКатегория: %s, отрасль: %s\nОписание: %s\nОбязательные навыки: %s\nТехнологии: %s\nБюджет: %s–%s %s\n\n",
		task.Title, task.Category, task.Industry, truncate(task.Description, 800),
		strings.Join(task.RequiredSkills, ", "), strings.Join(task.Technologies, ", "),
		formatOptional(task.BudgetMin), formatOptional(task.BudgetMax), task.Currency)
	fmt.Fprintf(&builder, "Рекомендация: Match Score %.0f/100, покрытие данных %.0f%%\n", match.MatchScore, match.ScoreCoverage)
	if details.TaskFit != nil {
		fmt.Fprintf(&builder, "Task Fit: %.0f/100 (покрытие %.0f%%)\n", *details.TaskFit, details.TaskFitCoverage)
	}
	if details.Reliability != nil {
		fmt.Fprintf(&builder, "Надёжность (Reliability): %.0f/100, статус: %s\n", *details.Reliability, details.ReliabilityStatus)
	}
	if details.RepeatCollaboration {
		builder.WriteString("Заказчик ранее успешно завершил пилот с этим исполнителем.\n")
	}
	if skills := details.Criteria["skills"]; len(skills.Evidence) > 0 {
		fmt.Fprintf(&builder, "Проверка обязательных навыков: %s\n", strings.Join(skills.Evidence, ", "))
	}
	if len(details.Explanation) > 0 {
		builder.WriteString("Факторы совпадения:\n")
		for _, item := range details.Explanation {
			fmt.Fprintf(&builder, "- %s\n", item)
		}
	}
	if len(details.Limitations) > 0 {
		builder.WriteString("Ограничения оценки:\n")
		for _, item := range details.Limitations {
			fmt.Fprintf(&builder, "- %s\n", item)
		}
	}
	fmt.Fprintf(&builder, "\nПрофиль исполнителя: %s, специализация: %s, опыт: %d лет, ставка: %s/час, юр. статус: %s (%s), подтверждённых пилотов: %d",
		match.Executor.Headline, match.Executor.Specialization, match.Executor.ExperienceYears,
		formatOptional(match.Executor.HourlyRate), match.Executor.LegalForm, match.Executor.LegalVerificationStatus,
		match.Executor.ConfirmedPilotCount)
	if match.Executor.Level == "junior" {
		builder.WriteString(", уровень: начинающий специалист")
		if match.Executor.MentorName != "" {
			fmt.Fprintf(&builder, ", наставник: %s", match.Executor.MentorName)
		}
	}
	builder.WriteString("\n")

	resp, err := s.ai.MatchExplain(ctx, aiclient.MatchExplainRequest{Context: builder.String()})
	if err != nil {
		return nil, err
	}
	if s.aiUsage != nil {
		provider := resp.Source
		if provider == "" {
			provider = "unknown"
		}
		entry := &model.AIUsageLog{
			UserID:      &userID,
			ServiceType: "match_explain",
			Provider:    provider,
			Model:       "",
			Calls:       1,
			Status:      "ok",
		}
		if resp.Demo || provider == "mock" || provider == "demo" {
			entry.Status = "demo"
		}
		if resp.Usage != nil {
			entry.Calls = resp.Usage.Calls
			if entry.Calls <= 0 {
				entry.Calls = 1
			}
			entry.Model = resp.Usage.Model
			entry.InputTokens = resp.Usage.PromptTokens
			entry.OutputTokens = resp.Usage.CompletionTokens
			entry.TotalTokens = resp.Usage.TotalTokens
			if provider == "gigachat" {
				entry.EstimatedCost = s.pricing.Estimate(resp.Usage.PromptTokens, resp.Usage.CompletionTokens)
			}
			entry.CostCurrency = "RUB"
			latency := int(resp.Usage.LatencyMs + 0.5)
			entry.LatencyMs = &latency
		}
		_ = s.aiUsage.Insert(ctx, entry)
	}
	if resp.Demo || resp.Source == "mock" {
		resp.Explanation = localMatchExplanation(details)
	}
	return map[string]any{
		"explanation": resp.Explanation,
		"source":      resp.Source,
		"demo":        resp.Demo,
	}, nil
}

func localMatchExplanation(details model.MatchDetails) string {
	lines := []string{}
	if skill := details.Criteria["skills"]; len(skill.Evidence) > 0 {
		lines = append(lines, "По требованиям задачи — "+strings.Join(skill.Evidence, ", ")+".")
	}
	if len(details.MissingSkills) > 0 {
		lines = append(lines, "Запросите примеры работ по навыкам "+strings.Join(details.MissingSkills, ", ")+".")
	} else if len(lines) > 0 {
		lines = append(lines, "Проверьте опыт на похожей задаче перед выбором.")
	} else {
		lines = append(lines, "В оценке нет разбивки по навыкам. Уточните опыт специалиста.")
	}
	if details.RepeatCollaboration {
		lines = append(lines, "Вы уже успешно завершали совместный пилот.")
	}
	if details.ReliabilityStatus == "insufficient_data" {
		lines = append(lines, "Для оценки надёжности пока мало данных.")
	}
	return strings.Join(lines, " ")
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}

func formatOptional[T ~float64](v *T) string {
	if v == nil {
		return "не указано"
	}
	return fmt.Sprintf("%.0f", float64(*v))
}

func (s *MatchingService) MatchTask(ctx context.Context, userID, taskID string) (*model.MatchingResponse, error) {
	task, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if err := s.ensureCustomer(ctx, userID); err != nil {
		return nil, err
	}
	if task.CustomerID != userID {
		return nil, repository.ErrTaskForbidden
	}
	if task.Status != model.TaskStatusPublished {
		return nil, repository.ErrTaskState
	}
	if len(task.RequiredSkills) == 0 {
		return nil, fmt.Errorf("%w: task must define required_skills", ErrMatchingInvalid)
	}

	catalog, err := s.evidence.ListSkills(ctx)
	if err != nil {
		return nil, err
	}
	knownSkills := make(map[string]struct{}, len(catalog))
	for _, skill := range catalog {
		knownSkills[canonicalSkill(skill.Name)] = struct{}{}
	}
	unsupported := make([]string, 0)
	for _, required := range task.RequiredSkills {
		if _, ok := knownSkills[canonicalSkill(required)]; !ok {
			unsupported = append(unsupported, required)
		}
	}
	if len(unsupported) > 0 {
		return &model.MatchingResponse{
			TaskID: task.ID, TaskStatus: task.Status, Matches: []*model.Match{},
			Message:           "Некоторые обязательные навыки отсутствуют в каталоге; обновите задачу или каталог.",
			UnsupportedSkills: unsupported, Retryable: true,
		}, nil
	}

	candidates, err := s.matches.ListCandidates(ctx, taskID)
	if err != nil {
		return nil, err
	}
	userIDs := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		userIDs = append(userIDs, candidate.UserID)
	}
	trustScores, err := s.trust.GetScoresByUserIDs(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	for i := range candidates {
		trustScore := trustScores[candidates[i].UserID]
		candidates[i].TrustRating = &trustScore
		candidates[i].TrustScore = trustScore.Score
	}
	repeatCollaborators, err := s.matches.AcceptedPilotExecutorIDs(ctx, task.CustomerID)
	if err != nil {
		return nil, err
	}
	ranked := rankCandidates(task, candidates, repeatCollaborators, s.scoring)
	if len(ranked) == 0 {
		return &model.MatchingResponse{
			TaskID: task.ID, TaskStatus: task.Status, Matches: []*model.Match{},
			Message:   "Подходящих исполнителей не найдено: проверьте обязательные навыки, сведения профилей и подтверждённый юридический статус.",
			Retryable: true,
		}, nil
	}

	toSave := make([]*model.Match, 0, len(ranked))
	for _, item := range ranked {
		details, err := json.Marshal(item.details)
		if err != nil {
			return nil, fmt.Errorf("encode match details: %w", err)
		}
		toSave = append(toSave, &model.Match{
			TaskID: task.ID, ExecutorID: item.candidate.ProfileID,
			MatchScore: item.score, ScoreCoverage: item.coverage, Details: details,
		})
	}
	if err := s.matches.SaveMatches(ctx, task.ID, userID, toSave); err != nil {
		return nil, err
	}
	for _, item := range ranked {
		s.notifications.NotifyBestEffort(ctx, item.candidate.UserID, "invitation",
			"Новое приглашение на проект",
			fmt.Sprintf("Вас пригласили на задачу «%s» — откройте карточку и ответьте.", task.Title),
			"/opportunity/"+task.ID)
	}

	results, err := s.matches.ListForTask(ctx, task.ID)
	if err != nil {
		return nil, err
	}
	if err := s.attachTrustScoresToMatches(ctx, results); err != nil {
		return nil, err
	}
	return &model.MatchingResponse{
		TaskID: task.ID, TaskStatus: model.TaskStatusMatching, Matches: results,
		Message: "Созданы приглашения для наиболее релевантных исполнителей.",
	}, nil
}

func (s *MatchingService) RespondToInvitation(ctx context.Context, userID, matchID, decision string) error {
	if err := s.ensureExecutor(ctx, userID); err != nil {
		return err
	}
	if decision != "accept" && decision != "decline" {
		return fmt.Errorf("%w: decision must be accept or decline", ErrMatchingInvalid)
	}
	if err := s.matches.RespondToInvitation(ctx, userID, matchID, decision); err != nil {
		return err
	}
	if taskID, taskTitle, customerID, err := s.matches.MatchContext(ctx, matchID); err == nil {
		verb := "отклонил"
		if decision == "accept" {
			verb = "принял"
		}
		s.notifications.NotifyBestEffort(ctx, customerID, "invitation_response",
			"Ответ на приглашение",
			fmt.Sprintf("Исполнитель %s приглашение на задачу «%s».", verb, taskTitle),
			"/request/"+taskID)
	}
	return nil
}

// ApplyToTask — самостоятельный отклик исполнителя на опубликованную задачу.
// Отклик сразу считается согласием участвовать (match ACCEPTED), задача
// переходит в IN_REVIEW, заказчик получает уведомление.
func (s *MatchingService) ApplyToTask(ctx context.Context, userID, taskID string) (*model.Match, error) {
	if err := s.ensureExecutor(ctx, userID); err != nil {
		return nil, err
	}
	profile, err := s.executors.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	task, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	switch task.Status {
	case model.TaskStatusPublished, model.TaskStatusMatching, model.TaskStatusInReview:
	default:
		return nil, repository.ErrTaskState
	}
	candidates, err := s.matches.ListCandidates(ctx, taskID)
	if err != nil {
		return nil, err
	}
	var candidate *model.MatchCandidate
	for i := range candidates {
		if candidates[i].UserID == userID {
			candidate = &candidates[i]
			break
		}
	}
	if candidate == nil {
		return nil, fmt.Errorf("%w: executor is not eligible or has already responded", repository.ErrMatchState)
	}
	trustScores, err := s.trust.GetScoresByUserIDs(ctx, []string{userID})
	if err != nil {
		return nil, err
	}
	trustScore := trustScores[userID]
	candidate.TrustRating = &trustScore
	candidate.TrustScore = trustScore.Score
	repeatCollaborators, err := s.matches.AcceptedPilotExecutorIDs(ctx, task.CustomerID)
	if err != nil {
		return nil, err
	}
	score, coverage, details := scoreCandidate(task, *candidate, repeatCollaborators[profile.ID], s.scoring)
	detailsJSON, err := json.Marshal(details)
	if err != nil {
		return nil, fmt.Errorf("encode match details: %w", err)
	}
	if err := s.matches.ApplyToTask(ctx, taskID, profile.ID, &model.Match{
		TaskID: task.ID, ExecutorID: profile.ID,
		MatchScore: score, ScoreCoverage: coverage, Details: detailsJSON,
	}); err != nil {
		return nil, err
	}
	name := candidate.Specialization
	if name == "" {
		name = "Исполнитель"
	}
	s.notifications.NotifyBestEffort(ctx, task.CustomerID, "invitation_response",
		"Новый отклик на задачу",
		fmt.Sprintf("%s откликнулся на задачу «%s» — откройте карточку и выберите специалиста.", name, task.Title),
		"/request/"+task.ID)

	matches, err := s.matches.ListForTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	for _, match := range matches {
		if match.ExecutorID == profile.ID {
			return match, nil
		}
	}
	return nil, repository.ErrMatchNotFound
}

func (s *MatchingService) AssignExecutor(ctx context.Context, userID, taskID, matchID string, revision int) (*model.Task, error) {
	if err := s.ensureCustomer(ctx, userID); err != nil {
		return nil, err
	}
	if strings.TrimSpace(matchID) == "" {
		return nil, fmt.Errorf("%w: match_id is required", ErrMatchingInvalid)
	}
	if err := s.matches.AssignExecutor(ctx, taskID, userID, matchID, revision); err != nil {
		return nil, err
	}
	return s.tasks.GetByID(ctx, taskID)
}

func (s *MatchingService) ListTaskMatches(ctx context.Context, userID, taskID string) ([]*model.Match, error) {
	task, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if err := s.ensureCustomer(ctx, userID); err != nil {
		return nil, err
	}
	if task.CustomerID != userID {
		return nil, repository.ErrTaskForbidden
	}
	matches, err := s.matches.ListForTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if err := s.attachTrustScoresToMatches(ctx, matches); err != nil {
		return nil, err
	}
	return matches, nil
}

func (s *MatchingService) ListMyInvitations(ctx context.Context, userID string) ([]*model.MatchInvitation, error) {
	if err := s.ensureExecutor(ctx, userID); err != nil {
		return nil, err
	}
	invitations, err := s.matches.ListForExecutor(ctx, userID)
	if err != nil {
		return nil, err
	}
	matches := make([]*model.Match, 0, len(invitations))
	for _, invitation := range invitations {
		matches = append(matches, &invitation.Match)
	}
	if err := s.attachTrustScoresToMatches(ctx, matches); err != nil {
		return nil, err
	}
	return invitations, nil
}

func (s *MatchingService) attachTrustScoresToMatches(ctx context.Context, matches []*model.Match) error {
	userIDs := make([]string, 0, len(matches))
	for _, match := range matches {
		userIDs = append(userIDs, match.Executor.UserID)
	}
	scores, err := s.trust.GetScoresByUserIDs(ctx, userIDs)
	if err != nil {
		return err
	}
	for _, match := range matches {
		score := scores[match.Executor.UserID]
		match.Executor.TrustRating = &score
		match.Executor.TrustScore = score.Score
	}
	return nil
}

func (s *MatchingService) ensureCustomer(ctx context.Context, userID string) error {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if user.Role != model.RoleCustomer || (user.Status != model.StatusActive && user.Status != model.StatusDemo) {
		return ErrMatchingForbidden
	}
	return nil
}

func (s *MatchingService) ensureExecutor(ctx context.Context, userID string) error {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if user.Role != model.RoleExecutor || (user.Status != model.StatusActive && user.Status != model.StatusDemo) {
		return ErrMatchingForbidden
	}
	_, err = s.executors.GetByUserID(ctx, userID)
	return err
}

func candidateEligible(task *model.Task, candidate model.MatchCandidate) bool {
	if isKnownUnavailable(candidate.Availability) {
		return false
	}
	if len(task.RequiredLegalForms) > 0 {
		if !containsCanonical(task.RequiredLegalForms, candidate.LegalForm) ||
			!strings.EqualFold(candidate.LegalVerificationStatus, "verified") {
			return false
		}
	}
	candidateSkills := make(map[string]struct{}, len(candidate.Skills))
	for _, skill := range candidate.Skills {
		candidateSkills[canonicalSkill(skill.Name)] = struct{}{}
	}
	for _, required := range task.RequiredSkills {
		if _, ok := candidateSkills[canonicalSkill(required)]; !ok {
			return false
		}
	}
	return true
}

func rankCandidates(task *model.Task, candidates []model.MatchCandidate, repeatCollaborators map[string]bool, scoring ...MatchScoring) []rankedMatchCandidate {
	sc := resolveMatchScoring(scoring)
	ranked := make([]rankedMatchCandidate, 0)
	for _, candidate := range candidates {
		if !candidateEligible(task, candidate) {
			continue
		}
		score, coverage, details := scoreCandidate(task, candidate, repeatCollaborators[candidate.ProfileID], sc)
		ranked = append(ranked, rankedMatchCandidate{
			candidate: candidate, score: score, coverage: coverage, details: details,
		})
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].score != ranked[j].score {
			return ranked[i].score > ranked[j].score
		}
		if ranked[i].coverage != ranked[j].coverage {
			return ranked[i].coverage > ranked[j].coverage
		}
		if ranked[i].details.VerifiedRequiredSkills != ranked[j].details.VerifiedRequiredSkills {
			return ranked[i].details.VerifiedRequiredSkills > ranked[j].details.VerifiedRequiredSkills
		}
		return ranked[i].candidate.ProfileID < ranked[j].candidate.ProfileID
	})
	if len(ranked) > 3 {
		ranked = ranked[:3]
	}
	return ranked
}

func scoreCandidate(task *model.Task, candidate model.MatchCandidate, repeatCollaboration bool, scoring ...MatchScoring) (float64, float64, model.MatchDetails) {
	sc := resolveMatchScoring(scoring)
	criteria := map[string]model.MatchCriterion{}
	fitScore := 0.0
	fitCoverage := 0.0
	add := func(name string, weight float64, value *float64, status string, evidence ...string) {
		criteria[name] = model.MatchCriterion{Weight: weight, Score: value, Status: status, Evidence: evidence}
	}
	addFit := func(name string, weight float64, value *float64, status string, evidence ...string) {
		add(name, weight, value, status, evidence...)
		if value != nil {
			fitScore += weight * (*value / 100)
			fitCoverage += weight
		}
	}

	skillEvidence := make([]string, 0, len(task.RequiredSkills))
	unverifiedSkills, verifiedSkills := 0, 0
	var missingSkills []string
	candidateSkills := make(map[string]model.ExecutorSkillEvidence, len(candidate.Skills))
	for _, skill := range candidate.Skills {
		key := canonicalSkill(skill.Name)
		if !candidateSkills[key].Verified {
			candidateSkills[key] = skill
		}
	}
	for _, required := range task.RequiredSkills {
		claim, present := candidateSkills[canonicalSkill(required)]
		label := required
		if !present {
			label += " (нет в профиле)"
			missingSkills = append(missingSkills, required)
		} else if claim.Verified {
			verifiedSkills++
			label += " (подтверждено)"
		} else {
			label += " (заявлено, не подтверждено)"
			unverifiedSkills++
		}
		skillEvidence = append(skillEvidence, label)
	}
	// Direct applications can lack mandatory skills. Invitations already pass candidateEligible.
	if n := len(task.RequiredSkills); n > 0 {
		skillScore := 100 * float64(n-len(missingSkills)) / float64(n)
		addFit("skills", sc.FitSkillsWeight, &skillScore, "scored", skillEvidence...)
	} else {
		addFit("skills", sc.FitSkillsWeight, nil, "not_applicable")
	}

	technologyScore, technologyEvidence, technologyStatus := technologyFit(task, candidate)
	addFit("technology_stack", sc.FitStackWeight, technologyScore, technologyStatus, technologyEvidence...)

	industryScore, industryEvidence, industryStatus := industryFit(task, candidate)
	addFit("industry_experience", sc.FitIndustryWeight, industryScore, industryStatus, industryEvidence...)

	similarScore, similarEvidence, similarStatus := similarProjectFit(task, candidate)
	addFit("similar_verified_projects", sc.FitSimilarProjectsWeight, similarScore, similarStatus, similarEvidence...)

	trustStatus, trustEvidence := "insufficient_data", []string{"Для расчёта Trust Score недостаточно подтверждённых данных."}
	var trustScore *float64
	if candidate.TrustRating != nil {
		trustScore = candidate.TrustRating.Score
		if trustScore != nil {
			trustStatus = "scored"
			trustEvidence = []string{
				fmt.Sprintf("Trust Score: %.2f/100; статус: %s; покрытие данных: %.0f%%.",
					*trustScore, candidate.TrustRating.Status, candidate.TrustRating.DataCoverage),
			}
		} else {
			trustEvidence = []string{
				fmt.Sprintf("Trust Score не рассчитан; статус: %s; покрытие данных: %.0f%%.",
					candidate.TrustRating.Status, candidate.TrustRating.DataCoverage),
			}
		}
	}
	add("trust_history", sc.TrustHistoryWeight, trustScore, trustStatus, trustEvidence...)
	budgetScore, budgetEvidence, budgetStatus := budgetTimelineFit(task, candidate)
	addFit("budget_and_timeline", sc.FitBudgetTimelineWeight, budgetScore, budgetStatus, budgetEvidence...)

	var taskFit *float64
	if fitCoverage > 0 {
		value := fitScore / fitCoverage * 100
		taskFit = &value
	}

	reliability := sc.NeutralReliability
	reliabilityStatus := "insufficient_data"
	reliabilityEvidence := []string{
		fmt.Sprintf("Подтверждённой истории нет — применён нейтральный коэффициент надёжности %.0f/100.", sc.NeutralReliability),
	}
	if trustScore != nil {
		reliability = *trustScore
		reliabilityStatus = "scored"
		reliabilityEvidence = []string{
			fmt.Sprintf("Trust Score: %.2f/100; статус: %s; покрытие данных: %.0f%%.",
				*trustScore, candidate.TrustRating.Status, candidate.TrustRating.DataCoverage),
		}
	}
	if repeatCollaboration {
		reliability = math.Min(matchMaxReliabilityScore, reliability+sc.RepeatCollabBonus)
		reliabilityEvidence = append(reliabilityEvidence,
			fmt.Sprintf("Заказчик уже завершил с исполнителем подтверждённый пилот — бонус +%.0f к надёжности.", sc.RepeatCollabBonus))
	}
	if strings.EqualFold(candidate.LegalVerificationStatus, "verified") {
		reliability = math.Min(matchMaxReliabilityScore, reliability+matchVerifiedReliabilityBonus)
		reliabilityEvidence = append(reliabilityEvidence,
			fmt.Sprintf("Исполнитель прошёл верификацию платформы — бонус +%.0f к надёжности.", matchVerifiedReliabilityBonus))
	}

	matchScore := 0.0
	if taskFit != nil {
		matchScore = sc.TaskFitWeight*(*taskFit) + sc.ReliabilityWeight*reliability
	} else {
		matchScore = sc.ReliabilityWeight * reliability
	}

	limitations := []string{
		"Заявленные навыки и проекты не считаются подтверждённой компетенцией без отдельной проверки.",
	}
	if budgetStatus != "scored" && budgetStatus != "not_applicable" {
		limitations = append(limitations, "Бюджет и сроки оценены приблизительно: точная смета трудозатрат недоступна.")
	}
	if trustScore == nil {
		limitations = append(limitations, "Trust Score не рассчитан: надёжность оценена нейтрально и не подтверждает исполнителя.")
	}
	if unverifiedSkills > 0 {
		limitations = append(limitations, "Часть обязательных навыков указана исполнителем и не подтверждена.")
	}
	if candidate.LegalForm != "" && !strings.EqualFold(candidate.LegalVerificationStatus, "verified") {
		limitations = append(limitations, "Юридическая форма указана исполнителем и не подтверждена платформой.")
	}
	verifiedProjects := countVerifiedProjects(candidate.Projects)
	explanation := []string{}
	if len(missingSkills) > 0 {
		explanation = append(explanation, "В профиле не указаны обязательные навыки — "+strings.Join(missingSkills, ", ")+".")
	} else if len(task.RequiredSkills) > 0 {
		explanation = append(explanation, "В профиле указаны все обязательные навыки.")
	}
	if technologyScore != nil {
		explanation = append(explanation, "Технологический стек сопоставлен по заявленным навыкам и портфолио.")
	}
	if verifiedProjects > 0 {
		explanation = append(explanation, fmt.Sprintf("В портфолио найдено %d подтверждённых проектов.", verifiedProjects))
	}
	if repeatCollaboration {
		explanation = append(explanation, "Заказчик ранее успешно завершил пилот с этим исполнителем.")
	}
	if candidate.Level == "junior" {
		if candidate.MentorID != nil {
			explanation = append(explanation, fmt.Sprintf("Начинающий специалист; в пилоте предусмотрен наставник: %s.", candidate.MentorName))
		} else {
			explanation = append(explanation, "Начинающий специалист; наставник не назначен.")
		}
		limitations = append(limitations, "Начинающий специалист: результаты пилота требуют усиленного контроля качества.")
	}
	if strings.EqualFold(candidate.LegalVerificationStatus, "verified") {
		explanation = append(explanation, "Исполнитель прошёл верификацию платформы.")
	}
	if trustScore != nil {
		explanation = append(explanation, fmt.Sprintf("Trust Score учитывается в оценке надёжности: %.2f/100.", *trustScore))
	}
	return round2(matchScore), round2(fitCoverage), model.MatchDetails{
		Criteria: criteria, Explanation: explanation, Limitations: limitations,
		VerifiedRequiredSkills: verifiedSkills, MissingSkills: missingSkills,
		ScoringModel: "match-score-v5; task-fit-1.2 (skills/stack/industry/similar-projects/budget-timeline, weights configurable) + reliability (Trust Score, neutral without data, repeat bonus); weights configurable",
		TaskFit:      taskFit, TaskFitCoverage: fitCoverage,
		Reliability: &reliability, ReliabilityStatus: reliabilityStatus,
		RepeatCollaboration: repeatCollaboration,
	}
}

func technologyFit(task *model.Task, candidate model.MatchCandidate) (*float64, []string, string) {
	if len(task.Technologies) == 0 {
		return nil, []string{"Задача не указала обязательные технологии."}, "not_applicable"
	}
	known := make(map[string][]string)
	for _, skill := range candidate.Skills {
		evidence := "заявленный навык"
		if skill.Verified {
			evidence = "подтверждённый навык"
		}
		known[canonicalSkill(skill.Name)] = append(known[canonicalSkill(skill.Name)], evidence)
	}
	for _, project := range candidate.Projects {
		for _, technology := range project.Technologies {
			evidence := "неподтверждённое портфолио"
			if strings.EqualFold(project.VerificationStatus, "verified") {
				evidence = "подтверждённое портфолио"
			}
			key := canonicalSkill(technology)
			known[key] = append(known[key], evidence)
		}
	}
	if len(known) == 0 {
		return nil, []string{"В профиле нет данных о стеке."}, "insufficient_data"
	}
	matched := 0
	evidence := make([]string, 0, len(task.Technologies))
	for _, required := range task.Technologies {
		if sources, ok := known[canonicalSkill(required)]; ok {
			matched++
			evidence = append(evidence, "Совпадает: "+required+" ("+strings.Join(sources, ", ")+")")
		} else {
			evidence = append(evidence, "Не найдено в профиле: "+required)
		}
	}
	value := float64(matched) / float64(len(task.Technologies)) * 100
	return &value, evidence, "scored"
}

func industryFit(task *model.Task, candidate model.MatchCandidate) (*float64, []string, string) {
	if strings.TrimSpace(task.Industry) == "" {
		return nil, []string{"Отрасль для задачи не указана."}, "not_applicable"
	}
	known := 0
	matched := false
	for _, project := range candidate.Projects {
		if !strings.EqualFold(project.VerificationStatus, "verified") || strings.TrimSpace(project.Industry) == "" {
			continue
		}
		known++
		if canonicalLabel(project.Industry) == canonicalLabel(task.Industry) {
			matched = true
		}
	}
	if known == 0 {
		return nil, []string{"В портфолио не указана отрасль проектов."}, "insufficient_data"
	}
	value := 0.0
	evidence := []string{"Подтверждённое соответствие отрасли не найдено."}
	if matched {
		value = 100
		evidence = []string{"Отрасль совпадает с отраслью проекта."}
	}
	return &value, evidence, "scored"
}

func similarProjectFit(task *model.Task, candidate model.MatchCandidate) (*float64, []string, string) {
	if strings.TrimSpace(task.Industry) == "" && len(task.Technologies) == 0 {
		return nil, []string{"Для оценки похожих проектов не заданы отрасль или технологии."}, "not_applicable"
	}
	if len(candidate.Projects) == 0 {
		return nil, []string{"Проекты в портфолио не указаны."}, "insufficient_data"
	}
	best := -1.0
	for _, project := range candidate.Projects {
		if !strings.EqualFold(project.VerificationStatus, "verified") {
			continue
		}
		value := 0.0
		dimensions := 0
		if strings.TrimSpace(task.Industry) != "" && strings.TrimSpace(project.Industry) != "" {
			dimensions++
			if canonicalLabel(task.Industry) == canonicalLabel(project.Industry) {
				value += 100
			}
		}
		if len(task.Technologies) > 0 && len(project.Technologies) > 0 {
			dimensions++
			projectTech := make(map[string]struct{}, len(project.Technologies))
			for _, technology := range project.Technologies {
				projectTech[canonicalSkill(technology)] = struct{}{}
			}
			matched := 0
			for _, technology := range task.Technologies {
				if _, ok := projectTech[canonicalSkill(technology)]; ok {
					matched++
				}
			}
			value += float64(matched) / float64(len(task.Technologies)) * 100
		}
		if dimensions > 0 {
			value /= float64(dimensions)
			if value > best {
				best = value
			}
		}
	}
	if best < 0 {
		return nil, []string{"В портфолио недостаточно отраслевых или технологических данных."}, "insufficient_data"
	}
	return &best, []string{fmt.Sprintf("Максимальное совпадение атрибутов портфолио: %.0f%%.", best)}, "scored"
}

// complexityHours — оценка трудозатрат в часах по сложности задачи (доп. 1.1:
// бюджет и сроки сравниваются через детерминированную смету, а не «на глаз»).
var complexityHours = map[string]float64{
	"low":    40,
	"medium": 100,
	"high":   200,
}

const budgetTimelineHoursPerDay = 8.0

// budgetTimelineFit оценивает соответствие бюджета и срока задачи возможностям
// исполнителя: смета = почасовая ставка × оценка трудозатрат по сложности.
// Без ставки, бюджета или срока критерий уходит в insufficient_data.
func budgetTimelineFit(task *model.Task, candidate model.MatchCandidate) (*float64, []string, string) {
	hours := complexityHours[strings.ToLower(strings.TrimSpace(string(task.Complexity)))]
	if hours <= 0 {
		hours = complexityHours["medium"]
	}

	var scores []float64
	var evidence []string

	if candidate.HourlyRate != nil && (task.BudgetMin != nil || task.BudgetMax != nil) {
		estimatedCost := *candidate.HourlyRate * hours
		budgetScore := scoreBudgetFit(estimatedCost, task.BudgetMin, task.BudgetMax)
		scores = append(scores, budgetScore)
		evidence = append(evidence, fmt.Sprintf(
			"Оценка стоимости %.0f %s (ставка %.0f/ч × ~%.0f ч) против бюджета задачи: %.0f/100.",
			estimatedCost, task.Currency, *candidate.HourlyRate, hours, budgetScore))
	}

	if task.Deadline != nil {
		requiredDays := hours / budgetTimelineHoursPerDay
		availableDays := time.Until(*task.Deadline).Hours() / 24
		var timelineScore float64
		switch {
		case availableDays <= 0:
			timelineScore = 0
			evidence = append(evidence, "Срок задачи уже наступил.")
		default:
			ratio := availableDays / requiredDays
			switch {
			case ratio >= 2:
				timelineScore = 100
			case ratio >= 1:
				timelineScore = 85
			case ratio >= 0.75:
				timelineScore = 60
			case ratio >= 0.5:
				timelineScore = 30
			default:
				timelineScore = 10
			}
			evidence = append(evidence, fmt.Sprintf(
				"До дедлайна %.0f дн. при оценке ~%.0f дн. работы: %.0f/100.",
				availableDays, requiredDays, timelineScore))
		}
		scores = append(scores, timelineScore)
	}

	if len(scores) == 0 {
		return nil, []string{
			"Нет почасовой ставки, бюджета или срока для сопоставления.",
		}, "insufficient_data"
	}
	total := 0.0
	for _, score := range scores {
		total += score
	}
	value := total / float64(len(scores))
	return &value, evidence, "scored"
}

// scoreBudgetFit сравнивает смету с диапазоном бюджета задачи.
// Внутри диапазона — 100; отклонение до 25% — 80; до 50% — 60; больше — 20.
func scoreBudgetFit(cost float64, minBudget, maxBudget *float64) float64 {
	under := minBudget != nil && cost < *minBudget
	over := maxBudget != nil && cost > *maxBudget
	if !under && !over {
		return 100
	}
	bound := cost
	if over && maxBudget != nil {
		bound = *maxBudget
	} else if under && minBudget != nil {
		bound = *minBudget
	}
	if bound <= 0 {
		return 20
	}
	deviation := math.Abs(cost-bound) / bound
	switch {
	case deviation <= 0.25:
		return 80
	case deviation <= 0.5:
		return 60
	default:
		return 20
	}
}

func countVerifiedProjects(projects []model.ProjectEvidence) int {
	count := 0
	for _, project := range projects {
		if strings.EqualFold(project.VerificationStatus, "verified") {
			count++
		}
	}
	return count
}

func containsCanonical(values []string, target string) bool {
	canonical := canonicalLabel(target)
	for _, value := range values {
		if canonicalLabel(value) == canonical {
			return true
		}
	}
	return false
}

func isKnownUnavailable(value string) bool {
	value = strings.NewReplacer("_", " ", "-", " ").Replace(value)
	switch canonicalLabel(value) {
	case "busy", "unavailable", "not available":
		return true
	default:
		return false
	}
}

func canonicalSkill(value string) string {
	key := canonicalLabel(value)
	switch key {
	case "postgres":
		return "postgresql"
	case "fast api":
		return "fastapi"
	case "vue", "vue.js":
		return "vue js"
	case "large language model", "large language models":
		return "llm"
	default:
		return key
	}
}

func canonicalLabel(value string) string {
	value = strings.NewReplacer("_", " ", "-", " ").Replace(value)
	return strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(value))), " ")
}

func round2(value float64) float64 {
	return math.Round(value*100) / 100
}

var ErrMatchChatInvalid = errors.New("match message is invalid")

// matchChatAccess проверяет, что userID — участник матча (заказчик задачи
// или исполнитель), и возвращает контекст для уведомлений.
func (s *MatchingService) matchChatAccess(ctx context.Context, userID, matchID string) (taskID, taskTitle, customerID, executorUserID, status string, err error) {
	taskID, taskTitle, customerID, executorUserID, status, err = s.matches.MatchChatContext(ctx, matchID)
	if err != nil {
		return
	}
	if userID != customerID && userID != executorUserID {
		err = repository.ErrMatchForbidden
	}
	return
}

func chatStatusAllowed(status string) bool {
	return status == string(model.MatchStatusAccepted) || status == string(model.MatchStatusSelected)
}

func (s *MatchingService) ListMatchMessages(ctx context.Context, userID, matchID string) ([]model.MatchMessage, error) {
	_, _, _, _, status, err := s.matchChatAccess(ctx, userID, matchID)
	if err != nil {
		return nil, err
	}
	if !chatStatusAllowed(status) {
		return nil, repository.ErrMatchState
	}
	return s.matches.ListMatchMessages(ctx, matchID)
}

func (s *MatchingService) SendMatchMessage(ctx context.Context, userID, matchID, content string) (model.MatchMessage, error) {
	content = strings.TrimSpace(content)
	if content == "" || len([]rune(content)) > 4000 {
		return model.MatchMessage{}, ErrMatchChatInvalid
	}
	taskID, taskTitle, customerID, executorUserID, status, err := s.matchChatAccess(ctx, userID, matchID)
	if err != nil {
		return model.MatchMessage{}, err
	}
	if !chatStatusAllowed(status) {
		return model.MatchMessage{}, repository.ErrMatchState
	}
	message, err := s.matches.AddMatchMessage(ctx, matchID, userID, content)
	if err != nil {
		return model.MatchMessage{}, err
	}
	// Уведомляем вторую сторону: заказчик видит карточку запроса,
	// исполнитель — карточку возможности.
	recipient, link := customerID, "/request/"+taskID
	if userID == customerID {
		recipient, link = executorUserID, "/opportunity/"+taskID
	}
	s.notifications.NotifyBestEffort(ctx, recipient, "match_message",
		"Новое сообщение",
		fmt.Sprintf("Вам написали в переписке по задаче «%s».", taskTitle),
		link)
	return message, nil
}

func validateOffer(in *model.Offer, task *model.Task, now time.Time) error {
	in.Scope = strings.TrimSpace(in.Scope)
	if in.Revision < 0 || in.Revision >= 2147483647 || len([]rune(in.Scope)) > 1500 || in.Scope == "" || len(in.Milestones) < 1 || len(in.Milestones) > 8 {
		return fmt.Errorf("%w: укажите результат работы и от 1 до 8 контрольных точек", ErrMatchingInvalid)
	}
	if validateAgreedPilotAmount(in.Amount, task) != nil || math.Round(in.Amount*100)/100 != in.Amount {
		return fmt.Errorf("%w: проверьте цену и границы бюджета", ErrMatchingInvalid)
	}
	if task.Deadline != nil && in.Deadline.After(*task.Deadline) {
		return fmt.Errorf("%w: срок предложения выходит за срок задачи", ErrMatchingInvalid)
	}
	previous := now
	for i := range in.Milestones {
		m := &in.Milestones[i]
		m.Title = strings.TrimSpace(m.Title)
		if m.Title == "" || len([]rune(m.Title)) > 140 || !m.Due.After(previous) || !m.Due.Before(in.Deadline) {
			return fmt.Errorf("%w: проверьте названия и порядок дат до финальной сдачи", ErrMatchingInvalid)
		}
		previous = m.Due
	}
	return nil
}

func (s *MatchingService) SaveOffer(ctx context.Context, userID, matchID string, offer model.Offer) (*model.Offer, error) {
	if err := s.ensureExecutor(ctx, userID); err != nil {
		return nil, err
	}
	taskID, title, owner, executor, status, err := s.matchChatAccess(ctx, userID, matchID)
	if err != nil {
		return nil, err
	}
	if userID != executor {
		return nil, repository.ErrMatchForbidden
	}
	if status != "ACCEPTED" {
		return nil, repository.ErrMatchState
	}
	task, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if err = validateOffer(&offer, task, time.Now()); err != nil {
		return nil, err
	}
	offer.Revision++
	if err = s.matches.SaveOffer(ctx, userID, matchID, offer); err != nil {
		return nil, err
	}
	s.notifications.NotifyBestEffort(ctx, owner, "invitation_response", "Предложение по пилоту",
		fmt.Sprintf("Исполнитель предложил условия по задаче «%s». Версия %d.", title, offer.Revision), "/request/"+taskID)
	return &offer, nil
}
