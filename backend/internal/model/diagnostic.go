package model

import (
	"encoding/json"
	"time"
)

type DiagnosticStatus string

const (
	DiagnosticInProgress DiagnosticStatus = "IN_PROGRESS"
	DiagnosticCompleted  DiagnosticStatus = "COMPLETED"
	DiagnosticCancelled  DiagnosticStatus = "CANCELLED"
	DiagnosticFailed     DiagnosticStatus = "FAILED"
)

type Diagnostic struct {
	ID              string           `json:"id" db:"id"`
	CompanyID       *string          `json:"company_id,omitempty" db:"company_id"`
	UserID          string           `json:"user_id" db:"user_id"`
	Status          DiagnosticStatus `json:"status" db:"status"`
	BusinessContext json.RawMessage  `json:"business_context" db:"business_context"`
	ResultData      json.RawMessage  `json:"result_data,omitempty" db:"result_data"`
	TaskDraft       json.RawMessage  `json:"task_draft,omitempty" db:"task_draft"`
	AISource        string           `json:"ai_source" db:"ai_source"`
	CreatedAt       time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at" db:"updated_at"`
	CompletedAt     *time.Time       `json:"completed_at,omitempty" db:"completed_at"`
}

type DiagnosticMessage struct {
	ID           string          `json:"id" db:"id"`
	DiagnosticID string          `json:"diagnostic_id" db:"diagnostic_id"`
	SenderType   string          `json:"sender_type" db:"sender_type"`
	Content      string          `json:"content" db:"content"`
	Metadata     json.RawMessage `json:"metadata" db:"metadata"`
	CreatedAt    time.Time       `json:"created_at" db:"created_at"`
}

type EconomicAssessment struct {
	CurrentMonthlyHours *float64 `json:"current_monthly_hours,omitempty"`
	HourlyCost          *float64 `json:"hourly_cost,omitempty"`
	AutomationPercent   *float64 `json:"automation_percent,omitempty"`
	MonthlySavings      *float64 `json:"monthly_savings,omitempty"`
	ImplementationCost  *float64 `json:"implementation_cost,omitempty"`
	PaybackMonths       *float64 `json:"payback_months,omitempty"`
	Assumptions         []string `json:"assumptions"`
}

// ProcessFacts contains measured inputs from the dialogue. It is not part of the public task draft.
type ProcessFacts struct {
	Category   string   `json:"category"`
	Label      string   `json:"label"`
	Tools      []string `json:"tools"`
	Volume     *int     `json:"volume,omitempty"`
	Minutes    *float64 `json:"minutes,omitempty"`
	Target     *float64 `json:"target,omitempty"`
	Hours      *float64 `json:"hours,omitempty"`
	SavedHours *float64 `json:"saved_hours,omitempty"`
	Advice     string   `json:"advice"`
}

type DiagnosticResult struct {
	ProcessFacts       *ProcessFacts      `json:"process_facts,omitempty"`
	CompanySummary     string             `json:"company_summary"`
	IdentifiedProblem  string             `json:"identified_problem"`
	CurrentProcess     string             `json:"current_process"`
	RootCauses         []string           `json:"root_causes"`
	ProposedSolution   string             `json:"proposed_solution"`
	AIApplications     []string           `json:"ai_applications"`
	AIFit              string             `json:"ai_fit"`
	Complexity         string             `json:"complexity"`
	ExpectedResults    []string           `json:"expected_results"`
	PreliminaryKPIs    []KPI              `json:"preliminary_kpis"`
	RequiredData       []string           `json:"required_data"`
	Risks              []string           `json:"risks"`
	Limitations        []string           `json:"limitations"`
	NextActions        []string           `json:"next_actions"`
	MissingData        []string           `json:"missing_data"`
	Assumptions        []string           `json:"assumptions"`
	EconomicAssessment EconomicAssessment `json:"economic_assessment"`
	TaskDraft          TaskDraft          `json:"task_draft"`
	Demo               bool               `json:"demo"`
}

type KPI struct {
	Name              string   `json:"name"`
	Description       string   `json:"description"`
	Unit              string   `json:"unit"`
	Baseline          *float64 `json:"baseline,omitempty"`
	Target            *float64 `json:"target,omitempty"`
	Direction         string   `json:"direction,omitempty"`
	MeasurementMethod string   `json:"measurement_method,omitempty"`
}

type TaskDraft struct {
	Title                  string   `json:"title"`
	ProblemDescription     string   `json:"problem_description"`
	Goal                   string   `json:"goal"`
	FunctionalRequirements []string `json:"functional_requirements"`
	ExpectedResult         string   `json:"expected_result"`
	TechnologyApproach     []string `json:"technology_approach"`
	AcceptanceCriteria     []string `json:"acceptance_criteria"`
	KPIs                   []KPI    `json:"kpis"`
	Limitations            []string `json:"limitations"`
	EstimatedTimeline      string   `json:"estimated_timeline"`
	EstimatedBudget        string   `json:"estimated_budget,omitempty"`
	EstimateRationale      string   `json:"estimate_rationale,omitempty"`
	RequiredResources      []string `json:"required_resources"`
}
