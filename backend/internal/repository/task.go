package repository

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrDraftConflict = errors.New("Модель изменилась или этот черновик уже создан. Проверьте раздел «Запросы» и повторите вопрос по свежим данным.")
	ErrTaskNotFound  = errors.New("task not found")
	ErrTaskState     = errors.New("task is not in the required state")
	ErrTaskForbidden = errors.New("task belongs to another user")
)

type TaskRepository struct {
	db *pgxpool.Pool
}

func NewTaskRepository(db *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{db: db}
}

type taskWriter interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func (r *TaskRepository) Create(ctx context.Context, task *model.Task, origin *model.CopilotOrigin) error {
	if r.db == nil {
		return errors.New("database is unavailable")
	}
	if origin == nil {
		return insertTask(ctx, r.db, task, nil)
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// Serialize with the document replacement and model revision transactions.
	var version, revision, count int
	err = tx.QueryRow(ctx, `SELECT version FROM knowledge_documents
     WHERE id::text=$1 AND owner_id=$2 AND company_id=$3 FOR UPDATE`, origin.DocumentID, task.CustomerID, task.CompanyID).Scan(&version)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrTaskNotFound
	}
	if err != nil {
		return err
	}
	if version != origin.Version {
		return ErrDraftConflict
	}
	err = tx.QueryRow(ctx, `SELECT revision,jsonb_array_length(processes) FROM process_models
      WHERE document_id=$1 AND document_version=$2 ORDER BY revision DESC LIMIT 1`, origin.DocumentID, version).Scan(&revision, &count)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrDraftConflict
	}
	if err != nil {
		return err
	}
	if revision != origin.Revision || origin.Position > count {
		return ErrDraftConflict
	}
	content, err := json.Marshal(task)
	if err != nil {
		return err
	}
	stamp := struct {
		*model.CopilotOrigin
		Fingerprint [32]byte `json:"fingerprint"`
	}{origin, sha256.Sum256(content)}
	if err = insertTask(ctx, tx, task, stamp); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrDraftConflict
		}
		return err
	}
	return tx.Commit(ctx)
}

func insertTask(ctx context.Context, db taskWriter, task *model.Task, origin any) error {
	kpiData := task.KPIData
	if len(kpiData) == 0 {
		kpiData = json.RawMessage(`[]`)
	}
	return db.QueryRow(ctx, `
		INSERT INTO tasks (
			customer_id, company_id, title, description, category, industry,
			required_skills, technologies, required_legal_forms, budget_min, budget_max, currency,
			deadline, complexity, kpi_data, is_microtask, status, copilot_origin
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15::jsonb, $16, $17, $18::jsonb)
		ON CONFLICT (customer_id, copilot_origin) WHERE copilot_origin IS NOT NULL DO NOTHING
		RETURNING id, created_at, updated_at
	`,
		task.CustomerID, task.CompanyID, task.Title, task.Description, task.Category, task.Industry,
		task.RequiredSkills, task.Technologies, task.RequiredLegalForms, task.BudgetMin, task.BudgetMax, task.Currency,
		task.Deadline, task.Complexity, []byte(kpiData), task.IsMicrotask, task.Status, origin,
	).Scan(&task.ID, &task.CreatedAt, &task.UpdatedAt)
}

