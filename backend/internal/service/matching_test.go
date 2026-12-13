package service

import (
	"strings"
	"testing"
	"time"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
)

func TestCandidateEligibleRequiresEveryMandatorySkill(t *testing.T) {
	task := &model.Task{RequiredSkills: []string{"Python", "Go"}}
	candidate := model.MatchCandidate{Skills: []model.ExecutorSkillEvidence{{Name: "Python"}}}
	if candidateEligible(task, candidate) {
		t.Fatal("candidate missing a required skill was eligible")
	}

	candidate.Skills = append(candidate.Skills, model.ExecutorSkillEvidence{Name: "Go"})
	if !candidateEligible(task, candidate) {
		t.Fatal("candidate with all required declared skills was excluded")
	}
}

func TestCandidateEligibleRequiresVerifiedLegalFormWhenTaskRequiresIt(t *testing.T) {
	task := &model.Task{RequiredSkills: []string{"Go"}, RequiredLegalForms: []string{"company"}}
	candidate := model.MatchCandidate{
		Skills:                  []model.ExecutorSkillEvidence{{Name: "Go"}},
		LegalForm:               "company",
		LegalVerificationStatus: "unverified",
	}
	if candidateEligible(task, candidate) {
		t.Fatal("unverified legal form satisfied a task requirement")
	}

	candidate.LegalVerificationStatus = "verified"
	if !candidateEligible(task, candidate) {
		t.Fatal("verified matching legal form was rejected")
	}
}

func TestScoreCandidateExposesEvidenceGapsInsteadOfUsingUnverifiedProjects(t *testing.T) {
	task := &model.Task{
		RequiredSkills: []string{"Python"},
		Technologies:   []string{"Python"},
		Industry:       "finance",
	}
	candidate := model.MatchCandidate{
		Skills: []model.ExecutorSkillEvidence{{Name: "Python", Verified: false}},
		Projects: []model.ProjectEvidence{{
			Industry:           "finance",
			Technologies:       []string{"Python"},
			VerificationStatus: "unverified",
		}},
	}

	score, coverage, details := scoreCandidate(task, candidate, false)
	// TaskFit 1.1: scored только skills (30) + technology_stack (20);
	// fit = (30+20)/50*100 = 100; reliability = 50 neutral;
	// score = 0.7*100 + 0.3*50 = 85.
	if score != 85 || coverage != 50 {
		t.Fatalf("score/coverage = %.2f/%.2f, want 85/50", score, coverage)
	}
	if details.Criteria["industry_experience"].Score != nil {
		t.Fatal("unverified project was counted as verified industry experience")
	}
	if details.Criteria["trust_history"].Score != nil {
		t.Fatal("missing trust history received a numeric score")
	}
	if details.Criteria["budget_and_timeline"].Score != nil {
		t.Fatal("incomparable budget and hourly rate received a numeric score")
	}
	if len(details.Limitations) == 0 {
		t.Fatal("unverified evidence limitations were not disclosed")
	}
}

func TestConfirmedPilotCountDoesNotAffectMatchingScore(t *testing.T) {
	task := &model.Task{RequiredSkills: []string{"Python"}}
	candidate := model.MatchCandidate{Skills: []model.ExecutorSkillEvidence{{Name: "Python"}}}
	scoreWithoutHistory, coverageWithoutHistory, _ := scoreCandidate(task, candidate, false)
	candidate.ConfirmedPilotCount = 5
	scoreWithHistory, coverageWithHistory, _ := scoreCandidate(task, candidate, false)
	if scoreWithHistory != scoreWithoutHistory || coverageWithHistory != coverageWithoutHistory {
		t.Fatalf("confirmed-pilot count changed match score/coverage: %.2f/%.2f -> %.2f/%.2f",
			scoreWithoutHistory, coverageWithoutHistory, scoreWithHistory, coverageWithHistory)
	}
}

func TestTrustScoreAffectsMatchingOnlyWhenAvailable(t *testing.T) {
	task := &model.Task{RequiredSkills: []string{"Go"}, Technologies: []string{"Go"}}
	candidate := model.MatchCandidate{
		Skills: []model.ExecutorSkillEvidence{{Name: "Go"}},
	}
	withoutTrust, withoutTrustCoverage, _ := scoreCandidate(task, candidate, false)
	trustValue := 100.0
	candidate.TrustRating = &model.TrustScore{
		Score: &trustValue, Status: trustStatusPreliminary, DataCoverage: 55,
	}
	withTrust, withTrustCoverage, details := scoreCandidate(task, candidate, false)
	if withTrust <= withoutTrust || withTrustCoverage != withoutTrustCoverage {
		t.Fatalf("available Trust Score did not affect matching: %.2f/%.2f -> %.2f/%.2f",
			withoutTrust, withoutTrustCoverage, withTrust, withTrustCoverage)
	}
	if details.Reliability == nil || *details.Reliability != 100 {
		t.Fatalf("reliability = %v, want 100 from Trust Score", details.Reliability)
	}
	if details.Criteria["trust_history"].Score == nil {
		t.Fatal("available Trust Score was omitted from the matching details")
	}
}

