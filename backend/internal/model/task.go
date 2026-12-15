package model

import (
	"encoding/json"
	"time"
)

type TaskStatus string

const (
	TaskStatusDraft       TaskStatus = "DRAFT"
	TaskStatusPublished   TaskStatus = "PUBLISHED"
	TaskStatusMatching    TaskStatus = "MATCHING"
	TaskStatusInReview    TaskStatus = "IN_REVIEW"
	TaskStatusAssigned    TaskStatus = "ASSIGNED"
	TaskStatusPilotActive TaskStatus = "PILOT_ACTIVE"
	TaskStatusCompleted   TaskStatus = "COMPLETED"
	TaskStatusCancelled   TaskStatus = "CANCELLED"
)

type Task struct {
	ID                 string          `json:"id" db:"id"`
	CustomerID         string          `json:"customer_id" db:"customer_id"`
	CompanyID          string          `json:"company_id" db:"company_id"`
	AssignedExecutorID *string         `json:"assigned_executor_id,omitempty" db:"assigned_executor_id"`
	Title              string          `json:"title" db:"title"`
	Description        string          `json:"description" db:"description"`
	Category           string          `json:"category,omitempty" db:"category"`
	Industry           string          `json:"industry,omitempty" db:"industry"`
	RequiredSkills     []string        `json:"required_skills" db:"required_skills"`
	Technologies       []string        `json:"technologies" db:"technologies"`
	RequiredLegalForms []string        `json:"required_legal_forms" db:"required_legal_forms"`
	BudgetMin          *float64        `json:"budget_min,omitempty" db:"budget_min"`
	BudgetMax          *float64        `json:"budget_max,omitempty" db:"budget_max"`
	Currency           string          `json:"currency" db:"currency"`
	Deadline           *time.Time      `json:"deadline,omitempty" db:"deadline"`
	Complexity         string          `json:"complexity,omitempty" db:"complexity"`
	KPIData            json.RawMessage `json:"kpi_data" db:"kpi_data"`
	IsMicrotask        bool            `json:"is_microtask" db:"is_microtask"`
	Status             TaskStatus      `json:"status" db:"status"`
	CreatedAt          time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at" db:"updated_at"`
}

type CopilotOrigin struct {
	DocumentID string `json:"document_id"`
	Version    int    `json:"version"`
	Revision   int    `json:"revision"`
	Position   int    `json:"position"`
	Confirmed  bool   `json:"confirmed"`
}

type TaskCreateInput struct {
	Copilot            *CopilotOrigin  `json:"copilot,omitempty"`
	CompanyID          string          `json:"company_id"`
	Title              string          `json:"title"`
	Description        string          `json:"description"`
	Category           string          `json:"category"`
	Industry           string          `json:"industry"`
	RequiredSkills     []string        `json:"required_skills"`
	Technologies       []string        `json:"technologies"`
	RequiredLegalForms []string        `json:"required_legal_forms"`
	BudgetMin          *float64        `json:"budget_min"`
	BudgetMax          *float64        `json:"budget_max"`
	Currency           string          `json:"currency"`
	IsMicrotask        bool            `json:"is_microtask"`
	Deadline           *time.Time      `json:"deadline"`
	Complexity         string          `json:"complexity"`
	KPIData            json.RawMessage `json:"kpi_data"`
}

type TaskPatch struct {
	Title              *string          `json:"title"`
	Description        *string          `json:"description"`
	Category           *string          `json:"category"`
	Industry           *string          `json:"industry"`
	RequiredSkills     *[]string        `json:"required_skills"`
	Technologies       *[]string        `json:"technologies"`
	RequiredLegalForms *[]string        `json:"required_legal_forms"`
	BudgetMin          *float64         `json:"budget_min"`
	BudgetMax          *float64         `json:"budget_max"`
	Currency           *string          `json:"currency"`
	Deadline           *time.Time       `json:"deadline"`
	Complexity         *string          `json:"complexity"`
	KPIData            *json.RawMessage `json:"kpi_data"`
}

type TaskListFilter struct {
	Status   TaskStatus
	Industry string
	Category string
	Limit    int
	Offset   int
}

// LaunchInput is the public brief approved by the owner of an existing draft.
type LaunchInput struct {
	UpdatedAt      time.Time `json:"updated_at"`
	Confirmed      bool      `json:"confirmed"`
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	RequiredSkills []string  `json:"required_skills"`
	BudgetMax      float64   `json:"budget_max"`
	Deadline       time.Time `json:"deadline"`
	KPIData        []KPI     `json:"kpi_data"`
}
