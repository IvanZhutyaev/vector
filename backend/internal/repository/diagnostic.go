package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrDiagnosticNotFound = errors.New("diagnostic not found")
	ErrDiagnosticState    = errors.New("diagnostic is not in progress")
)

type DiagnosticRepository struct {
	db *pgxpool.Pool
}

func NewDiagnosticRepository(db *pgxpool.Pool) *DiagnosticRepository {
	return &DiagnosticRepository{db: db}
}

func (r *DiagnosticRepository) Create(ctx context.Context, d *model.Diagnostic) error {
	if r.db == nil {
		return errors.New("database is unavailable")
	}
	contextJSON, err := json.Marshal(d.BusinessContext)
	if err != nil {
		return err
	}
	if d.BusinessContext == nil {
		contextJSON = []byte(`{}`)
	}
	return r.db.QueryRow(ctx, `
		INSERT INTO diagnostics (company_id, user_id, status, business_context, ai_source)
		VALUES ($1, $2, $3, $4::jsonb, $5)
		RETURNING id, created_at, updated_at
	`, d.CompanyID, d.UserID, d.Status, contextJSON, d.AISource).
		Scan(&d.ID, &d.CreatedAt, &d.UpdatedAt)
}

func (r *DiagnosticRepository) GetByID(ctx context.Context, id string) (*model.Diagnostic, error) {
	if r.db == nil {
		return nil, errors.New("database is unavailable")
	}
	d := &model.Diagnostic{}
	var status string
	var contextJSON, resultJSON, taskJSON []byte
	err := r.db.QueryRow(ctx, `
		SELECT id, company_id, user_id, status, business_context, result_data, task_draft,
		       ai_source, created_at, updated_at, completed_at
		FROM diagnostics
		WHERE id = $1
	`, id).Scan(
		&d.ID, &d.CompanyID, &d.UserID, &status, &contextJSON, &resultJSON, &taskJSON,
		&d.AISource, &d.CreatedAt, &d.UpdatedAt, &d.CompletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrDiagnosticNotFound
	}
	if err != nil {
		return nil, err
	}
	d.Status = model.DiagnosticStatus(status)
	d.BusinessContext = copyRawMessage(contextJSON)
	d.ResultData = copyRawMessage(resultJSON)
	d.TaskDraft = copyRawMessage(taskJSON)
	return d, nil
}

