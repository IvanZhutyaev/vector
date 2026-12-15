package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
)

type pilotQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func insertPilotEvent(ctx context.Context, q pilotQuerier, pilotID string, actorID *string, eventType string, details any) error {
	raw, err := json.Marshal(details)
	if err != nil {
		return err
	}
	if raw == nil {
		raw = []byte("{}")
	}
	_, err = q.Exec(ctx, `
		INSERT INTO pilot_events (pilot_id, actor_id, event_type, details)
		VALUES ($1, $2, $3, $4::jsonb)
	`, pilotID, actorID, eventType, raw)
	return err
}

func ensureNDAAgreement(ctx context.Context, q pilotQuerier, pilotID, customerID, executorProfileID string) error {
	_, err := q.Exec(ctx, `
		INSERT INTO nda_agreements (pilot_id, customer_id, executor_id)
		VALUES ($1, $2, $3)
		ON CONFLICT (pilot_id) DO NOTHING
	`, pilotID, customerID, executorProfileID)
	return err
}

type pilotParties struct {
	customerID      string
	executorProfile string
	executorUserID  string
	pilotStatus     string
	taskStatus      string
	ndaRequired     bool
}

func loadPilotParties(ctx context.Context, q pilotQuerier, pilotID string) (*pilotParties, error) {
	var p pilotParties
	err := q.QueryRow(ctx, `
		SELECT t.customer_id, p.executor_id, ep.user_id, p.status, t.status, p.nda_required
		FROM pilots p
		JOIN tasks t ON t.id = p.task_id
		JOIN executor_profiles ep ON ep.id = p.executor_id
		WHERE p.id = $1
	`, pilotID).Scan(&p.customerID, &p.executorProfile, &p.executorUserID, &p.pilotStatus, &p.taskStatus, &p.ndaRequired)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrPilotNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// acceptNDAForParty records one party's NDA acceptance inside an existing tx.
// isCustomer selects which side is accepting; documentRef may be empty.
func acceptNDAForParty(ctx context.Context, q pilotQuerier, pilotID, userID string, isCustomer bool, documentRef string) error {
	parties, err := loadPilotParties(ctx, q, pilotID)
	if err != nil {
		return err
	}
	if isCustomer && parties.customerID != userID {
		return ErrPilotForbidden
	}
	if !isCustomer && parties.executorUserID != userID {
		return ErrPilotForbidden
	}
	if parties.pilotStatus == string(model.PilotStatusAccepted) ||
		parties.pilotStatus == string(model.PilotStatusCancelled) {
		return ErrPilotState
	}
	if err := ensureNDAAgreement(ctx, q, pilotID, parties.customerID, parties.executorProfile); err != nil {
		return err
	}
	var column string
	if isCustomer {
		column = "accepted_by_customer_at"
	} else {
		column = "accepted_by_executor_at"
	}
	if _, err := q.Exec(ctx, fmt.Sprintf(`
		UPDATE nda_agreements
		SET %s = COALESCE(%s, NOW()),
		    document_reference = CASE WHEN $2 <> '' THEN $2 ELSE document_reference END,
		    updated_at = NOW()
		WHERE pilot_id = $1
	`, column, column), pilotID, documentRef); err != nil {
		return err
	}
	return finalizeNDAIfComplete(ctx, q, pilotID)
}

// acceptNDAForCustomer is used inside Decide where the caller is already
// verified as the pilot customer; it records the customer's acceptance.
func acceptNDAForCustomer(ctx context.Context, q pilotQuerier, pilotID, customerID string) error {
	return acceptNDAForParty(ctx, q, pilotID, customerID, true, "")
}

func finalizeNDAIfComplete(ctx context.Context, q pilotQuerier, pilotID string) error {
	var status string
	var customerAt, executorAt *time.Time
	err := q.QueryRow(ctx, `
		SELECT status, accepted_by_customer_at, accepted_by_executor_at
		FROM nda_agreements WHERE pilot_id = $1 FOR UPDATE
	`, pilotID).Scan(&status, &customerAt, &executorAt)
	if err != nil {
		return err
	}
	newStatus := "PENDING"
	switch {
	case customerAt != nil && executorAt != nil:
		newStatus = "ACCEPTED"
	case customerAt != nil:
		newStatus = "ACCEPTED_BY_CUSTOMER"
	case executorAt != nil:
		newStatus = "ACCEPTED_BY_EXECUTOR"
	}
	if newStatus == status || status == "REJECTED" || status == "CANCELLED" {
		return nil
	}
	if _, err := q.Exec(ctx, `
		UPDATE nda_agreements SET status = $2, updated_at = NOW() WHERE pilot_id = $1
	`, pilotID, newStatus); err != nil {
		return err
	}
	if newStatus != "ACCEPTED" {
		return nil
	}
	if _, err := q.Exec(ctx, `
		UPDATE pilots SET nda_accepted = TRUE, updated_at = NOW() WHERE id = $1
	`, pilotID); err != nil {
		return err
	}
	parties, err := loadPilotParties(ctx, q, pilotID)
	if err != nil {
		return err
	}
	return insertPilotEvent(ctx, q, pilotID, &parties.customerID, "NDA_ACCEPTED", map[string]any{"both_parties": true})
}

func scanNDAAgreement(row pilotScanner) (*model.NDAAgreement, error) {
	nda := &model.NDAAgreement{}
	var documentRef *string
	err := row.Scan(
		&nda.ID, &nda.PilotID, &nda.CustomerID, &nda.ExecutorID, &nda.Status,
		&nda.AcceptedByCustomerAt, &nda.AcceptedByExecutorAt, &documentRef,
		&nda.CreatedAt, &nda.UpdatedAt,
	)
	if documentRef != nil {
		nda.DocumentReference = *documentRef
	}
	return nda, err
}

func (r *PilotRepository) ListEvents(ctx context.Context, userID, pilotID string) ([]model.PilotEvent, error) {
	if _, err := r.GetByID(ctx, userID, pilotID); err != nil {
		return nil, err
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, pilot_id, actor_id, event_type, details, created_at
		FROM pilot_events
		WHERE pilot_id = $1
		ORDER BY created_at ASC, id ASC
	`, pilotID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	events := make([]model.PilotEvent, 0)
	for rows.Next() {
		var e model.PilotEvent
		var details []byte
		if err := rows.Scan(&e.ID, &e.PilotID, &e.ActorID, &e.EventType, &details, &e.CreatedAt); err != nil {
			return nil, err
		}
		e.Details = append(json.RawMessage(nil), details...)
		events = append(events, e)
	}
	return events, rows.Err()
}

func (r *PilotRepository) GetNDA(ctx context.Context, userID, pilotID string) (*model.NDAAgreement, error) {
	if _, err := r.GetByID(ctx, userID, pilotID); err != nil {
		return nil, err
	}
	nda, err := scanNDAAgreement(r.db.QueryRow(ctx, `
		SELECT id, pilot_id, customer_id, executor_id, status,
		       accepted_by_customer_at, accepted_by_executor_at, document_reference,
		       created_at, updated_at
		FROM nda_agreements WHERE pilot_id = $1
	`, pilotID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return nda, nil
}

func (r *PilotRepository) AcceptNDA(ctx context.Context, userID, pilotID, documentRef string) (*model.NDAAgreement, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	parties, err := loadPilotParties(ctx, tx, pilotID)
	if err != nil {
		return nil, err
	}
	isCustomer := parties.customerID == userID
	isExecutor := parties.executorUserID == userID
	if !isCustomer && !isExecutor {
		return nil, ErrPilotForbidden
	}
	if err := acceptNDAForParty(ctx, tx, pilotID, userID, isCustomer, documentRef); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetNDA(ctx, userID, pilotID)
}

// Call after locking the pilot row. Read in a new statement so a concurrent
// milestone committed while waiting for the lock is visible.
func milestoneProgress(ctx context.Context, tx pgx.Tx, id string) (done, total int, err error) {
	err = tx.QueryRow(ctx, `
        SELECT count(*) FILTER (WHERE event_type='MILESTONE_REPORTED'),
               coalesce(max(jsonb_array_length(details->'offer'->'milestones')) FILTER (WHERE event_type='PILOT_CREATED'),0)
          FROM pilot_events WHERE pilot_id=$1`, id).Scan(&done, &total)
	return
}

func (r *PilotRepository) ReportMilestone(ctx context.Context, userID, id string, in model.MilestoneReport) (string, string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", "", err
	}
	defer tx.Rollback(ctx)
	var owner, task, status string
	var pending bool
	err = tx.QueryRow(ctx, `SELECT p.customer_id,p.task_id,p.status,p.nda_required AND NOT p.nda_accepted
        FROM pilots p JOIN executor_profiles ep ON ep.id=p.executor_id
        WHERE p.id=$1 AND ep.user_id=$2 FOR UPDATE OF p`, id, userID).Scan(&owner, &task, &status, &pending)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", ErrPilotNotFound
	}
	if err != nil {
		return "", "", err
	}
	if status != "ACTIVE" || pending {
		return "", "", ErrPilotState
	}
	done, total, err := milestoneProgress(ctx, tx, id)
	if err != nil {
		return "", "", err
	}
	if in.Position != done+1 || done >= total {
		return "", "", fmt.Errorf("%w: проверьте очередь контрольных точек", ErrPilotState)
	}
	if err = insertPilotEvent(ctx, tx, id, &userID, "MILESTONE_REPORTED", in); err != nil {
		return "", "", err
	}
	return owner, task, tx.Commit(ctx)
}
