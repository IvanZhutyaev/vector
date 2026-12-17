package config

import (
	"reflect"
	"testing"
)

func TestLoadProductionLimitsAndPrices(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("SCORING_WEIGHTS_JSON", "")
	t.Setenv("AUTH_RATE_LIMIT_RPM", "0")
	t.Setenv("AI_RATE_LIMIT_RPM", "not-a-number")
	t.Setenv("PILOT_MAX_ACTIVE_PER_CUSTOMER", "12")
	t.Setenv("PILOT_MAX_ACTIVE_PER_EXECUTOR", "-1")
	t.Setenv("PLATFORM_COMMISSION_PCT", "0")
	t.Setenv("AI_INPUT_TOKEN_PRICE_RUB", "25.75")
	t.Setenv("AI_OUTPUT_TOKEN_PRICE_RUB", "-20")
	t.Setenv("BACKEND_PORT", "")
	t.Setenv("AI_BASE_URL", "http://127.0.0.1:8001")
	cfg := Load()
	if !cfg.Production || cfg.Port != "8080" || cfg.AIBaseURL != "http://127.0.0.1:8001" {
		t.Fatal("wrong production endpoints")
	}
	if cfg.AuthRateLimitPerMinute != 10 || cfg.AIRateLimitPerMinute != 20 || cfg.PilotMaxActivePerCustomer != 12 || cfg.PilotMaxActivePerExecutor != 3 {
		t.Fatal("invalid values must not disable limits")
	}
	if cfg.PlatformCommissionPct != 0 || cfg.AIInputTokenPriceRub != 25.75 || cfg.AIOutputTokenPriceRub != 500 {
		t.Fatal("zero commission and fractional prices should survive parsing, negative prices should not")
	}
}

func TestScoringOverrideIsAtomicAndDoesNotMutateDefaults(t *testing.T) {
	defaults := defaultScoring()
	for _, raw := range []string{"", "{", `{"fit_stack_weight":7,"match_task_fit_weight":0,"match_reliability_weight":0}`, `{"fit_skills_weight":12,"trust_min_invitations":"invalid"}`} {
		t.Setenv("SCORING_WEIGHTS_JSON", raw)
		if !reflect.DeepEqual(loadScoring(), defaults) {
			t.Fatalf("partial config for %q", raw)
		}
	}
	t.Setenv("SCORING_WEIGHTS_JSON", `{
      "match_task_fit_weight":1,"match_reliability_weight":0,"match_neutral_reliability":40,
      "match_repeat_collab_bonus":0,"fit_skills_weight":35,"fit_stack_weight":25,"fit_industry_weight":10,
      "fit_similar_projects_weight":10,"fit_budget_timeline_weight":20,"trust_history_weight":3,
      "trust_criterion_weights":{"on_time_delivery":25,"confirmed_experience":25},
      "trust_min_kpi_pilots":2,"trust_min_deadline_pilots":4,"trust_min_repeat_customers":6,
      "trust_min_invitations":7,"trust_final_pilot_count":8
    }`)
	want := defaultScoring()
	want.MatchTaskFitWeight, want.MatchReliabilityWeight = 1, 0
	want.MatchNeutralReliability, want.MatchRepeatCollabBonus = 40, 0
	want.FitSkillsWeight, want.FitStackWeight, want.FitIndustryWeight = 35, 25, 10
	want.FitSimilarWeight, want.FitBudgetTimelineWeight, want.TrustHistoryWeight = 10, 20, 3
	want.TrustCriterionWeights["on_time_delivery"] = 25
	want.TrustCriterionWeights["confirmed_experience"] = 25
	want.TrustMinKPIPilots, want.TrustMinDeadlinePilots, want.TrustMinRepeatCustomers = 2, 4, 6
	want.TrustMinInvitations, want.TrustFinalPilotCount = 7, 8
	if got := loadScoring(); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if !reflect.DeepEqual(defaultScoring(), defaults) {
		t.Fatal("overrides leaked into defaults")
	}
}
