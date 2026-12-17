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

	if err := r.checkQuota(ctx, tx, assignedExecutorID, customerID); err != nil {
		return nil, err
	}
	var mentorID *string
	if err := tx.QueryRow(ctx, `SELECT mentor_id::text FROM executor_profiles WHERE id = $1`, assignedExecutorID).Scan(&mentorID); err != nil {
		return nil, err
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

func (r *PilotRepository) checkQuota(ctx context.Context, tx pgx.Tx, assignedExecutorID, customerID string) error {
	var executorActive, customerActive int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*)::int FROM pilots
		WHERE executor_id = $1 AND status IN ('ACTIVE', 'SUBMITTED', 'REVISION_REQUESTED')
	`, assignedExecutorID).Scan(&executorActive); err != nil {
		return err
	}
	if executorActive >= r.maxActivePerExecutor {
		return fmt.Errorf("%w: executor already has %d active pilots (max %d)",
			ErrPilotQuota, executorActive, r.maxActivePerExecutor)
	}
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*)::int FROM pilots
		WHERE customer_id = $1 AND status IN ('ACTIVE', 'SUBMITTED', 'REVISION_REQUESTED')
	`, customerID).Scan(&customerActive); err != nil {
		return err
	}
	if customerActive >= r.maxActivePerCustomer {
		return fmt.Errorf("%w: customer already has %d active pilots (max %d)",
			ErrPilotQuota, customerActive, r.maxActivePerCustomer)
	}

	return nil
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
