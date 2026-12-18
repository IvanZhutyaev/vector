package repository

import (
	"context"
	"errors"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AdminRepository struct {
	db *pgxpool.Pool
}

func NewAdminRepository(db *pgxpool.Pool) *AdminRepository {
	return &AdminRepository{db: db}
}

func (r *AdminRepository) ListUsers(ctx context.Context, role, status string, limit, offset int) ([]model.AdminUserView, int64, error) {
	var total int64
	if err := r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM users
		WHERE ($1 = '' OR role = $1) AND ($2 = '' OR status = $2)
	`, role, status).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, email, first_name, last_name, role, status, created_at
		FROM users
		WHERE ($1 = '' OR role = $1) AND ($2 = '' OR status = $2)
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4
	`, role, status, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	users := make([]model.AdminUserView, 0)
	for rows.Next() {
		var u model.AdminUserView
		if err := rows.Scan(&u.ID, &u.Email, &u.FirstName, &u.LastName, &u.Role, &u.Status, &u.CreatedAt); err != nil {
			return nil, 0, err
		}
		users = append(users, u)
	}
	return users, total, rows.Err()
}

func (r *AdminRepository) ListTasks(ctx context.Context, limit, offset int) ([]model.AdminTaskView, int64, error) {
	var total int64
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM tasks`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Query(ctx, `
		SELECT t.id, t.title, t.status, t.category, t.industry, u.email,
		       t.budget_min::float8, t.budget_max::float8, t.currency, t.created_at
		FROM tasks t
		JOIN users u ON u.id = t.customer_id
		ORDER BY t.created_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	tasks := make([]model.AdminTaskView, 0)
	for rows.Next() {
		var t model.AdminTaskView
		if err := rows.Scan(&t.ID, &t.Title, &t.Status, &t.Category, &t.Industry, &t.CustomerEmail,
			&t.BudgetMin, &t.BudgetMax, &t.Currency, &t.CreatedAt); err != nil {
			return nil, 0, err
		}
		tasks = append(tasks, t)
	}
	return tasks, total, rows.Err()
}

func (r *AdminRepository) ListPilots(ctx context.Context, limit, offset int) ([]model.AdminPilotView, int64, error) {
	var total int64
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM pilots`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Query(ctx, `
		SELECT p.id, p.task_id, t.title, p.status, p.agreed_amount::float8, p.currency,
		       cu.email, eu.email, p.nda_accepted, p.nda_required, p.created_at
		FROM pilots p
		JOIN tasks t ON t.id = p.task_id
		JOIN users cu ON cu.id = t.customer_id
		JOIN executor_profiles ep ON ep.id = p.executor_id
		JOIN users eu ON eu.id = ep.user_id
		ORDER BY p.created_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	pilots := make([]model.AdminPilotView, 0)
	for rows.Next() {
		var p model.AdminPilotView
		if err := rows.Scan(&p.ID, &p.TaskID, &p.TaskTitle, &p.Status, &p.AgreedAmount, &p.Currency,
			&p.CustomerEmail, &p.ExecutorEmail, &p.NDAAccepted, &p.NDARequired, &p.CreatedAt); err != nil {
			return nil, 0, err
		}
		pilots = append(pilots, p)
	}
	return pilots, total, rows.Err()
}

func (r *AdminRepository) Stats(ctx context.Context) (*model.AdminStats, error) {
	stats := &model.AdminStats{}
	err := r.db.QueryRow(ctx, `
		SELECT
		    (SELECT COUNT(*) FROM users),
		    (SELECT COUNT(*) FROM users WHERE role = 'customer'),
		    (SELECT COUNT(*) FROM users WHERE role = 'executor'),
		    (SELECT COUNT(*) FROM users WHERE role = 'admin'),
		    (SELECT COUNT(*) FROM tasks),
		    (SELECT COUNT(*) FROM tasks WHERE status <> 'DRAFT'),
		    (SELECT COUNT(*) FROM pilots),
		    (SELECT COUNT(*) FROM pilots WHERE status = 'ACCEPTED'),
		    (SELECT COUNT(*) FROM matches),
		    (SELECT COUNT(*) FROM trust_events),
		    (SELECT COUNT(*) FROM diagnostics),
		    (SELECT COUNT(*) FROM diagnostics WHERE status = 'COMPLETED'),
		    (SELECT COALESCE(SUM(e.commission_amount),0) FROM simulated_escrows e WHERE e.status = 'RELEASED')
	`).Scan(
		&stats.UsersTotal, &stats.Customers, &stats.Executors, &stats.Admins,
		&stats.TasksTotal, &stats.TasksPublished,
		&stats.PilotsTotal, &stats.PilotsAccepted,
		&stats.MatchesTotal, &stats.TrustEventsTotal, &stats.DiagnosticsTotal,
		&stats.DiagnosticsDone, &stats.CommissionRevenue,
	)
	stats.CommissionCurrency = "RUB"
	return stats, err
}

func (r *AdminRepository) SetUserStatus(ctx context.Context, userID, status string) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		// Serialize with WithAccount. Also clear legacy sessions on unblock.
		var previous string
		err := tx.QueryRow(ctx, "SELECT status FROM users WHERE id=$1 FOR UPDATE", userID).Scan(&previous)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUserNotFound
		}
		if err != nil {
			return err
		}
		if previous != model.StatusActive || status != model.StatusActive {
			if _, err := tx.Exec(ctx, "UPDATE refresh_tokens SET revoked_at=now() WHERE user_id=$1 AND revoked_at IS NULL", userID); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, "UPDATE users SET status=$2,updated_at=now() WHERE id=$1", userID, status)
		return err
	})
}

