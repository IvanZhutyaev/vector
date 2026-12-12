package repository

import (
	"context"
	"time"
)

type CustomerPilotEvidence struct {
	Status       string
	SubmittedAt  *time.Time
	DecidedAt    *time.Time
	CreatedAt    time.Time
}

type CustomerReliabilityEvidence struct {
	Pilots          []CustomerPilotEvidence
	PublishedTasks  int
}

func (r *TrustRepository) GetCustomerEvidence(ctx context.Context, userID string) (*CustomerReliabilityEvidence, error) {
	evidence := &CustomerReliabilityEvidence{Pilots: make([]CustomerPilotEvidence, 0)}

	rows, err := r.db.Query(ctx, `
		SELECT status, submitted_at, decided_at, created_at
		FROM pilots
		WHERE customer_id = $1::uuid
		ORDER BY created_at
	`, userID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var pilot CustomerPilotEvidence
		if err := rows.Scan(&pilot.Status, &pilot.SubmittedAt, &pilot.DecidedAt, &pilot.CreatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		evidence.Pilots = append(evidence.Pilots, pilot)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	if err := r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM tasks
		WHERE customer_id = $1::uuid AND status NOT IN ('DRAFT', 'CANCELLED')
	`, userID).Scan(&evidence.PublishedTasks); err != nil {
		return nil, err
	}
	return evidence, nil
}
