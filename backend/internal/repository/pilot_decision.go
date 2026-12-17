package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/jackc/pgx/v5"
)

type pilotSubmission struct {
	status                       model.PilotStatus
	kpis                         []model.KPI
	results                      []model.KPIResult
	pendingNDA, signedNDA, stale bool
}

func (s pilotSubmission) validate(input model.PilotDecisionInput) error {
	if s.stale {
		return fmt.Errorf("%w: повторная сдача, обновите данные", ErrPilotState)
	}
	switch input.Decision {
	case "accept":
		if s.pendingNDA {
			return ErrPilotState
		}
		if err := checkAcceptance(s.kpis, s.results, input.Note); err != nil {
			return err
		}
		if s.status != model.PilotStatusSubmitted {
			return ErrPilotState
		}
	case "revise":
		if s.status != model.PilotStatusSubmitted {
			return ErrPilotState
		}
	case "cancel":
		if s.status == model.PilotStatusAccepted || s.status == model.PilotStatusCancelled {
			return ErrPilotState
		}
	default:
		return fmt.Errorf("unsupported pilot decision %q", input.Decision)
	}
	return nil
}

func (r *PilotRepository) Decide(ctx context.Context, customerID, pilotID string, input model.PilotDecisionInput, commissionPct float64) (*model.Pilot, error) {
	return r.changePilot(ctx, customerID, pilotID, func(tx pgx.Tx, task lockedTask) error {
		if task.customerID != customerID {
			return ErrPilotForbidden
		}
		if task.status != model.TaskStatusPilotActive {
			return ErrPilotState
		}
		var s pilotSubmission
		err := tx.QueryRow(ctx, `SELECT status,kpi_snapshot,results,nda_required AND NOT nda_accepted,nda_accepted,
            ($2::timestamptz IS NOT NULL AND submitted_at IS DISTINCT FROM $2)
            FROM pilots WHERE id=$1 FOR UPDATE`, pilotID, input.SubmittedAt).Scan(&s.status, &s.kpis, &s.results, &s.pendingNDA, &s.signedNDA, &s.stale)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPilotNotFound
		}
		if err != nil {
			return err
		}
		if err := s.validate(input); err != nil {
			return err
		}

		var event string
		details := map[string]any{"decision": input.Decision, "note": input.Note}
		switch input.Decision {
		case "accept":
			if input.NDAAccepted && !s.signedNDA {
				if err := acceptNDAForCustomer(ctx, tx, pilotID, customerID); err != nil {
					return err
				}
			}
			err = acceptPilot(ctx, tx, task.id, pilotID, input, commissionPct)
			event = "RESULT_ACCEPTED"
			details["deadline_exception_reason"] = input.DeadlineExceptionReason
			details["nda_accepted"] = s.signedNDA
		case "revise":
			_, err = tx.Exec(ctx, `UPDATE pilots SET status='REVISION_REQUESTED',customer_note=$2,updated_at=NOW() WHERE id=$1`, pilotID, input.Note)
			event = "REVISION_REQUESTED"
		case "cancel":
			err = cancelPilot(ctx, tx, task.id, pilotID, input.Note)
			event = "PILOT_CANCELLED"
		}
		if err != nil {
			return err
		}
		return insertPilotEvent(ctx, tx, pilotID, &customerID, event, details)
	})
}

func acceptPilot(ctx context.Context, tx pgx.Tx, taskID, pilotID string, input model.PilotDecisionInput, commissionPct float64) error {
	if _, err := tx.Exec(ctx, `
			UPDATE pilots
			SET status = 'ACCEPTED', deadline_exception_reason = $2,
			    customer_note = $3,
			    decided_at = NOW(), updated_at = NOW()
			WHERE id = $1
		`, pilotID, input.DeadlineExceptionReason, input.Note); err != nil {
		return err
	}
	if err := settleEscrow(ctx, tx, pilotID, commissionPct); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE tasks SET status = 'COMPLETED', updated_at = NOW() WHERE id = $1`, taskID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
			INSERT INTO trust_events (pilot_id, task_id, executor_id, customer_id, event_type, event_data)
			SELECT p.id, p.task_id, p.executor_id, p.customer_id, $2,
			       jsonb_build_object(
			           'kpi_snapshot', p.kpi_snapshot,
			           'results', p.results,
			           'deadline_exception_reason', p.deadline_exception_reason
			       )
			FROM pilots p
			WHERE p.id = $1
		`, pilotID, model.TrustEventPilotAccepted); err != nil {
		return fmt.Errorf("record accepted pilot trust event: %w", err)
	}

	return nil
}

func cancelPilot(ctx context.Context, tx pgx.Tx, taskID, pilotID, note string) error {
	if _, err := tx.Exec(ctx, `
			UPDATE pilots SET status = 'CANCELLED', customer_note = $2, decided_at = NOW(), updated_at = NOW()
			WHERE id = $1
		`, pilotID, note); err != nil {
		return err
	}
	if err := updateEscrowStatus(ctx, tx, pilotID, model.SimulatedEscrowRefunded); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE tasks SET status = 'CANCELLED', updated_at = NOW() WHERE id = $1`, taskID); err != nil {
		return err
	}

	return nil
}

func updateEscrowStatus(ctx context.Context, tx pgx.Tx, pilotID string, status model.SimulatedEscrowStatus) error {
	command, err := tx.Exec(ctx, `
		UPDATE simulated_escrows SET status = $2, updated_at = NOW()
		WHERE pilot_id = $1 AND status = 'HELD'
	`, pilotID, status)
	if err != nil {
		return err
	}
	if command.RowsAffected() != 1 {
		return ErrPilotState
	}
	return nil
}

// settleEscrow помечает эскроу RELEASED и фиксирует расчёт выплаты:
// комиссия платформы и сумма к перечислению исполнителю (симуляция, ТЗ §27.2).
func settleEscrow(ctx context.Context, tx pgx.Tx, pilotID string, commissionPct float64) error {
	if commissionPct < 0 {
		commissionPct = 0
	}
	command, err := tx.Exec(ctx, `
		UPDATE simulated_escrows
		SET status = 'RELEASED', updated_at = NOW(),
		    commission_amount = ROUND(amount * $2 / 100.0, 2),
		    payout_amount = amount - ROUND(amount * $2 / 100.0, 2)
		WHERE pilot_id = $1 AND status = 'HELD'
	`, pilotID, commissionPct)
	if err != nil {
		return err
	}
	if command.RowsAffected() != 1 {
		return ErrPilotState
	}
	return nil
}

// Evaluate the locked submission against the original snapshot, never the
// editable task or a status sent by the browser.
func checkAcceptance(kpis []model.KPI, results []model.KPIResult, note string) error {
	values := make(map[string]*float64, len(results))
	for _, v := range results {
		values[strings.ToLower(strings.TrimSpace(v.Name))] = v.ActualValue
	}
	if len(kpis) == 0 || len(values) != len(kpis) {
		return ErrPilotState
	}
	for _, k := range kpis {
		v := values[strings.ToLower(strings.TrimSpace(k.Name))]
		if v == nil || k.Target == nil {
			return ErrPilotState
		}
		direction := strings.ToLower(strings.TrimSpace(k.Direction))
		switch direction {
		case "increase", "decrease":
			if direction == "increase" && *v < *k.Target || direction == "decrease" && *v > *k.Target {
				return fmt.Errorf("%w: цель «%s» не достигнута. Верните результат на доработку", ErrPilotState, k.Name)
			}
		default:
			if note == "" {
				return fmt.Errorf("%w: для KPI без направления опишите ручную проверку", ErrPilotInvalid)
			}
		}
	}
	return nil
}
