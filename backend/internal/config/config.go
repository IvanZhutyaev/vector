package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	MetricsAddr               string
	TrustedProxyHost          string
	MFASecret                 string
	Production                bool
	Port                      string
	AIBaseURL                 string
	DatabaseURL               string
	CORSOrigin                string
	JWTSecret                 string
	Scoring                   ScoringConfig
	AIRateLimitPerMinute      int
	AuthRateLimitPerMinute    int
	PilotMaxActivePerExecutor int
	PilotMaxActivePerCustomer int
	PlatformCommissionPct     float64
	AIInputTokenPriceRub      float64
	AIOutputTokenPriceRub     float64
}

// ScoringConfig настраивает веса алгоритмов matching и Trust Score.
// Значения по умолчанию соответствуют ТЗ; переопределяются через
// переменную окружения SCORING_WEIGHTS_JSON, например:
// {"match_task_fit_weight":0.6,"trust_criterion_weights":{"kpi_achievement":30}}
type ScoringConfig struct {
	MatchTaskFitWeight      float64            `json:"match_task_fit_weight"`
	MatchReliabilityWeight  float64            `json:"match_reliability_weight"`
	MatchNeutralReliability float64            `json:"match_neutral_reliability"`
	MatchRepeatCollabBonus  float64            `json:"match_repeat_collab_bonus"`
	FitSkillsWeight         float64            `json:"fit_skills_weight"`
	FitStackWeight          float64            `json:"fit_stack_weight"`
	FitIndustryWeight       float64            `json:"fit_industry_weight"`
	FitSimilarWeight        float64            `json:"fit_similar_projects_weight"`
	FitBudgetTimelineWeight float64            `json:"fit_budget_timeline_weight"`
	TrustHistoryWeight      float64            `json:"trust_history_weight"`
	TrustCriterionWeights   map[string]float64 `json:"trust_criterion_weights"`
	TrustMinKPIPilots       int                `json:"trust_min_kpi_pilots"`
	TrustMinDeadlinePilots  int                `json:"trust_min_deadline_pilots"`
	TrustMinRepeatCustomers int                `json:"trust_min_repeat_customers"`
	TrustMinInvitations     int                `json:"trust_min_invitations"`
	TrustFinalPilotCount    int                `json:"trust_final_pilot_count"`
}

func Load() Config {
	if os.Getenv("APP_ENV") != "production" {
		loadEnvFiles()
	}
	return Config{
		MetricsAddr:               os.Getenv("METRICS_ADDR"),
		TrustedProxyHost:          os.Getenv("TRUSTED_PROXY_HOST"),
		MFASecret:                 os.Getenv("MFA_SECRET"),
		Production:                os.Getenv("APP_ENV") == "production",
		Port:                      getenv("BACKEND_PORT", "8080"),
		AIBaseURL:                 getenv("AI_BASE_URL", "http://localhost:8000"),
		DatabaseURL:               os.Getenv("DATABASE_URL"),
		CORSOrigin:                getenv("CORS_ORIGIN", "*"),
		JWTSecret:                 os.Getenv("JWT_SECRET"),
		Scoring:                   loadScoring(),
		AIRateLimitPerMinute:      getenvInt("AI_RATE_LIMIT_RPM", 20),
		AuthRateLimitPerMinute:    getenvInt("AUTH_RATE_LIMIT_RPM", 10),
		PilotMaxActivePerExecutor: getenvInt("PILOT_MAX_ACTIVE_PER_EXECUTOR", 3),
		PilotMaxActivePerCustomer: getenvInt("PILOT_MAX_ACTIVE_PER_CUSTOMER", 5),
		PlatformCommissionPct:     getenvFloat("PLATFORM_COMMISSION_PCT", 12),
		// Оценочные цены GigaChat за 1M токенов в рублях (юнит-экономика, ТЗ §27.3).
		AIInputTokenPriceRub:  getenvFloat("AI_INPUT_TOKEN_PRICE_RUB", 500),
		AIOutputTokenPriceRub: getenvFloat("AI_OUTPUT_TOKEN_PRICE_RUB", 500),
	}
}

func getenvFloat(key string, fallback float64) float64 {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.ParseFloat(value, 64); err == nil && parsed >= 0 {
			return parsed
		}
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil && parsed > 0 {
			return parsed
		}
	}
	return fallback
}

func defaultScoring() ScoringConfig {
	return ScoringConfig{
		MatchTaskFitWeight:      0.70,
		MatchReliabilityWeight:  0.30,
		MatchNeutralReliability: 50,
		MatchRepeatCollabBonus:  15,
		FitSkillsWeight:         30,
		FitStackWeight:          20,
		FitIndustryWeight:       15,
		FitSimilarWeight:        20,
		FitBudgetTimelineWeight: 15,
		TrustHistoryWeight:      5,
		TrustCriterionWeights: map[string]float64{
			"confirmed_experience":       30,
			"kpi_achievement":            25,
			"on_time_delivery":           20,
			"repeat_customers":           15,
			"timely_invitation_response": 10,
		},
		TrustMinKPIPilots:       3,
		TrustMinDeadlinePilots:  3,
		TrustMinRepeatCustomers: 3,
		TrustMinInvitations:     5,
		TrustFinalPilotCount:    5,
	}
}

