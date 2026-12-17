package repository

import (
	"context"
	"errors"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/jackc/pgx/v5"
)

const pilotColumns = `SELECT p.id, p.task_id, p.executor_id, p.status, p.kpi_snapshot, p.results,
		       p.customer_note, p.agreed_amount::float8, p.currency, p.created_at, p.updated_at,
		       p.submitted_at, p.decided_at, p.deadline_exception_reason, p.nda_accepted, p.nda_required,
		       e.id, e.amount::float8, e.currency, e.status, e.commission_amount::float8, e.payout_amount::float8, e.created_at, e.updated_at,
	       p.is_microtask, p.mentor_id::text, COALESCE(mm.headline, '')`
const pilotJoins = `
    FROM pilots p
    JOIN simulated_escrows e ON e.pilot_id = p.id
    JOIN tasks t ON t.id = p.task_id
    JOIN executor_profiles ep ON ep.id = p.executor_id
    LEFT JOIN executor_profiles mm ON mm.id = p.mentor_id
`
const visiblePilot = pilotColumns + pilotJoins + `
    WHERE (t.customer_id = $2 OR ep.user_id = $2 OR mm.user_id = $2) AND `

func (r *PilotRepository) GetByTask(ctx context.Context, userID, taskID string) (*model.Pilot, error) {
	return readPilot(r.db.QueryRow(ctx, visiblePilot+`p.task_id = $1`, taskID, userID))
}

func (r *PilotRepository) GetByID(ctx context.Context, userID, pilotID string) (*model.Pilot, error) {
	return readPilot(r.db.QueryRow(ctx, visiblePilot+`p.id = $1`, pilotID, userID))
}

func readPilot(row pgx.Row) (*model.Pilot, error) {
	var p model.Pilot
	if err := scanPilot(row, &p); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPilotNotFound
		}
		return nil, err
	}
	return &p, nil
}

// The mentor view appends task and company fields after the common columns.
func scanPilot(row pgx.Row, pilot *model.Pilot, extra ...any) error {
	var snapshot, results []byte
	fields := []any{&pilot.ID, &pilot.TaskID, &pilot.ExecutorID, &pilot.Status, &snapshot, &results,
		&pilot.CustomerNote, &pilot.AgreedAmount, &pilot.Currency, &pilot.CreatedAt, &pilot.UpdatedAt,
		&pilot.SubmittedAt, &pilot.DecidedAt, &pilot.DeadlineExceptionReason, &pilot.NDAAccepted, &pilot.NDARequired,
		&pilot.SimulatedEscrow.ID, &pilot.SimulatedEscrow.Amount, &pilot.SimulatedEscrow.Currency,
		&pilot.SimulatedEscrow.Status, &pilot.SimulatedEscrow.CommissionAmount, &pilot.SimulatedEscrow.PayoutAmount,
		&pilot.SimulatedEscrow.CreatedAt, &pilot.SimulatedEscrow.UpdatedAt,
		&pilot.IsMicrotask, &pilot.MentorID, &pilot.MentorName,
	}
	if err := row.Scan(append(fields, extra...)...); err != nil {
		return err
	}
	pilot.KPISnapshot = snapshot
	pilot.Results = results
	pilot.SimulatedEscrow.Simulated = true
	return nil
}

func (r *PilotRepository) ListByMentor(ctx context.Context, mentorProfileID string) ([]*model.MentorPilotItem, error) {
	rows, err := r.db.Query(ctx, pilotColumns+`,
        t.title, TRIM(COALESCE(ju.first_name,'') || ' ' || COALESCE(ju.last_name,'')),
        COALESCE(ep.headline, ''), COALESCE(co.name, '')`+pilotJoins+`
        JOIN users ju ON ju.id = ep.user_id
        LEFT JOIN companies co ON co.id = t.company_id
        WHERE p.mentor_id = $1 ORDER BY p.created_at DESC
    `, mentorProfileID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (*model.MentorPilotItem, error) {
		var item model.MentorPilotItem
		err := scanPilot(row, &item.Pilot, &item.TaskTitle, &item.JuniorName, &item.JuniorHeadline, &item.CustomerCompany)
		return &item, err
	})
}
