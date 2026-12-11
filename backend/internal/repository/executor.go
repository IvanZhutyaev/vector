package repository

import (
	"context"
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
		INSERT INTO executor_profiles (user_id, headline, description, experience_years, specialization, hourly_rate, availability, trust_score, verification_status, legal_form)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at, updated_at
	`, p.UserID, p.Headline, p.Description, p.ExperienceYears, p.Specialization, p.HourlyRate, p.Availability, p.TrustScore, p.VerificationStatus, p.LegalForm).
		Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
}

func (r *ExecutorRepository) GetByID(ctx context.Context, id string) (*model.ExecutorProfile, error) {
	p := &model.ExecutorProfile{}
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, headline, description, experience_years, specialization, hourly_rate, availability, trust_score, verification_status, legal_form, legal_verification_status, created_at, updated_at
		FROM executor_profiles WHERE id = $1
	`, id).Scan(&p.ID, &p.UserID, &p.Headline, &p.Description, &p.ExperienceYears, &p.Specialization, &p.HourlyRate, &p.Availability, &p.TrustScore, &p.VerificationStatus, &p.LegalForm, &p.LegalVerificationStatus, &p.CreatedAt, &p.UpdatedAt)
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
		SELECT id, user_id, headline, description, experience_years, specialization, hourly_rate, availability, trust_score, verification_status, legal_form, legal_verification_status, created_at, updated_at
		FROM executor_profiles WHERE user_id = $1
	`, userID).Scan(&p.ID, &p.UserID, &p.Headline, &p.Description, &p.ExperienceYears, &p.Specialization, &p.HourlyRate, &p.Availability, &p.TrustScore, &p.VerificationStatus, &p.LegalForm, &p.LegalVerificationStatus, &p.CreatedAt, &p.UpdatedAt)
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
		SET headline = $1, description = $2, experience_years = $3, specialization = $4, hourly_rate = $5, availability = $6, legal_form = $7, updated_at = NOW()
		WHERE id = $8
		RETURNING updated_at
	`, p.Headline, p.Description, p.ExperienceYears, p.Specialization, p.HourlyRate, p.Availability, p.LegalForm, p.ID).Scan(&p.UpdatedAt)
}

func (r *ExecutorRepository) List(ctx context.Context, limit, offset int) ([]*model.ExecutorProfile, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, headline, description, experience_years, specialization, hourly_rate, availability, trust_score, verification_status, legal_form, legal_verification_status, created_at, updated_at
		FROM executor_profiles ORDER BY created_at DESC LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*model.ExecutorProfile
	for rows.Next() {
		p := &model.ExecutorProfile{}
		if err := rows.Scan(&p.ID, &p.UserID, &p.Headline, &p.Description, &p.ExperienceYears, &p.Specialization, &p.HourlyRate, &p.Availability, &p.TrustScore, &p.VerificationStatus, &p.LegalForm, &p.LegalVerificationStatus, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, rows.Err()
}
