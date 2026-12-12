package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrExecutorNotFound = errors.New("executor not found")

type ExecutorRepository struct {
	db *pgxpool.Pool
}

func NewExecutorRepository(db *pgxpool.Pool) *ExecutorRepository {
	return &ExecutorRepository{db: db}
}

func (r *ExecutorRepository) Create(ctx context.Context, p *model.ExecutorProfile) error {
	return r.db.QueryRow(ctx, `
		INSERT INTO executor_profiles (user_id, headline, description, experience_years, specialization, hourly_rate, availability, trust_score, verification_status, legal_form, level, mentor_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id, created_at, updated_at
	`, p.UserID, p.Headline, p.Description, p.ExperienceYears, p.Specialization, p.HourlyRate, p.Availability, p.StoredTrustScore, p.VerificationStatus, p.LegalForm, p.Level, p.MentorID).
		Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
}

func (r *ExecutorRepository) GetByID(ctx context.Context, id string) (*model.ExecutorProfile, error) {
	p := &model.ExecutorProfile{}
	err := r.db.QueryRow(ctx, `
		SELECT ep.id, ep.user_id, ep.headline, ep.description, ep.experience_years, ep.specialization,
		       ep.hourly_rate, ep.availability, ep.trust_score, ep.verification_status, ep.legal_form,
		       ep.legal_verification_status, ep.level, ep.mentor_id,
		       COALESCE(ep.inn, '') AS inn, COALESCE(ep.portfolio_url, '') AS portfolio_url,
		       (SELECT COUNT(*) FROM trust_events te WHERE te.executor_id = ep.id),
		       ep.created_at, ep.updated_at
		FROM executor_profiles ep WHERE ep.id = $1
	`, id).Scan(&p.ID, &p.UserID, &p.Headline, &p.Description, &p.ExperienceYears, &p.Specialization, &p.HourlyRate, &p.Availability, &p.StoredTrustScore, &p.VerificationStatus, &p.LegalForm, &p.LegalVerificationStatus, &p.Level, &p.MentorID, &p.Inn, &p.PortfolioURL, &p.ConfirmedPilotCount, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrExecutorNotFound
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *ExecutorRepository) GetByUserID(ctx context.Context, userID string) (*model.ExecutorProfile, error) {
	p := &model.ExecutorProfile{}
	err := r.db.QueryRow(ctx, `
		SELECT ep.id, ep.user_id, ep.headline, ep.description, ep.experience_years, ep.specialization,
		       ep.hourly_rate, ep.availability, ep.trust_score, ep.verification_status, ep.legal_form,
		       ep.legal_verification_status, ep.level, ep.mentor_id,
		       COALESCE(ep.inn, '') AS inn, COALESCE(ep.portfolio_url, '') AS portfolio_url,
		       (SELECT COUNT(*) FROM trust_events te WHERE te.executor_id = ep.id),
		       ep.created_at, ep.updated_at
		FROM executor_profiles ep WHERE ep.user_id = $1
	`, userID).Scan(&p.ID, &p.UserID, &p.Headline, &p.Description, &p.ExperienceYears, &p.Specialization, &p.HourlyRate, &p.Availability, &p.StoredTrustScore, &p.VerificationStatus, &p.LegalForm, &p.LegalVerificationStatus, &p.Level, &p.MentorID, &p.Inn, &p.PortfolioURL, &p.ConfirmedPilotCount, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrExecutorNotFound
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *ExecutorRepository) Update(ctx context.Context, p *model.ExecutorProfile) error {
	return r.db.QueryRow(ctx, `
		UPDATE executor_profiles
		SET headline = $1, description = $2, experience_years = $3, specialization = $4, hourly_rate = $5, availability = $6, legal_form = $7, level = $9, mentor_id = $10, updated_at = NOW()
		WHERE id = $8
		RETURNING updated_at
	`, p.Headline, p.Description, p.ExperienceYears, p.Specialization, p.HourlyRate, p.Availability, p.LegalForm, p.ID, p.Level, p.MentorID).Scan(&p.UpdatedAt)
}

func (r *ExecutorRepository) List(ctx context.Context, limit, offset int) ([]*model.ExecutorProfile, error) {
	rows, err := r.db.Query(ctx, `
		SELECT ep.id, ep.user_id, ep.headline, ep.description, ep.experience_years, ep.specialization,
		       ep.hourly_rate, ep.availability, ep.trust_score, ep.verification_status, ep.legal_form,
		       ep.legal_verification_status, ep.level, ep.mentor_id,
		       COALESCE(ep.inn, '') AS inn, COALESCE(ep.portfolio_url, '') AS portfolio_url,
		       (SELECT COUNT(*) FROM trust_events te WHERE te.executor_id = ep.id),
		       ep.created_at, ep.updated_at
		FROM executor_profiles ep ORDER BY ep.created_at DESC LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*model.ExecutorProfile
	for rows.Next() {
		p := &model.ExecutorProfile{}
		if err := rows.Scan(&p.ID, &p.UserID, &p.Headline, &p.Description, &p.ExperienceYears, &p.Specialization, &p.HourlyRate, &p.Availability, &p.StoredTrustScore, &p.VerificationStatus, &p.LegalForm, &p.LegalVerificationStatus, &p.Level, &p.MentorID, &p.Inn, &p.PortfolioURL, &p.ConfirmedPilotCount, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, rows.Err()
}

func (r *ExecutorRepository) GetTrustSummary(ctx context.Context, userID string) (*model.ExecutorTrustSummary, error) {
	summary := &model.ExecutorTrustSummary{Events: make([]model.TrustEvent, 0)}
	var eventsJSON []byte
	err := r.db.QueryRow(ctx, `
		SELECT
		    (SELECT COUNT(*)
		     FROM trust_events te
		     JOIN executor_profiles ep ON ep.id = te.executor_id
		     WHERE ep.user_id = $1),
		    COALESCE((
		        SELECT jsonb_agg(to_jsonb(recent) ORDER BY recent.created_at DESC)
		        FROM (
		            SELECT te.id, te.pilot_id, te.task_id, te.event_type, te.event_data, te.created_at
		            FROM trust_events te
		            JOIN executor_profiles ep ON ep.id = te.executor_id
		            WHERE ep.user_id = $1
		            ORDER BY te.created_at DESC, te.id DESC
		            LIMIT $2
		        ) recent
		    ), '[]'::jsonb)
		FROM executor_profiles
		WHERE user_id = $1
	`, userID, model.TrustEventHistoryLimit).Scan(&summary.ConfirmedPilotCount, &eventsJSON)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrExecutorNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(eventsJSON, &summary.Events); err != nil {
		return nil, err
	}
	summary.EventsTruncated = summary.ConfirmedPilotCount > len(summary.Events)
	return summary, nil
}

func (r *ExecutorRepository) GetTrustSummaryByProfileID(ctx context.Context, profileID string, limit int) (*model.ExecutorTrustSummary, error) {
	summary := &model.ExecutorTrustSummary{Events: make([]model.TrustEvent, 0)}
	var eventsJSON []byte
	err := r.db.QueryRow(ctx, `
		SELECT
		    (SELECT COUNT(*) FROM trust_events te WHERE te.executor_id = $1::uuid),
		    COALESCE((
		        SELECT jsonb_agg(to_jsonb(recent) ORDER BY recent.created_at DESC)
		        FROM (
		            SELECT te.id, te.pilot_id, te.task_id, te.event_type, te.event_data, te.created_at
		            FROM trust_events te
		            WHERE te.executor_id = $1::uuid
		            ORDER BY te.created_at DESC, te.id DESC
		            LIMIT $2
		        ) recent
		    ), '[]'::jsonb)
	`, profileID, limit).Scan(&summary.ConfirmedPilotCount, &eventsJSON)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrExecutorNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(eventsJSON, &summary.Events); err != nil {
		return nil, err
	}
	summary.EventsTruncated = summary.ConfirmedPilotCount > len(summary.Events)
	return summary, nil
}

func (r *ExecutorRepository) SubmitVerification(ctx context.Context, userID string, legalForm, inn, portfolioURL *string) error {
	command, err := r.db.Exec(ctx, `
		UPDATE executor_profiles
		SET verification_status = 'pending',
		    legal_verification_status = 'pending',
		    legal_form = COALESCE($2, legal_form),
		    inn = COALESCE($3, inn),
		    portfolio_url = COALESCE($4, portfolio_url),
		    updated_at = NOW()
		WHERE user_id = $1
	`, userID, legalForm, inn, portfolioURL)
	if err != nil {
		return err
	}
	if command.RowsAffected() == 0 {
		return ErrExecutorNotFound
	}
	return nil
}