func (r *DiagnosticRepository) ListByUser(ctx context.Context, userID string, limit, offset int) ([]*model.Diagnostic, error) {
	if r.db == nil {
		return nil, errors.New("database is unavailable")
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, company_id, user_id, status, business_context, result_data, task_draft,
		       ai_source, created_at, updated_at, completed_at
		FROM diagnostics
		WHERE user_id = $1
		ORDER BY created_at DESC, id
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []*model.Diagnostic{}
	for rows.Next() {
		d, err := scanDiagnostic(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, d)
	}
	return result, rows.Err()
}

// AppendTurn saves the pair together, only if the AI saw the latest history.
// The row lock is held for the writes, never across an AI call.
func (r *DiagnosticRepository) AppendTurn(ctx context.Context, user, reply *model.DiagnosticMessage, expected int) error {
	if r.db == nil {
		return errors.New("database is unavailable")
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := lockHistory(ctx, tx, user.DiagnosticID, expected); err != nil {
		return err
	}
	for _, m := range []*model.DiagnosticMessage{user, reply} {
		err = tx.QueryRow(ctx, `
          INSERT INTO diagnostic_messages (diagnostic_id, sender_type, content, metadata, created_at)
          VALUES ($1, $2, $3, $4::jsonb, clock_timestamp())
          RETURNING id, created_at
        `, user.DiagnosticID, m.SenderType, m.Content, []byte(m.Metadata)).Scan(&m.ID, &m.CreatedAt)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func lockHistory(ctx context.Context, tx pgx.Tx, id string, expected int) error {
	var status string
	if err := tx.QueryRow(ctx, `SELECT status FROM diagnostics WHERE id=$1 FOR UPDATE`, id).Scan(&status); err != nil {
		return err
	}
	var count int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM diagnostic_messages WHERE diagnostic_id=$1`, id).Scan(&count); err != nil {
		return err
	}
	if count != expected || status != string(model.DiagnosticInProgress) {
		return ErrDiagnosticState
	}
	return nil
}

func (r *DiagnosticRepository) ListMessages(ctx context.Context, diagnosticID string) ([]*model.DiagnosticMessage, error) {
	if r.db == nil {
		return nil, errors.New("database is unavailable")
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, diagnostic_id, sender_type, content, metadata, created_at
		FROM diagnostic_messages
		WHERE diagnostic_id = $1
		ORDER BY created_at ASC
	`, diagnosticID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []*model.DiagnosticMessage{}
	for rows.Next() {
		m := &model.DiagnosticMessage{}
		var metadata []byte
		if err := rows.Scan(&m.ID, &m.DiagnosticID, &m.SenderType, &m.Content, &metadata, &m.CreatedAt); err != nil {
			return nil, err
		}
		m.Metadata = copyRawMessage(metadata)
		result = append(result, m)
	}
	return result, rows.Err()
}

func (r *DiagnosticRepository) Complete(ctx context.Context, id string, resultData, taskDraft json.RawMessage, aiSource string, expected int) error {
	if r.db == nil {
		return errors.New("database is unavailable")
	}
	if len(resultData) == 0 {
		resultData = json.RawMessage(`{}`)
	}
	if len(taskDraft) == 0 {
		taskDraft = json.RawMessage(`{}`)
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := lockHistory(ctx, tx, id, expected); err != nil {
		return err
	}
	command, err := tx.Exec(ctx, `
		UPDATE diagnostics
		SET status = 'COMPLETED',
		    result_data = $2::jsonb,
		    task_draft = $3::jsonb,
		    ai_source = $4,
		    updated_at = NOW(),
		    completed_at = NOW()
		WHERE id = $1
		  AND status = 'IN_PROGRESS'
	`, id, []byte(resultData), []byte(taskDraft), aiSource)
	if err != nil {
		return err
	}
	if command.RowsAffected() == 0 {
		return ErrDiagnosticState
	}
	return tx.Commit(ctx)
}

func (r *DiagnosticRepository) UpdateTaskDraft(ctx context.Context, id string, taskDraft json.RawMessage) error {
	if r.db == nil {
		return errors.New("database is unavailable")
	}
	if len(taskDraft) == 0 {
		taskDraft = json.RawMessage(`{}`)
	}
	command, err := r.db.Exec(ctx, `
		UPDATE diagnostics
		SET task_draft = $2::jsonb, updated_at = NOW()
		WHERE id = $1
	`, id, []byte(taskDraft))
	if err != nil {
		return err
	}
	if command.RowsAffected() == 0 {
		return ErrDiagnosticNotFound
	}
	return nil
}

func (r *DiagnosticRepository) Cancel(ctx context.Context, id string) error {
	if r.db == nil {
		return errors.New("database is unavailable")
	}
	command, err := r.db.Exec(ctx, `
		UPDATE diagnostics
		SET status = 'CANCELLED',
		    updated_at = NOW()
		WHERE id = $1
		  AND status = 'IN_PROGRESS'
	`, id)
	if err != nil {
		return err
	}
	if command.RowsAffected() == 0 {
		return ErrDiagnosticState
	}
	return nil
}

func scanDiagnostic(rows pgx.Rows) (*model.Diagnostic, error) {
	d := &model.Diagnostic{}
	var status string
	var contextJSON, resultJSON, taskJSON []byte
	if err := rows.Scan(
		&d.ID, &d.CompanyID, &d.UserID, &status, &contextJSON, &resultJSON, &taskJSON,
		&d.AISource, &d.CreatedAt, &d.UpdatedAt, &d.CompletedAt,
	); err != nil {
		return nil, err
	}
	d.Status = model.DiagnosticStatus(status)
	d.BusinessContext = copyRawMessage(contextJSON)
	d.ResultData = copyRawMessage(resultJSON)
	d.TaskDraft = copyRawMessage(taskJSON)
	return d, nil
}

func copyRawMessage(value []byte) json.RawMessage {
	if len(value) == 0 {
		return nil
	}
	return append(json.RawMessage(nil), value...)
}
