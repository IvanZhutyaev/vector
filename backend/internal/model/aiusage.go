package model

import "time"

type AIUsageLog struct {
	ID            string    `json:"id"`
	UserID        *string   `json:"user_id,omitempty"`
	ServiceType   string    `json:"service_type"`
	Provider      string    `json:"provider"`
	Model         string    `json:"model,omitempty"`
	Calls         int       `json:"calls"`
	InputTokens   *int      `json:"input_tokens,omitempty"`
	OutputTokens  *int      `json:"output_tokens,omitempty"`
	TotalTokens   *int      `json:"total_tokens,omitempty"`
	LatencyMs     *int      `json:"latency_ms,omitempty"`
	EstimatedCost *float64  `json:"estimated_cost,omitempty"`
	CostCurrency  string    `json:"cost_currency,omitempty"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

type AIUsageStats struct {
	TotalCalls   int64                 `json:"total_calls"`
	TotalTokens  int64                 `json:"total_tokens"`
	TotalLatency int64                 `json:"total_latency_ms"`
	TotalCost    float64               `json:"total_cost_rub"`
	ByProvider   []AIUsageProviderStat `json:"by_provider"`
	ByService    []AIUsageServiceStat  `json:"by_service"`
	Daily        []AIUsageDayStat      `json:"daily"`
}

type AIUsageServiceStat struct {
	ServiceType string  `json:"service_type"`
	Calls       int64   `json:"calls"`
	Tokens      int64   `json:"tokens"`
	Cost        float64 `json:"cost_rub"`
}

type AIUsageProviderStat struct {
	Provider string `json:"provider"`
	Model    string `json:"model,omitempty"`
	Calls    int64  `json:"calls"`
	Tokens   int64  `json:"tokens"`
}

type AIUsageDayStat struct {
	Day    string `json:"day"`
	Calls  int64  `json:"calls"`
	Tokens int64  `json:"tokens"`
}