func (r *AdminRepository) SetExecutorVerification(ctx context.Context, userID, status string) error {
	command, err := r.db.Exec(ctx, `
		UPDATE executor_profiles
		SET verification_status = $2, legal_verification_status = $2, updated_at = NOW()
		WHERE user_id = $1
	`, userID, status)
	if err != nil {
		return err
	}
	if command.RowsAffected() == 0 {
		return ErrExecutorNotFound
	}
	return nil
}

func (r *AdminRepository) ListPendingExecutors(ctx context.Context) ([]model.AdminVerificationExecutor, error) {
	rows, err := r.db.Query(ctx, `
		SELECT u.id, u.email,
		       TRIM(BOTH ' ' FROM CONCAT_WS(' ', u.first_name, u.last_name)),
		       COALESCE(ep.legal_form, ''), ep.verification_status, ep.legal_verification_status,
		       COALESCE(ep.inn, ''), COALESCE(ep.portfolio_url, ''), ep.updated_at
		FROM executor_profiles ep
		JOIN users u ON u.id = ep.user_id
		WHERE ep.verification_status = 'pending' OR ep.legal_verification_status = 'pending'
		ORDER BY ep.updated_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]model.AdminVerificationExecutor, 0)
	for rows.Next() {
		var item model.AdminVerificationExecutor
		if err := rows.Scan(&item.UserID, &item.Email, &item.Name, &item.LegalForm,
			&item.VerificationStatus, &item.LegalVerifyStatus, &item.Inn, &item.PortfolioURL, &item.SubmittedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *AdminRepository) ListPendingCompanies(ctx context.Context) ([]model.AdminVerificationCompany, error) {
	rows, err := r.db.Query(ctx, `
		SELECT c.id, c.name, u.email, COALESCE(c.inn, ''), c.created_at
		FROM companies c
		JOIN users u ON u.id = c.owner_id
		WHERE c.verification_status = 'pending'
		ORDER BY c.created_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]model.AdminVerificationCompany, 0)
	for rows.Next() {
		var item model.AdminVerificationCompany
		if err := rows.Scan(&item.ID, &item.Name, &item.OwnerEmail, &item.Inn, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *AdminRepository) SetCompanyVerification(ctx context.Context, companyID, status, note string) (string, error) {
	var ownerID string
	err := r.db.QueryRow(ctx, `
		UPDATE companies
		SET verification_status = $2, verification_note = NULLIF($3, ''), updated_at = NOW()
		WHERE id = $1
		RETURNING owner_id
	`, companyID, status, note).Scan(&ownerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrCompanyNotFound
	}
	if err != nil {
		return "", err
	}
	return ownerID, nil
}

var ErrAdminForbidden = errors.New("admin role is required")
