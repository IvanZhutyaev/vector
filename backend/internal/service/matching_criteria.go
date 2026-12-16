package service

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
)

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
