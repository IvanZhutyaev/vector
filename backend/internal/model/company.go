package model

import (
	"encoding/json"
	"time"
)

type Company struct {
	ID                 string          `json:"id" db:"id"`
	OwnerID            string          `json:"owner_id" db:"owner_id"`
	Name               string          `json:"name" db:"name"`
	Industry           string          `json:"industry,omitempty" db:"industry"`
	Description        string          `json:"description,omitempty" db:"description"`
	EmployeeCount      int             `json:"employee_count,omitempty" db:"employee_count"`
	Website            string          `json:"website,omitempty" db:"website"`
	Inn                string          `json:"inn,omitempty" db:"inn"`
	VerificationStatus string          `json:"verification_status" db:"verification_status"`
	VerificationNote   string          `json:"verification_note,omitempty" db:"verification_note"`
	BusinessContext    json.RawMessage `json:"business_context,omitempty" db:"business_context"`
	CreatedAt          time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at" db:"updated_at"`
}
