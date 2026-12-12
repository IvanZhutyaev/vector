package repository

import (
	"context"
	"errors"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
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
	command, err := r.db.Exec(ctx, `
		UPDATE users SET status = $2, updated_at = NOW() WHERE id = $1
	`, userID, status)
	if err != nil {
		return err
	}
	if command.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (r *AdminRepository) SetExecutorVerification(ctx context.Context, userID, status string) error {
	command, err := r.db.Exec(ctx, `
		UPDATE executor_profiles SET verification_status = $2, updated_at = NOW()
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

var ErrAdminForbidden = errors.New("admin role is required")
