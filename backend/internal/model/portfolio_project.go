package model

import "time"

type PortfolioProject struct {
	ID                 string    `json:"id" db:"id"`
	ExecutorID         string    `json:"executor_id" db:"executor_id"`
	Title              string    `json:"title" db:"title"`
	Description        string    `json:"description,omitempty" db:"description"`
	Technologies       []string  `json:"technologies" db:"technologies"`
	Industry           string    `json:"industry,omitempty" db:"industry"`
	ProjectStatus      string    `json:"project_status" db:"project_status"`
	VerificationStatus string    `json:"verification_status" db:"verification_status"`
	CreatedAt          time.Time `json:"created_at" db:"created_at"`
}

type ExecutorSkillInput struct {
	SkillID          string `json:"skill_id"`
	ProficiencyLevel int    `json:"proficiency_level"`
}

type ExecutorSkillView struct {
	SkillID          string `json:"skill_id"`
	Name             string `json:"name"`
	Category         string `json:"category,omitempty"`
	ProficiencyLevel int    `json:"proficiency_level"`
	Verified         bool   `json:"verified"`
}

type CreatePortfolioProjectInput struct {
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	Technologies []string `json:"technologies"`
	Industry     string   `json:"industry"`
}
