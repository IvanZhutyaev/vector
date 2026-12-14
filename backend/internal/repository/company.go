package repository

import (
	"context"
	"errors"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrCompanyNotFound = errors.New("company not found")

type CompanyRepository struct {
	db *pgxpool.Pool
}

func NewCompanyRepository(db *pgxpool.Pool) *CompanyRepository {
	return &CompanyRepository{db: db}
}

func (r *CompanyRepository) Create(ctx context.Context, c *model.Company) error {
	return r.db.QueryRow(ctx, `
		INSERT INTO companies (owner_id, name, industry, description, employee_count, website, inn, verification_status, business_context)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''), $8, COALESCE(NULLIF($9::text, ''), '{}')::jsonb)
		RETURNING id, created_at, updated_at
	`, c.OwnerID, c.Name, c.Industry, c.Description, c.EmployeeCount, c.Website, c.Inn, c.VerificationStatus, string(c.BusinessContext)).
		Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
}

func (r *CompanyRepository) GetByID(ctx context.Context, id string) (*model.Company, error) {
	if r.db == nil {
		return nil, errors.New("database is unavailable")
	}
	c := &model.Company{}
	err := r.db.QueryRow(ctx, `
		SELECT id, owner_id, name, industry, description, employee_count, COALESCE(website, '') AS website, COALESCE(inn, '') AS inn, verification_status, COALESCE(verification_note, '') AS verification_note, COALESCE(business_context, '{}'::jsonb) AS business_context, created_at, updated_at
		FROM companies WHERE id = $1
	`, id).Scan(&c.ID, &c.OwnerID, &c.Name, &c.Industry, &c.Description, &c.EmployeeCount, &c.Website, &c.Inn, &c.VerificationStatus, &c.VerificationNote, &c.BusinessContext, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrCompanyNotFound
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *CompanyRepository) GetByOwnerID(ctx context.Context, ownerID string) (*model.Company, error) {
	if r.db == nil {
		return nil, errors.New("database is unavailable")
	}
	c := &model.Company{}
	err := r.db.QueryRow(ctx, `
		SELECT id, owner_id, name, industry, description, employee_count, COALESCE(website, '') AS website, COALESCE(inn, '') AS inn, verification_status, COALESCE(verification_note, '') AS verification_note, COALESCE(business_context, '{}'::jsonb) AS business_context, created_at, updated_at
		FROM companies WHERE owner_id = $1 ORDER BY created_at, id LIMIT 1
	`, ownerID).Scan(&c.ID, &c.OwnerID, &c.Name, &c.Industry, &c.Description, &c.EmployeeCount, &c.Website, &c.Inn, &c.VerificationStatus, &c.VerificationNote, &c.BusinessContext, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrCompanyNotFound
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *CompanyRepository) Update(ctx context.Context, c *model.Company) error {
	return r.db.QueryRow(ctx, `
		UPDATE companies
		SET name = $1, industry = $2, description = $3, employee_count = $4, website = $5,
		    inn = NULLIF($6, ''), verification_status = $7, verification_note = NULLIF($8, ''),
		    business_context = COALESCE(NULLIF($9::text, ''), business_context), updated_at = NOW()
		WHERE id = $10
		RETURNING updated_at
	`, c.Name, c.Industry, c.Description, c.EmployeeCount, c.Website, c.Inn, c.VerificationStatus, c.VerificationNote, string(c.BusinessContext), c.ID).Scan(&c.UpdatedAt)
}

func (r *CompanyRepository) List(ctx context.Context, limit, offset int) ([]*model.Company, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, owner_id, name, industry, description, employee_count, COALESCE(website, '') AS website, COALESCE(inn, '') AS inn, verification_status, COALESCE(verification_note, '') AS verification_note, COALESCE(business_context, '{}'::jsonb) AS business_context, created_at, updated_at
		FROM companies ORDER BY created_at DESC LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*model.Company
	for rows.Next() {
		c := &model.Company{}
		if err := rows.Scan(&c.ID, &c.OwnerID, &c.Name, &c.Industry, &c.Description, &c.EmployeeCount, &c.Website, &c.Inn, &c.VerificationStatus, &c.VerificationNote, &c.BusinessContext, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, c)
	}
	return result, rows.Err()
}
