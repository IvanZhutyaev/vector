package model

import "time"

type ExecutorProfile struct {
	ID                      string              `json:"id" db:"id"`
	UserID                  string              `json:"user_id" db:"user_id"`
	Headline                string              `json:"headline,omitempty" db:"headline"`
	Description             string              `json:"description,omitempty" db:"description"`
	ExperienceYears         int                 `json:"experience_years,omitempty" db:"experience_years"`
	Specialization          string              `json:"specialization,omitempty" db:"specialization"`
	HourlyRate              *float64            `json:"hourly_rate,omitempty" db:"hourly_rate"`
	Availability            string              `json:"availability,omitempty" db:"availability"`
	StoredTrustScore        float64             `json:"-" db:"trust_score"`
	TrustScore              *float64            `json:"trust_score,omitempty" db:"-"`
	TrustRating             *TrustScore         `json:"trust_rating,omitempty" db:"-"`
	ConfirmedPilotCount     int                 `json:"confirmed_pilot_count" db:"confirmed_pilot_count"`
	VerificationStatus      string              `json:"verification_status,omitempty" db:"verification_status"`
	LegalForm               string              `json:"legal_form,omitempty" db:"legal_form"`
	LegalVerificationStatus string              `json:"legal_verification_status" db:"legal_verification_status"`
	Level                   string              `json:"level" db:"level"`
	MentorID                *string             `json:"mentor_id,omitempty" db:"mentor_id"`
	MentorName              string              `json:"mentor_name,omitempty" db:"-"`
	Inn                     string              `json:"inn,omitempty" db:"inn"`
	PortfolioURL            string              `json:"portfolio_url,omitempty" db:"portfolio_url"`
	Skills                  []ExecutorSkillView `json:"skills,omitempty" db:"-"`
	Projects                []PortfolioProject  `json:"projects,omitempty" db:"-"`
	CreatedAt               time.Time           `json:"created_at" db:"created_at"`
	UpdatedAt               time.Time           `json:"updated_at" db:"updated_at"`
}
