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
	Level                   string                  `json:"level,omitempty"`
	MentorID                *string                 `json:"mentor_id,omitempty"`
	MentorName              string                  `json:"mentor_name,omitempty"`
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
	VerifiedRequiredSkills int                       `json:"verified_required_skills"`
	MissingSkills          []string                  `json:"missing_skills,omitempty"`
	Criteria               map[string]MatchCriterion `json:"criteria"`
	Explanation            []string                  `json:"explanation"`
	Limitations            []string                  `json:"limitations"`
	ScoringModel           string                    `json:"scoring_model"`
	TaskFit                *float64                  `json:"task_fit,omitempty"`
	TaskFitCoverage        float64                   `json:"task_fit_coverage,omitempty"`
	Reliability            *float64                  `json:"reliability,omitempty"`
	ReliabilityStatus      string                    `json:"reliability_status,omitempty"`
	RepeatCollaboration    bool                      `json:"repeat_collaboration,omitempty"`
}

type Match struct {
	Offer         *Offer          `json:"offer,omitempty"`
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

type MatchMessage struct {
	ID         string    `json:"id"`
	MatchID    string    `json:"match_id"`
	SenderID   string    `json:"sender_id"`
	SenderName string    `json:"sender_name,omitempty"`
	SenderRole string    `json:"sender_role,omitempty"`
	Content    string    `json:"content"`
	CreatedAt  time.Time `json:"created_at"`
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

// Revision is the last version seen by the executor on write, or 0 for a new offer.
type Offer struct {
	Revision   int         `json:"revision"`
	Amount     float64     `json:"amount"`
	Deadline   time.Time   `json:"deadline"`
	Scope      string      `json:"scope"`
	Milestones []Milestone `json:"milestones"`
}
type Milestone struct {
	Title string    `json:"title"`
	Due   time.Time `json:"due"`
}
