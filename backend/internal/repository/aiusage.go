package repository

import (
	"context"
	"time"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AIUsageRepository struct {
	db *pgxpool.Pool
}

func NewAIUsageRepository(db *pgxpool.Pool) *AIUsageRepository {
	return &AIUsageRepository{db: db}
}

func (r *AIUsageRepository) Insert(ctx context.Context, log *model.AIUsageLog) error {
	return r.db.QueryRow(ctx, `
		INSERT INTO ai_usage_logs
			(user_id, service_type, provider, model, calls,
			 input_tokens, output_tokens, total_tokens, latency_ms, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at
	`, log.UserID, log.ServiceType, log.Provider, log.Model, log.Calls,
		log.InputTokens, log.OutputTokens, log.TotalTokens, log.LatencyMs, log.Status,
	).Scan(&log.ID, &log.CreatedAt)
}

func (r *AIUsageRepository) ListRecent(ctx context.Context, limit int) ([]*model.AIUsageLog, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, service_type, provider, model, calls,
		       input_tokens, output_tokens, total_tokens, latency_ms, status, created_at
		FROM ai_usage_logs
		ORDER BY created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	logs := make([]*model.AIUsageLog, 0)
	for rows.Next() {
		var log model.AIUsageLog
		if err := rows.Scan(&log.ID, &log.UserID, &log.ServiceType, &log.Provider, &log.Model,
			&log.Calls, &log.InputTokens, &log.OutputTokens, &log.TotalTokens,
			&log.LatencyMs, &log.Status, &log.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, &log)
	}
	return logs, rows.Err()
}

func (r *AIUsageRepository) Stats(ctx context.Context, days int) (*model.AIUsageStats, error) {
	if days <= 0 || days > 365 {
		days = 30
	}
	since := time.Now().AddDate(0, 0, -days)
	stats := &model.AIUsageStats{ByProvider: []model.AIUsageProviderStat{}, Daily: []model.AIUsageDayStat{}}

	if err := r.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(calls),0), COALESCE(SUM(total_tokens),0), COALESCE(SUM(latency_ms),0)
		FROM ai_usage_logs WHERE created_at >= $1
	`, since).Scan(&stats.TotalCalls, &stats.TotalTokens, &stats.TotalLatency); err != nil {
		return nil, err
	}

	providerRows, err := r.db.Query(ctx, `
		SELECT provider, COALESCE(model,''), SUM(calls), COALESCE(SUM(total_tokens),0)
		FROM ai_usage_logs WHERE created_at >= $1
		GROUP BY provider, model ORDER BY SUM(calls) DESC
	`, since)
	if err != nil {
		return nil, err
	}
	defer providerRows.Close()
	for providerRows.Next() {
		var stat model.AIUsageProviderStat
		if err := providerRows.Scan(&stat.Provider, &stat.Model, &stat.Calls, &stat.Tokens); err != nil {
			return nil, err
		}
		stats.ByProvider = append(stats.ByProvider, stat)
	}
	if err := providerRows.Err(); err != nil {
		return nil, err
	}

	dailyRows, err := r.db.Query(ctx, `
		SELECT to_char(created_at::date, 'YYYY-MM-DD'), SUM(calls), COALESCE(SUM(total_tokens),0)
		FROM ai_usage_logs WHERE created_at >= $1
		GROUP BY created_at::date ORDER BY created_at::date
	`, since)
	if err != nil {
		return nil, err
	}
	defer dailyRows.Close()
	for dailyRows.Next() {
		var stat model.AIUsageDayStat
		if err := dailyRows.Scan(&stat.Day, &stat.Calls, &stat.Tokens); err != nil {
			return nil, err
		}
		stats.Daily = append(stats.Daily, stat)
	}
	return stats, dailyRows.Err()
}
