package model

import (
	"encoding/json"
	"time"
)

const (
	TrustEventPilotAccepted = "PILOT_ACCEPTED"
	TrustEventHistoryLimit  = 20
)

type TrustEvent struct {
	ID        string          `json:"id"`
	PilotID   string          `json:"pilot_id"`
	TaskID    string          `json:"task_id"`
	EventType string          `json:"event_type"`
	EventData json.RawMessage `json:"event_data"`
	CreatedAt time.Time       `json:"created_at"`
}

type ExecutorTrustSummary struct {
	ConfirmedPilotCount int          `json:"confirmed_pilot_count"`
	Events              []TrustEvent `json:"events"`
	EventsTruncated     bool         `json:"events_truncated"`
	TrustScore          TrustScore   `json:"trust_score"`
}

type TrustScore struct {
	Score                  *float64              `json:"score"`
	Status                 string                `json:"status"`
	DataCoverage           float64               `json:"data_coverage"`
	AvailableCriteriaCount int                   `json:"available_criteria_count"`
	ConfirmedPilotCount    int                   `json:"confirmed_pilot_count"`
	OpenDisputes           int                   `json:"open_disputes,omitempty"`
	Criteria               []TrustScoreCriterion `json:"criteria"`
}

type TrustScoreCriterion struct {
	Name       string   `json:"name"`
	Weight     float64  `json:"weight"`
	Score      *float64 `json:"score"`
	SampleSize int      `json:"sample_size"`
	Status     string   `json:"status"`
}
