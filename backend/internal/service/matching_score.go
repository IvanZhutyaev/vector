package service

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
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

type rankedMatchCandidate struct {
	candidate model.MatchCandidate
	score     float64
	coverage  float64
	details   model.MatchDetails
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