func (r *TaskRepository) GetByID(ctx context.Context, id string) (*model.Task, error) {
	if r.db == nil {
		return nil, errors.New("database is unavailable")
	}
	task, err := scanTask(r.db.QueryRow(ctx, `
		SELECT id, customer_id, company_id, COALESCE(assigned_executor_id::text, ''), title, description, category, industry,
		       required_skills, technologies, required_legal_forms, budget_min, budget_max, currency,
		       deadline, complexity, kpi_data, is_microtask, status, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrTaskNotFound
	}
	if err != nil {
		return nil, err
	}
	return task, nil
}

func (r *TaskRepository) ListVisible(ctx context.Context, userID string, filter model.TaskListFilter) ([]*model.Task, int64, error) {
	if r.db == nil {
		return nil, 0, errors.New("database is unavailable")
	}
	var total int64
	if err := r.db.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM tasks
		WHERE (customer_id = $1 OR status IN ('PUBLISHED', 'MATCHING', 'IN_REVIEW')
		       OR assigned_executor_id IN (SELECT id FROM executor_profiles WHERE user_id = $1))
		  AND ($2 = '' OR status = $2)
		  AND ($3 = '' OR industry = $3)
		  AND ($4 = '' OR category = $4)
	`, userID, filter.Status, filter.Industry, filter.Category).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, customer_id, company_id, COALESCE(assigned_executor_id::text, ''), title, description, category, industry,
		       required_skills, technologies, required_legal_forms, budget_min, budget_max, currency,
		       deadline, complexity, kpi_data, is_microtask, status, created_at, updated_at
		FROM tasks
		WHERE (customer_id = $1 OR status IN ('PUBLISHED', 'MATCHING', 'IN_REVIEW')
		       OR assigned_executor_id IN (SELECT id FROM executor_profiles WHERE user_id = $1))
		  AND ($2 = '' OR status = $2)
		  AND ($3 = '' OR industry = $3)
		  AND ($4 = '' OR category = $4)
		ORDER BY created_at DESC, id DESC
		LIMIT $5 OFFSET $6
	`, userID, filter.Status, filter.Industry, filter.Category, filter.Limit, filter.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	tasks := make([]*model.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, 0, err
		}
		tasks = append(tasks, task)
	}
	return tasks, total, rows.Err()
}

func (r *TaskRepository) UpdateDraft(ctx context.Context, task *model.Task) error {
	if r.db == nil {
		return errors.New("database is unavailable")
	}
	command, err := r.db.Exec(ctx, `
		UPDATE tasks
		SET title = $2,
		    description = $3,
		    category = $4,
		    industry = $5,
		    required_skills = $6,
		    technologies = $7,
		    required_legal_forms = $8,
		    budget_min = $9,
		    budget_max = $10,
		    currency = $11,
		    deadline = $12,
		    complexity = $13,
		    kpi_data = $14::jsonb, status = $15,
		    updated_at = NOW()
		WHERE id = $1 AND status = 'DRAFT' AND updated_at = $16 AND customer_id = $17
	`, task.ID, task.Title, task.Description, task.Category, task.Industry,
		task.RequiredSkills, task.Technologies, task.RequiredLegalForms, task.BudgetMin, task.BudgetMax,
		task.Currency, task.Deadline, task.Complexity, []byte(task.KPIData), task.Status, task.UpdatedAt, task.CustomerID)
	if err != nil {
		return err
	}
	if command.RowsAffected() == 0 {
		return ErrTaskState
	}
	return nil
}

func (r *TaskRepository) Transition(ctx context.Context, id string, from, to model.TaskStatus) error {
	if r.db == nil {
		return errors.New("database is unavailable")
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	command, err := tx.Exec(ctx, `
		UPDATE tasks
		SET status = $3, updated_at = NOW()
		WHERE id = $1 AND status = $2
	`, id, from, to)
	if err != nil {
		return err
	}
	if command.RowsAffected() == 0 {
		return ErrTaskState
	}
	if to == model.TaskStatusCancelled {
		if _, err := tx.Exec(ctx, `
			UPDATE matches SET closed_at = COALESCE(closed_at, NOW())
			WHERE task_id = $1 AND status IN ('INVITED', 'ACCEPTED')
		`, id); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *TaskRepository) CanExecutorView(ctx context.Context, taskID, userID string) (bool, error) {
	var allowed bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM matches m
			JOIN executor_profiles ep ON ep.id = m.executor_id
			WHERE m.task_id = $1 AND ep.user_id = $2
			  AND m.status IN ('INVITED', 'ACCEPTED', 'SELECTED')
		)
	`, taskID, userID).Scan(&allowed)
	return allowed, err
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(row taskScanner) (*model.Task, error) {
	task := &model.Task{}
	var kpiData []byte
	var assignedExecutorID string
	err := row.Scan(
		&task.ID, &task.CustomerID, &task.CompanyID, &assignedExecutorID, &task.Title, &task.Description, &task.Category, &task.Industry,
		&task.RequiredSkills, &task.Technologies, &task.RequiredLegalForms, &task.BudgetMin, &task.BudgetMax, &task.Currency,
		&task.Deadline, &task.Complexity, &kpiData, &task.IsMicrotask, &task.Status, &task.CreatedAt, &task.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if assignedExecutorID != "" {
		task.AssignedExecutorID = &assignedExecutorID
	}
	task.KPIData = append(json.RawMessage(nil), kpiData...)
	return task, nil
}

type lockedTask struct {
	id, customerID string
	status         model.TaskStatus
}

// Lock the parent before a match or pilot. Authorization and transitions must
// use the state observed after any concurrent writer has committed.
func lockTask(ctx context.Context, tx pgx.Tx, id string) (lockedTask, error) {
	t := lockedTask{id: id}
	err := tx.QueryRow(ctx, `SELECT customer_id, status FROM tasks WHERE id = $1 FOR UPDATE`, id).Scan(&t.customerID, &t.status)
	if errors.Is(err, pgx.ErrNoRows) {
		return lockedTask{}, ErrTaskNotFound
	}
	return t, err
}
