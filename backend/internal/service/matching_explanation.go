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
