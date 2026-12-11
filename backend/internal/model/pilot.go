package model

import (
	"encoding/json"
	"time"
)

type PilotStatus string

const (
	PilotStatusActive            PilotStatus = "ACTIVE"
	PilotStatusSubmitted         PilotStatus = "SUBMITTED"
	PilotStatusRevisionRequested PilotStatus = "REVISION_REQUESTED"
	PilotStatusAccepted          PilotStatus = "ACCEPTED"
	PilotStatusCancelled         PilotStatus = "CANCELLED"
)

type SimulatedEscrowStatus string

const (
	SimulatedEscrowHeld     SimulatedEscrowStatus = "HELD"
	SimulatedEscrowReleased SimulatedEscrowStatus = "RELEASED"
	SimulatedEscrowRefunded SimulatedEscrowStatus = "REFUNDED"
)

type Pilot struct {
	ID                      string          `json:"id"`
	TaskID                  string          `json:"task_id"`
	ExecutorID              string          `json:"executor_id"`
	Status                  PilotStatus     `json:"status"`
	KPISnapshot             json.RawMessage `json:"kpi_snapshot"`
	Results                 json.RawMessage `json:"results,omitempty"`
	CustomerNote            string          `json:"customer_note,omitempty"`
	AgreedAmount            float64         `json:"agreed_amount"`
	Currency                string          `json:"currency"`
	CreatedAt               time.Time       `json:"created_at"`
	UpdatedAt               time.Time       `json:"updated_at"`
	SubmittedAt             *time.Time      `json:"submitted_at,omitempty"`
	DecidedAt               *time.Time      `json:"decided_at,omitempty"`
	DeadlineExceptionReason string          `json:"deadline_exception_reason,omitempty"`
	NDAAccepted             bool            `json:"nda_accepted"`
	SimulatedEscrow         SimulatedEscrow `json:"simulated_escrow"`
}

type SimulatedEscrow struct {
	ID        string                `json:"id"`
	Amount    float64               `json:"amount"`
	Currency  string                `json:"currency"`
	Status    SimulatedEscrowStatus `json:"status"`
	Simulated bool                  `json:"simulated"`
	CreatedAt time.Time             `json:"created_at"`
	UpdatedAt time.Time             `json:"updated_at"`
}

type CreatePilotInput struct {
	AgreedAmount float64 `json:"agreed_amount"`
}

type KPIResult struct {
	Name        string   `json:"name"`
	ActualValue *float64 `json:"actual_value"`
	Notes       string   `json:"notes,omitempty"`
}

type SubmitPilotInput struct {
	Results []KPIResult `json:"results"`
}

type PilotDecisionInput struct {
	Decision                string `json:"decision"`
	Note                    string `json:"note,omitempty"`
	DeadlineExceptionReason string `json:"deadline_exception_reason,omitempty"`
	NDAAccepted             bool   `json:"nda_accepted,omitempty"`
}
