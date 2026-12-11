package model

import (
	"encoding/json"
	"time"
)

type MatchCandidate struct {
	ProfileID               string                  `json:"profile_id"`
	UserID                  string                  `json:"-"`
	Headline                string                  `json:"headline,omitempty"`
	ExperienceYears         int                     `json:"experience_years"`
	Specialization          string                  `json:"specialization,omitempty"`
	HourlyRate              *float64                `json:"hourly_rate,omitempty"`
	Availability            string                  `json:"availability,omitempty"`
	LegalForm               string                  `json:"legal_form,omitempty"`
	LegalVerificationStatus string                  `json:"legal_verification_status"`
	ConfirmedPilotCount     int                     `json:"confirmed_pilot_count"`
	TrustScore              *float64                `json:"trust_score,omitempty"`
	TrustRating             *TrustScore             `json:"trust_rating,omitempty"`
	Skills                  []ExecutorSkillEvidence `json:"-"`
	Projects                []ProjectEvidence       `json:"-"`
}

type ExecutorSkillEvidence struct {
	Name             string `json:"name"`
	ProficiencyLevel int    `json:"proficiency_level"`
	Verified         bool   `json:"verified"`
}

type ProjectEvidence struct {
	Industry           string   `json:"industry,omitempty"`
	Technologies       []string `json:"technologies"`
	VerificationStatus string   `json:"verification_status"`
}

type MatchCriterion struct {
	Weight   float64  `json:"weight"`
	Score    *float64 `json:"score"`
	Status   string   `json:"status"`
	Evidence []string `json:"evidence"`
}

type MatchDetails struct {
	Criteria     map[string]MatchCriterion `json:"criteria"`
	Explanation  []string                  `json:"explanation"`
	Limitations  []string                  `json:"limitations"`
	ScoringModel string                    `json:"scoring_model"`
}

type Match struct {
	ID            string          `json:"id"`
	TaskID        string          `json:"task_id"`
	ExecutorID    string          `json:"executor_id"`
	MatchScore    float64         `json:"match_score"`
	ScoreCoverage float64         `json:"score_coverage"`
	Status        string          `json:"status"`
	Details       json.RawMessage `json:"matching_details"`
	Executor      MatchCandidate  `json:"executor"`
	CreatedAt     time.Time       `json:"created_at"`
}

type MatchStatus string

const (
	MatchStatusInvited     MatchStatus = "INVITED"
	MatchStatusAccepted    MatchStatus = "ACCEPTED"
	MatchStatusDeclined    MatchStatus = "DECLINED"
	MatchStatusSelected    MatchStatus = "SELECTED"
	MatchStatusNotSelected MatchStatus = "NOT_SELECTED"
)

type MatchingResponse struct {
	TaskID            string     `json:"task_id"`
	TaskStatus        TaskStatus `json:"task_status"`
	Matches           []*Match   `json:"matches"`
	Message           string     `json:"message,omitempty"`
	UnsupportedSkills []string   `json:"unsupported_skills,omitempty"`
	Retryable         bool       `json:"retryable"`
}

type MatchInvitation struct {
	Match Match `json:"match"`
	Task  struct {
		ID       string `json:"id"`
		Title    string `json:"title"`
		Industry string `json:"industry,omitempty"`
	} `json:"task"`
}