func TestRankCandidatesReturnsDeterministicTopThree(t *testing.T) {
	task := &model.Task{RequiredSkills: []string{"Go"}}
	candidates := []model.MatchCandidate{
		{ProfileID: "d", Skills: []model.ExecutorSkillEvidence{{Name: "Go"}}},
		{ProfileID: "b", Skills: []model.ExecutorSkillEvidence{{Name: "Go"}}},
		{ProfileID: "a", Skills: []model.ExecutorSkillEvidence{{Name: "Go"}}},
		{ProfileID: "c", Skills: []model.ExecutorSkillEvidence{{Name: "Go"}}},
	}

	ranked := rankCandidates(task, candidates, nil)
	if len(ranked) != 3 {
		t.Fatalf("got %d candidates, want top 3", len(ranked))
	}
	for i, want := range []string{"a", "b", "c"} {
		if ranked[i].candidate.ProfileID != want {
			t.Fatalf("rank %d profile = %q, want %q", i, ranked[i].candidate.ProfileID, want)
		}
	}
}

func TestCandidateEligibilityExcludesKnownUnavailableExecutor(t *testing.T) {
	task := &model.Task{RequiredSkills: []string{"Python"}}
	candidate := model.MatchCandidate{
		Availability: "not available",
		Skills:       []model.ExecutorSkillEvidence{{Name: "Python"}},
	}
	if candidateEligible(task, candidate) {
		t.Fatal("known unavailable executor was eligible")
	}
}

func TestBudgetTimelineFitScoresWhenDataAvailable(t *testing.T) {
	deadline := time.Now().Add(30 * 24 * time.Hour)
	minBudget, maxBudget := 80000.0, 120000.0
	hourlyRate := 1000.0
	task := &model.Task{
		RequiredSkills: []string{"Python"},
		Complexity:     "medium",
		BudgetMin:      &minBudget,
		BudgetMax:      &maxBudget,
		Deadline:       &deadline,
	}
	candidate := model.MatchCandidate{
		Skills:     []model.ExecutorSkillEvidence{{Name: "Python"}},
		HourlyRate: &hourlyRate,
	}
	_, _, details := scoreCandidate(task, candidate, false)
	criterion := details.Criteria["budget_and_timeline"]
	if criterion.Score == nil || criterion.Status != "scored" {
		t.Fatalf("budget_and_timeline was not scored: %+v", criterion)
	}
	// Смета 1000×100 = 100000 внутри бюджета [80000,120000] → 100;
	// до дедлайна 30 дн. при ~12.5 дн. работы → ratio 2.4 → 100; итог 100.
	if *criterion.Score != 100 {
		t.Fatalf("budget_and_timeline score = %.2f, want 100", *criterion.Score)
	}
}

func TestBudgetTimelineFitStaysEmptyWithoutInputs(t *testing.T) {
	task := &model.Task{RequiredSkills: []string{"Python"}}
	candidate := model.MatchCandidate{Skills: []model.ExecutorSkillEvidence{{Name: "Python"}}}
	_, _, details := scoreCandidate(task, candidate, false)
	if details.Criteria["budget_and_timeline"].Score != nil {
		t.Fatal("budget_and_timeline scored without rate, budget or deadline")
	}
}

func TestRepeatCollaborationRaisesReliability(t *testing.T) {
	task := &model.Task{RequiredSkills: []string{"Go"}}
	candidate := model.MatchCandidate{Skills: []model.ExecutorSkillEvidence{{Name: "Go"}}}
	base, _, _ := scoreCandidate(task, candidate, false)
	withRepeat, _, details := scoreCandidate(task, candidate, true)
	if withRepeat <= base {
		t.Fatalf("repeat collaboration did not raise match score: %.2f -> %.2f", base, withRepeat)
	}
	if !details.RepeatCollaboration || details.Reliability == nil || *details.Reliability != 65 {
		t.Fatalf("repeat collaboration details wrong: %+v", details)
	}
}

func TestApplicationMissingSkillDoesNotReceiveFullCredit(t *testing.T) {
	task := &model.Task{RequiredSkills: []string{"Python", "Go"}}
	candidate := model.MatchCandidate{Skills: []model.ExecutorSkillEvidence{{Name: "Python", Verified: true}}}
	_, _, details := scoreCandidate(task, candidate, false)
	score := details.Criteria["skills"].Score
	if score == nil || *score != 50 || details.VerifiedRequiredSkills != 1 || len(details.MissingSkills) != 1 || details.MissingSkills[0] != "Go" {
		t.Fatalf("unexpected evidence: %+v", details)
	}
	if !strings.Contains(localMatchExplanation(details), "Go (нет в профиле)") {
		t.Fatal("missing skill omitted from explanation")
	}
}

func TestVerifiedSkillBreaksTieBeforeProfileID(t *testing.T) {
	task := &model.Task{RequiredSkills: []string{"Go"}}
	candidates := []model.MatchCandidate{
		{ProfileID: "a", Skills: []model.ExecutorSkillEvidence{{Name: "Go"}}},
		{ProfileID: "z", Skills: []model.ExecutorSkillEvidence{{Name: "Go", Verified: true}}},
	}
	ranked := rankCandidates(task, candidates, nil)
	if ranked[0].candidate.ProfileID != "z" {
		t.Fatal("verified evidence ignored")
	}
}
