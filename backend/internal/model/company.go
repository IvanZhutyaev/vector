package model

import "time"

type Company struct {
	ID           string     `json:"id" db:"id"`
	OwnerID      string     `json:"owner_id" db:"owner_id"`
	Name         string     `json:"name" db:"name"`
	Industry     string     `json:"industry,omitempty" db:"industry"`
	Description  string     `json:"description,omitempty" db:"description"`
	EmployeeCount int        `json:"employee_count,omitempty" db:"employee_count"`
	Website      string     `json:"website,omitempty" db:"website"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
}