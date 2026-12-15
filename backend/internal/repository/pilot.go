package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrPilotNotFound  = errors.New("pilot not found")
	ErrPilotForbidden = errors.New("pilot access is forbidden")
	ErrPilotState     = errors.New("pilot is not in the required state")
	ErrPilotInvalid   = errors.New("invalid pilot")
	ErrPilotQuota     = errors.New("active pilot quota exceeded")
)

type PilotRepository struct {
	db                   *pgxpool.Pool
	maxActivePerExecutor int
	maxActivePerCustomer int
}

func NewPilotRepository(db *pgxpool.Pool, maxActivePerExecutor, maxActivePerCustomer int) *PilotRepository {
	if maxActivePerExecutor <= 0 {
		maxActivePerExecutor = 3
	}
	if maxActivePerCustomer <= 0 {
		maxActivePerCustomer = 5
	}
	return &PilotRepository{db: db, maxActivePerExecutor: maxActivePerExecutor, maxActivePerCustomer: maxActivePerCustomer}
}

func (r *PilotRepository) Create(ctx context.Context, customerID, taskID string, input model.CreatePilotInput) (*model.Pilot, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var ownerID, assignedExecutorID string
	var taskStatus model.TaskStatus
	var kpiSnapshot []byte
	var currency string
	var isMicrotask bool
	err = tx.QueryRow(ctx, `
		SELECT customer_id, COALESCE(assigned_executor_id::text, ''), status, kpi_data, currency, is_microtask
		FROM tasks WHERE id = $1 FOR UPDATE
	`, taskID).Scan(&ownerID, &assignedExecutorID, &taskStatus, &kpiSnapshot, &currency, &isMicrotask)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrTaskNotFound
	}
	if err != nil {
		return nil, err
	}
	if ownerID != customerID {
		return nil, ErrTaskForbidden
	}
	if taskStatus != model.TaskStatusAssigned || assignedExecutorID == "" {
		return nil, ErrTaskState
	}
	var offer *model.Offer
	if err = tx.QueryRow(ctx, `SELECT offer FROM matches WHERE task_id=$1 AND executor_id=$2 AND status='SELECTED'`, taskID, assignedExecutorID).Scan(&offer); err != nil {
		return nil, err
	}
	if offer != nil && input.AgreedAmount != offer.Amount {
		return nil, fmt.Errorf("%w: сумма отличается от выбранного предложения", ErrPilotInvalid)
	}
	if len(kpiSnapshot) <= 2 || string(kpiSnapshot) == "null" {
		return nil, fmt.Errorf("%w: task must define at least one KPI before starting a pilot", ErrPilotInvalid)
	}
	kpiSnapshot = normalizeKpiSnapshot(kpiSnapshot)
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pilots WHERE task_id = $1)`, taskID).Scan(&exists); err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrPilotState
	}

	// Квоты на незавершённые пилоты: ограничивают нагрузку на исполнителя
	// и заказчика. Считаются в той же транзакции под блокировкой задачи.
	var executorActive, customerActive int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*)::int FROM pilots
		WHERE executor_id = $1 AND status IN ('ACTIVE', 'SUBMITTED', 'REVISION_REQUESTED')
	`, assignedExecutorID).Scan(&executorActive); err != nil {
		return nil, err
	}
	if executorActive >= r.maxActivePerExecutor {
		return nil, fmt.Errorf("%w: executor already has %d active pilots (max %d)",
			ErrPilotQuota, executorActive, r.maxActivePerExecutor)
	}
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*)::int FROM pilots
		WHERE customer_id = $1 AND status IN ('ACTIVE', 'SUBMITTED', 'REVISION_REQUESTED')
	`, customerID).Scan(&customerActive); err != nil {
		return nil, err
	}
	if customerActive >= r.maxActivePerCustomer {
		return nil, fmt.Errorf("%w: customer already has %d active pilots (max %d)",
			ErrPilotQuota, customerActive, r.maxActivePerCustomer)
	}

	var mentorID *string
	var mentorLevel string
	_ = tx.QueryRow(ctx, `SELECT COALESCE(mentor_id::text,''), COALESCE((SELECT level FROM executor_profiles WHERE id = $1), '') FROM executor_profiles WHERE id = $1`, assignedExecutorID).Scan(&mentorID, &mentorLevel)
	if mentorID != nil && *mentorID == "" {
		mentorID = nil
	}
	pilot := &model.Pilot{
		TaskID: taskID, ExecutorID: assignedExecutorID, Status: model.PilotStatusActive,
		KPISnapshot: append(json.RawMessage(nil), kpiSnapshot...), AgreedAmount: input.AgreedAmount, Currency: currency,
		NDARequired: input.NDARequired, IsMicrotask: isMicrotask, MentorID: mentorID,
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO pilots (task_id, customer_id, executor_id, status, kpi_snapshot, agreed_amount, currency, nda_required, is_microtask, mentor_id)
		VALUES ($1, $2, $3, $4, $5::jsonb, $6, $7, $8, $9, $10)
		RETURNING id, created_at, updated_at
	`, taskID, customerID, assignedExecutorID, pilot.Status, []byte(pilot.KPISnapshot), input.AgreedAmount, currency, input.NDARequired, pilot.IsMicrotask, pilot.MentorID).
		Scan(&pilot.ID, &pilot.CreatedAt, &pilot.UpdatedAt)
	if err != nil {
		return nil, err
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO simulated_escrows (pilot_id, amount, currency, status)
		VALUES ($1, $2, $3, $4)
		RETURNING id, status, created_at, updated_at
	`, pilot.ID, input.AgreedAmount, currency, model.SimulatedEscrowHeld).
		Scan(&pilot.SimulatedEscrow.ID, &pilot.SimulatedEscrow.Status, &pilot.SimulatedEscrow.CreatedAt, &pilot.SimulatedEscrow.UpdatedAt)
	if err != nil {
		return nil, err
	}
	pilot.SimulatedEscrow.Amount = input.AgreedAmount
	pilot.SimulatedEscrow.Currency = currency
	pilot.SimulatedEscrow.Simulated = true
	if _, err := tx.Exec(ctx, `
		UPDATE tasks SET status = 'PILOT_ACTIVE', updated_at = NOW()
		WHERE id = $1 AND status = 'ASSIGNED'
	`, taskID); err != nil {
		return nil, err
	}
	if input.NDARequired {
		if err := ensureNDAAgreement(ctx, tx, pilot.ID, customerID, assignedExecutorID); err != nil {
			return nil, err
		}
	}
	if err := insertPilotEvent(ctx, tx, pilot.ID, &customerID, "PILOT_CREATED", map[string]any{
		"agreed_amount": input.AgreedAmount, "currency": currency, "nda_required": input.NDARequired, "offer": offer,
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return pilot, nil
}

func (r *PilotRepository) GetByTask(ctx context.Context, userID, taskID string) (*model.Pilot, error) {
	pilot, err := scanPilot(r.db.QueryRow(ctx, `
		SELECT p.id, p.task_id, p.executor_id, p.status, p.kpi_snapshot, p.results,
		       p.customer_note, p.agreed_amount::float8, p.currency, p.created_at, p.updated_at,
		       p.submitted_at, p.decided_at, p.deadline_exception_reason, p.nda_accepted, p.nda_required,
		       e.id, e.amount::float8, e.currency, e.status, e.commission_amount::float8, e.payout_amount::float8, e.created_at, e.updated_at,
	       p.is_microtask, p.mentor_id::text, COALESCE((SELECT m.headline FROM executor_profiles m WHERE m.id = p.mentor_id), '')
		FROM pilots p
		JOIN simulated_escrows e ON e.pilot_id = p.id
		JOIN tasks t ON t.id = p.task_id
		JOIN executor_profiles ep ON ep.id = p.executor_id
		WHERE p.task_id = $1 AND (t.customer_id = $2 OR ep.user_id = $2
			OR EXISTS (SELECT 1 FROM executor_profiles m WHERE m.id = p.mentor_id AND m.user_id = $2))
	`, taskID, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrPilotNotFound
	}
	return pilot, err
}

func (r *PilotRepository) GetByID(ctx context.Context, userID, pilotID string) (*model.Pilot, error) {
	pilot, err := scanPilot(r.db.QueryRow(ctx, `
		SELECT p.id, p.task_id, p.executor_id, p.status, p.kpi_snapshot, p.results,
		       p.customer_note, p.agreed_amount::float8, p.currency, p.created_at, p.updated_at,
		       p.submitted_at, p.decided_at, p.deadline_exception_reason, p.nda_accepted, p.nda_required,
		       e.id, e.amount::float8, e.currency, e.status, e.commission_amount::float8, e.payout_amount::float8, e.created_at, e.updated_at,
	       p.is_microtask, p.mentor_id::text, COALESCE((SELECT m.headline FROM executor_profiles m WHERE m.id = p.mentor_id), '')
		FROM pilots p
		JOIN simulated_escrows e ON e.pilot_id = p.id
		JOIN tasks t ON t.id = p.task_id
		JOIN executor_profiles ep ON ep.id = p.executor_id
		WHERE p.id = $1 AND (t.customer_id = $2 OR ep.user_id = $2
			OR EXISTS (SELECT 1 FROM executor_profiles m WHERE m.id = p.mentor_id AND m.user_id = $2))
	`, pilotID, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrPilotNotFound
	}
	return pilot, err
}

func (r *PilotRepository) Submit(ctx context.Context, userID, pilotID string, results []byte) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var taskID string
	err = tx.QueryRow(ctx, `SELECT task_id FROM pilots WHERE id = $1`, pilotID).Scan(&taskID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrPilotNotFound
	}
	if err != nil {
		return err
	}
	var taskStatus model.TaskStatus
	err = tx.QueryRow(ctx, `SELECT status FROM tasks WHERE id = $1 FOR UPDATE`, taskID).Scan(&taskStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrTaskNotFound
	}
	if err != nil {
		return err
	}

	var executorUserID, status string
	var pending bool
	err = tx.QueryRow(ctx, `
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
	if taskStatus != model.TaskStatusPilotActive ||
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
	var kpiList []model.KPIResult
	kpiCount := 0
	if err := json.Unmarshal(results, &kpiList); err == nil {
		kpiCount = len(kpiList)
	}
	if err := insertPilotEvent(ctx, tx, pilotID, &userID, "RESULTS_SUBMITTED", map[string]any{"kpi_results_count": kpiCount, "results": kpiList}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PilotRepository) Decide(ctx context.Context, customerID, pilotID string, input model.PilotDecisionInput, commissionPct float64) error {
	decision, note, deadlineExceptionReason, ndAAccepted := input.Decision, input.Note, input.DeadlineExceptionReason, input.NDAAccepted
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var taskID string
	err = tx.QueryRow(ctx, `SELECT task_id FROM pilots WHERE id = $1`, pilotID).Scan(&taskID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrPilotNotFound
	}
	if err != nil {
		return err
	}
	var ownerID string
	var taskStatus model.TaskStatus
	err = tx.QueryRow(ctx, `SELECT customer_id, status FROM tasks WHERE id = $1 FOR UPDATE`, taskID).Scan(&ownerID, &taskStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrTaskNotFound
	}
	if err != nil {
		return err
	}
	if ownerID != customerID {
		return ErrPilotForbidden
	}
	if taskStatus != model.TaskStatusPilotActive {
		return ErrPilotState
	}

	var pilotStatus model.PilotStatus
	var kpis []model.KPI
	var results []model.KPIResult
	var pending, stale, signed bool
	err = tx.QueryRow(ctx, `SELECT status,kpi_snapshot,results,nda_required AND NOT nda_accepted,nda_accepted,
        ($2::timestamptz IS NOT NULL AND submitted_at IS DISTINCT FROM $2)
        FROM pilots WHERE id = $1 FOR UPDATE`, pilotID, input.SubmittedAt).Scan(&pilotStatus, &kpis, &results, &pending, &signed, &stale)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrPilotNotFound
	}
	if err != nil {
		return err
	}

	if stale {
		return fmt.Errorf("%w: повторная сдача, обновите данные", ErrPilotState)
	}
	switch decision {
	case "accept":
		if pending {
			return ErrPilotState
		}
		if err := checkAcceptance(kpis, results, note); err != nil {
			return err
		}
		if pilotStatus != model.PilotStatusSubmitted {
			return ErrPilotState
		}
		if ndAAccepted && !signed {
			if err := acceptNDAForCustomer(ctx, tx, pilotID, customerID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `
			UPDATE pilots
			SET status = 'ACCEPTED', deadline_exception_reason = $2,
			    customer_note = $3,
			    decided_at = NOW(), updated_at = NOW()
			WHERE id = $1
		`, pilotID, deadlineExceptionReason, note); err != nil {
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
	case "revise":
		if pilotStatus != model.PilotStatusSubmitted {
			return ErrPilotState
		}
		if _, err := tx.Exec(ctx, `
			UPDATE pilots SET status = 'REVISION_REQUESTED', customer_note = $2, updated_at = NOW()
			WHERE id = $1
		`, pilotID, note); err != nil {
			return err
		}
	case "cancel":
		if pilotStatus == model.PilotStatusAccepted || pilotStatus == model.PilotStatusCancelled {
			return ErrPilotState
		}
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
	default:
		return fmt.Errorf("unsupported pilot decision %q", decision)
	}

	var eventType string
	switch decision {
	case "accept":
		eventType = "RESULT_ACCEPTED"
	case "revise":
		eventType = "REVISION_REQUESTED"
	case "cancel":
		eventType = "PILOT_CANCELLED"
	}
	details := map[string]any{"decision": decision, "note": note}
	if decision == "accept" {
		details["deadline_exception_reason"] = deadlineExceptionReason
		details["nda_accepted"] = signed
	}
	if err := insertPilotEvent(ctx, tx, pilotID, &customerID, eventType, details); err != nil {
		return err
	}
	return tx.Commit(ctx)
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

type pilotScanner interface {
	Scan(dest ...any) error
}

func scanPilot(row pilotScanner) (*model.Pilot, error) {
	pilot := &model.Pilot{}
	var snapshot, results []byte
	err := row.Scan(
		&pilot.ID, &pilot.TaskID, &pilot.ExecutorID, &pilot.Status, &snapshot, &results,
		&pilot.CustomerNote, &pilot.AgreedAmount, &pilot.Currency, &pilot.CreatedAt, &pilot.UpdatedAt,
		&pilot.SubmittedAt, &pilot.DecidedAt, &pilot.DeadlineExceptionReason, &pilot.NDAAccepted, &pilot.NDARequired,
		&pilot.SimulatedEscrow.ID, &pilot.SimulatedEscrow.Amount, &pilot.SimulatedEscrow.Currency,
		&pilot.SimulatedEscrow.Status, &pilot.SimulatedEscrow.CommissionAmount, &pilot.SimulatedEscrow.PayoutAmount,
		&pilot.SimulatedEscrow.CreatedAt, &pilot.SimulatedEscrow.UpdatedAt,
		&pilot.IsMicrotask, &pilot.MentorID, &pilot.MentorName,
	)
	if err != nil {
		return nil, err
	}
	pilot.KPISnapshot = append(json.RawMessage(nil), snapshot...)
	if len(results) > 0 {
		pilot.Results = append(json.RawMessage(nil), results...)
	}
	pilot.SimulatedEscrow.Simulated = true
	return pilot, nil
}

// ListByMentor возвращает пилоты, где текущий профиль исполнителя — наставник
// junior-специалиста. Наставник видит работу подопечного в режиме чтения.
func (r *PilotRepository) ListByMentor(ctx context.Context, mentorProfileID string) ([]*model.MentorPilotItem, error) {
	rows, err := r.db.Query(ctx, `
		SELECT p.id, p.task_id, p.executor_id, p.status, p.kpi_snapshot, p.results,
		       p.customer_note, p.agreed_amount::float8, p.currency, p.created_at, p.updated_at,
		       p.submitted_at, p.decided_at, p.deadline_exception_reason, p.nda_accepted, p.nda_required,
		       e.id, e.amount::float8, e.currency, e.status, e.commission_amount::float8, e.payout_amount::float8, e.created_at, e.updated_at,
		       p.is_microtask, p.mentor_id::text, COALESCE(mm.headline, ''),
		       t.title,
		       TRIM(COALESCE(ju.first_name,'') || ' ' || COALESCE(ju.last_name,'')),
		       COALESCE(ep.headline, ''),
		       COALESCE(co.name, '')
		FROM pilots p
		JOIN simulated_escrows e ON e.pilot_id = p.id
		JOIN tasks t ON t.id = p.task_id
		JOIN executor_profiles ep ON ep.id = p.executor_id
		JOIN users ju ON ju.id = ep.user_id
		LEFT JOIN executor_profiles mm ON mm.id = p.mentor_id
		LEFT JOIN companies co ON co.id = t.company_id
		WHERE p.mentor_id = $1
		ORDER BY p.created_at DESC
	`, mentorProfileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]*model.MentorPilotItem, 0)
	for rows.Next() {
		var item model.MentorPilotItem
		var snapshot, results []byte
		err := rows.Scan(
			&item.ID, &item.TaskID, &item.ExecutorID, &item.Status, &snapshot, &results,
			&item.CustomerNote, &item.AgreedAmount, &item.Currency, &item.CreatedAt, &item.UpdatedAt,
			&item.SubmittedAt, &item.DecidedAt, &item.DeadlineExceptionReason, &item.NDAAccepted, &item.NDARequired,
			&item.SimulatedEscrow.ID, &item.SimulatedEscrow.Amount, &item.SimulatedEscrow.Currency,
			&item.SimulatedEscrow.Status, &item.SimulatedEscrow.CommissionAmount, &item.SimulatedEscrow.PayoutAmount,
			&item.SimulatedEscrow.CreatedAt, &item.SimulatedEscrow.UpdatedAt,
			&item.IsMicrotask, &item.MentorID, &item.MentorName,
			&item.TaskTitle, &item.JuniorName, &item.JuniorHeadline, &item.CustomerCompany,
		)
		if err != nil {
			return nil, err
		}
		item.KPISnapshot = append(json.RawMessage(nil), snapshot...)
		if len(results) > 0 {
			item.Results = append(json.RawMessage(nil), results...)
		}
		item.SimulatedEscrow.Simulated = true
		items = append(items, &item)
	}
	return items, rows.Err()
}

func normalizeKpiSnapshot(raw []byte) []byte {
	var kpis []model.KPI
	if err := json.Unmarshal(raw, &kpis); err != nil {
		return raw
	}
	changed := false
	for i := range kpis {
		if strings.TrimSpace(kpis[i].MeasurementMethod) == "" {
			kpis[i].MeasurementMethod = "значение вводится исполнителем вручную и подтверждается заказчиком"
			changed = true
		}
	}
	if !changed {
		return raw
	}
	encoded, err := json.Marshal(kpis)
	if err != nil {
		return raw
	}
	return encoded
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
