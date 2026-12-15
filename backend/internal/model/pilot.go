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
	NDARequired             bool            `json:"nda_required"`
	IsMicrotask             bool            `json:"is_microtask"`
	MentorID                *string         `json:"mentor_id,omitempty"`
	MentorName              string          `json:"mentor_name,omitempty"`
	SimulatedEscrow         SimulatedEscrow `json:"simulated_escrow"`
}

// MentorPilotItem — пилот в списке наставника: сам пилот плюс контекст
// задачи, junior-исполнителя и компании заказчика.
type MentorPilotItem struct {
	Pilot
	TaskTitle       string `json:"task_title"`
	JuniorName      string `json:"junior_name"`
	JuniorHeadline  string `json:"junior_headline,omitempty"`
	CustomerCompany string `json:"customer_company,omitempty"`
}

type PilotEvent struct {
	ID        string          `json:"id"`
	PilotID   string          `json:"pilot_id"`
	ActorID   *string         `json:"actor_id,omitempty"`
	EventType string          `json:"event_type"`
	Details   json.RawMessage `json:"details"`
	CreatedAt time.Time       `json:"created_at"`
}

type NDAAgreement struct {
	ID                   string     `json:"id"`
	PilotID              string     `json:"pilot_id"`
	CustomerID           string     `json:"customer_id"`
	ExecutorID           string     `json:"executor_id"`
	Status               string     `json:"status"`
	AcceptedByCustomerAt *time.Time `json:"accepted_by_customer_at,omitempty"`
	AcceptedByExecutorAt *time.Time `json:"accepted_by_executor_at,omitempty"`
	DocumentReference    string     `json:"document_reference,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

type NDAAcceptInput struct {
	DocumentReference string `json:"document_reference,omitempty"`
}

type SimulatedEscrow struct {
	ID               string                `json:"id"`
	Amount           float64               `json:"amount"`
	Currency         string                `json:"currency"`
	Status           SimulatedEscrowStatus `json:"status"`
	Simulated        bool                  `json:"simulated"`
	CommissionAmount *float64              `json:"commission_amount,omitempty"`
	PayoutAmount     *float64              `json:"payout_amount,omitempty"`
	CreatedAt        time.Time             `json:"created_at"`
	UpdatedAt        time.Time             `json:"updated_at"`
}

type CreatePilotInput struct {
	AgreedAmount float64 `json:"agreed_amount"`
	NDARequired  bool    `json:"nda_required"`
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
	SubmittedAt             *time.Time `json:"submitted_at,omitempty"`
	Decision                string     `json:"decision"`
	Note                    string     `json:"note,omitempty"`
	DeadlineExceptionReason string     `json:"deadline_exception_reason,omitempty"`
	NDAAccepted             bool       `json:"nda_accepted,omitempty"`
}

type MilestoneReport struct {
	Position int    `json:"position"`
	Note     string `json:"note"`
}
