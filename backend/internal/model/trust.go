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
}
