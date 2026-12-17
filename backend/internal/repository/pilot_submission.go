package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/jackc/pgx/v5"
)

// changePilot returns the exact state produced by this transition. Read it
// before releasing the locks, and never expose it when the commit fails.
func (r *PilotRepository) changePilot(ctx context.Context, userID, pilotID string, change func(pgx.Tx, lockedTask) error) (*model.Pilot, error) {
	var updated *model.Pilot
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		var taskID string
		err := tx.QueryRow(ctx, `SELECT task_id FROM pilots WHERE id = $1`, pilotID).Scan(&taskID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPilotNotFound
		}
		if err != nil {
			return err
		}
		task, err := lockTask(ctx, tx, taskID)
		if err != nil {
			return err
		}
		if err := change(tx, task); err != nil {
			return err
		}
		updated, err = readPilot(tx.QueryRow(ctx, visiblePilot+`p.id = $1`, pilotID, userID))
		return err
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (r *PilotRepository) Submit(ctx context.Context, userID, pilotID string, results []model.KPIResult) (*model.Pilot, error) {
	return r.changePilot(ctx, userID, pilotID, func(tx pgx.Tx, task lockedTask) error {
		var executorUserID, status string
		var pending bool
		err := tx.QueryRow(ctx, `
		SELECT ep.user_id, p.status,p.nda_required AND NOT p.nda_accepted
		FROM pilots p
		JOIN executor_profiles ep ON ep.id = p.executor_id
		WHERE p.id = $1
		FOR UPDATE OF p
	`, pilotID).Scan(&executorUserID, &status, &pending)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPilotNotFound
		}
		if err != nil {
			return err
		}
		if executorUserID != userID {
			return ErrPilotForbidden
		}
		done, total, err := milestoneProgress(ctx, tx, pilotID)
		if err != nil {
			return err
		}
		if pending || done != total {
			return fmt.Errorf("%w: подтвердите NDA и завершите контрольные точки", ErrPilotState)
		}
		if task.status != model.TaskStatusPilotActive ||
			(status != string(model.PilotStatusActive) && status != string(model.PilotStatusRevisionRequested)) {
			return ErrPilotState
		}
		if _, err := tx.Exec(ctx, `
		UPDATE pilots
		SET status = 'SUBMITTED', results = $2::jsonb, submitted_at = NOW(),
		    first_submitted_at = COALESCE(first_submitted_at, NOW()), updated_at = NOW()
		WHERE id = $1
	`, pilotID, results); err != nil {
			return err
		}

		return insertPilotEvent(ctx, tx, pilotID, &userID, "RESULTS_SUBMITTED", map[string]any{"kpi_results_count": len(results), "results": results})
	})
}