func loadScoring() ScoringConfig {
	cfg := defaultScoring()
	raw := strings.TrimSpace(os.Getenv("SCORING_WEIGHTS_JSON"))
	if raw == "" {
		return cfg
	}
	var override struct {
		MatchTaskFitWeight      *float64           `json:"match_task_fit_weight"`
		MatchReliabilityWeight  *float64           `json:"match_reliability_weight"`
		MatchNeutralReliability *float64           `json:"match_neutral_reliability"`
		MatchRepeatCollabBonus  *float64           `json:"match_repeat_collab_bonus"`
		FitSkillsWeight         *float64           `json:"fit_skills_weight"`
		FitStackWeight          *float64           `json:"fit_stack_weight"`
		FitIndustryWeight       *float64           `json:"fit_industry_weight"`
		FitSimilarWeight        *float64           `json:"fit_similar_projects_weight"`
		FitBudgetTimelineWeight *float64           `json:"fit_budget_timeline_weight"`
		TrustHistoryWeight      *float64           `json:"trust_history_weight"`
		TrustCriterionWeights   map[string]float64 `json:"trust_criterion_weights"`
		TrustMinKPIPilots       *int               `json:"trust_min_kpi_pilots"`
		TrustMinDeadlinePilots  *int               `json:"trust_min_deadline_pilots"`
		TrustMinRepeatCustomers *int               `json:"trust_min_repeat_customers"`
		TrustMinInvitations     *int               `json:"trust_min_invitations"`
		TrustFinalPilotCount    *int               `json:"trust_final_pilot_count"`
	}
	if err := json.Unmarshal([]byte(raw), &override); err != nil {
		return cfg
	}
	if override.MatchTaskFitWeight != nil {
		cfg.MatchTaskFitWeight = *override.MatchTaskFitWeight
	}
	if override.MatchReliabilityWeight != nil {
		cfg.MatchReliabilityWeight = *override.MatchReliabilityWeight
	}
	if override.MatchNeutralReliability != nil {
		cfg.MatchNeutralReliability = *override.MatchNeutralReliability
	}
	if override.MatchRepeatCollabBonus != nil {
		cfg.MatchRepeatCollabBonus = *override.MatchRepeatCollabBonus
	}
	if override.FitSkillsWeight != nil {
		cfg.FitSkillsWeight = *override.FitSkillsWeight
	}
	if override.FitStackWeight != nil {
		cfg.FitStackWeight = *override.FitStackWeight
	}
	if override.FitIndustryWeight != nil {
		cfg.FitIndustryWeight = *override.FitIndustryWeight
	}
	if override.FitSimilarWeight != nil {
		cfg.FitSimilarWeight = *override.FitSimilarWeight
	}
	if override.FitBudgetTimelineWeight != nil {
		cfg.FitBudgetTimelineWeight = *override.FitBudgetTimelineWeight
	}
	if override.TrustHistoryWeight != nil {
		cfg.TrustHistoryWeight = *override.TrustHistoryWeight
	}
	for name, weight := range override.TrustCriterionWeights {
		cfg.TrustCriterionWeights[name] = weight
	}
	if override.TrustMinKPIPilots != nil {
		cfg.TrustMinKPIPilots = *override.TrustMinKPIPilots
	}
	if override.TrustMinDeadlinePilots != nil {
		cfg.TrustMinDeadlinePilots = *override.TrustMinDeadlinePilots
	}
	if override.TrustMinRepeatCustomers != nil {
		cfg.TrustMinRepeatCustomers = *override.TrustMinRepeatCustomers
	}
	if override.TrustMinInvitations != nil {
		cfg.TrustMinInvitations = *override.TrustMinInvitations
	}
	if override.TrustFinalPilotCount != nil {
		cfg.TrustFinalPilotCount = *override.TrustFinalPilotCount
	}
	// Невалидные суммы весов откатываем к значениям по умолчанию.
	if cfg.MatchTaskFitWeight+cfg.MatchReliabilityWeight <= 0 {
		return defaultScoring()
	}
	return cfg
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// loadEnvFiles ищет .env от текущей директории вверх, чтобы go run работал
// и из backend/, и из корня репозитория. Уже заданные переменные не перетираются.
func loadEnvFiles() {
	dir, err := os.Getwd()
	if err != nil {
		return
	}
	for range 5 {
		_ = godotenv.Load(filepath.Join(dir, ".env"))
		parent := filepath.Dir(dir)
		if parent == dir {
			return
		}
		dir = parent
	}
}
