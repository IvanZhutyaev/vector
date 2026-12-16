package model

import "time"

type AdminUserView struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name,omitempty"`
	LastName  string    `json:"last_name,omitempty"`
	Role      string    `json:"role"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type AdminTaskView struct {
	ID            string    `json:"id"`
	Title         string    `json:"title"`
	Status        string    `json:"status"`
	Category      string    `json:"category,omitempty"`
	Industry      string    `json:"industry,omitempty"`
	CustomerEmail string    `json:"customer_email"`
	BudgetMin     *float64  `json:"budget_min,omitempty"`
	BudgetMax     *float64  `json:"budget_max,omitempty"`
	Currency      string    `json:"currency"`
	CreatedAt     time.Time `json:"created_at"`
}

type AdminPilotView struct {
	ID            string    `json:"id"`
	TaskID        string    `json:"task_id"`
	TaskTitle     string    `json:"task_title"`
	Status        string    `json:"status"`
	AgreedAmount  float64   `json:"agreed_amount"`
	Currency      string    `json:"currency"`
	CustomerEmail string    `json:"customer_email"`
	ExecutorEmail string    `json:"executor_email"`
	NDAAccepted   bool      `json:"nda_accepted"`
	NDARequired   bool      `json:"nda_required"`
	CreatedAt     time.Time `json:"created_at"`
}

type AdminStats struct {
	UsersTotal         int     `json:"users_total"`
	Customers          int     `json:"customers"`
	Executors          int     `json:"executors"`
	Admins             int     `json:"admins"`
	TasksTotal         int     `json:"tasks_total"`
	TasksPublished     int     `json:"tasks_published"`
	PilotsTotal        int     `json:"pilots_total"`
	PilotsAccepted     int     `json:"pilots_accepted"`
	MatchesTotal       int     `json:"matches_total"`
	TrustEventsTotal   int     `json:"trust_events_total"`
	DiagnosticsTotal   int     `json:"diagnostics_total"`
	DiagnosticsDone    int     `json:"diagnostics_completed"`
	CommissionRevenue  float64 `json:"commission_revenue"`
	CommissionCurrency string  `json:"commission_currency"`
}

type AdminVerificationExecutor struct {
	UserID             string    `json:"user_id"`
	Email              string    `json:"email"`
	Name               string    `json:"name"`
	LegalForm          string    `json:"legal_form,omitempty"`
	VerificationStatus string    `json:"verification_status"`
	LegalVerifyStatus  string    `json:"legal_verification_status"`
	Inn                string    `json:"inn,omitempty"`
	PortfolioURL       string    `json:"portfolio_url,omitempty"`
	SubmittedAt        time.Time `json:"submitted_at"`
}

type AdminVerificationCompany struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	OwnerEmail string    `json:"owner_email"`
	Inn        string    `json:"inn,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

type AdminVerificationQueue struct {
	Executors []AdminVerificationExecutor `json:"executors"`
	Companies []AdminVerificationCompany  `json:"companies"`
}

type ModerateUserInput struct {
	Action string `json:"action"`
}
