package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TrustRepository struct {
	db *pgxpool.Pool
}

type TrustEvidence struct {
	Pilots       []AcceptedPilotEvidence
	Invitations  []TrustInvitationEvidence
	OpenDisputes int
}

type AcceptedPilotEvidence struct {
	CustomerID              string
	AcceptedAt              time.Time
	FirstSubmittedAt        *time.Time
	Deadline                *time.Time
	DeadlineExceptionReason string
	KPISnapshot             []byte
	Results                 []byte
}

type TrustInvitationEvidence struct {
	CustomerID  string
	CreatedAt   time.Time
	RespondedAt *time.Time
	ClosedAt    *time.Time
}

func NewTrustRepository(db *pgxpool.Pool) *TrustRepository {
	return &TrustRepository{db: db}
}

func (r *TrustRepository) GetEvidence(ctx context.Context, userIDs []string) (map[string]TrustEvidence, error) {
	result := make(map[string]TrustEvidence, len(userIDs))
	if len(userIDs) == 0 {
		return result, nil
	}
	for _, userID := range userIDs {
		result[userID] = TrustEvidence{}
	}

	rows, err := r.db.Query(ctx, `
		SELECT ep.user_id::text, te.customer_id::text, te.created_at,
		       p.first_submitted_at, t.deadline, p.deadline_exception_reason,
		       te.event_data->'kpi_snapshot', te.event_data->'results'
		FROM trust_events te
		JOIN executor_profiles ep ON ep.id = te.executor_id
		JOIN pilots p ON p.id = te.pilot_id
		JOIN tasks t ON t.id = te.task_id
		WHERE ep.user_id::text = ANY($1::text[])
		ORDER BY ep.user_id, te.created_at
	`, userIDs)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var userID string
		var evidence AcceptedPilotEvidence
		if err := rows.Scan(
			&userID, &evidence.CustomerID, &evidence.AcceptedAt,
			&evidence.FirstSubmittedAt, &evidence.Deadline, &evidence.DeadlineExceptionReason,
			&evidence.KPISnapshot, &evidence.Results,
		); err != nil {
			rows.Close()
			return nil, err
		}
		entry := result[userID]
		entry.Pilots = append(entry.Pilots, evidence)
		result[userID] = entry
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	rows, err = r.db.Query(ctx, `
		SELECT ep.user_id::text, t.customer_id::text, m.created_at, m.responded_at, m.closed_at
		FROM matches m
		JOIN executor_profiles ep ON ep.id = m.executor_id
		JOIN tasks t ON t.id = m.task_id
		WHERE ep.user_id::text = ANY($1::text[])
		ORDER BY ep.user_id, m.created_at
	`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var userID string
		var evidence TrustInvitationEvidence
		if err := rows.Scan(
			&userID, &evidence.CustomerID, &evidence.CreatedAt,
			&evidence.RespondedAt, &evidence.ClosedAt,
		); err != nil {
			return nil, err
		}
		entry, ok := result[userID]
		if !ok {
			return nil, fmt.Errorf("trust evidence returned unknown executor user %q", userID)
		}
		entry.Invitations = append(entry.Invitations, evidence)
		result[userID] = entry
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read executor invitation trust evidence: %w", err)
	}

	// Открытые споры: пилоты, по которым заказчик запросил доработку
	// и решение ещё не принято. Нерешённый спор переводит Trust Score
	// в статус UNDER_REVIEW.
	rows, err = r.db.Query(ctx, `
		SELECT ep.user_id::text, COUNT(*)::int
		FROM pilots p
		JOIN executor_profiles ep ON ep.id = p.executor_id
		WHERE ep.user_id::text = ANY($1::text[]) AND p.status = 'REVISION_REQUESTED'
		GROUP BY ep.user_id
	`, userIDs)
	if err != nil {
		return nil, fmt.Errorf("read executor dispute trust evidence: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var userID string
		var disputes int
		if err := rows.Scan(&userID, &disputes); err != nil {
			return nil, err
		}
		entry, ok := result[userID]
		if !ok {
			return nil, fmt.Errorf("trust evidence returned unknown executor user %q", userID)
		}
		entry.OpenDisputes = disputes
		result[userID] = entry
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read executor dispute trust evidence: %w", err)
	}
	return result, nil
}
