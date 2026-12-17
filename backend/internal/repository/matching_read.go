package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/jackc/pgx/v5"
)

func (r *MatchingRepository) ListCandidates(ctx context.Context, taskID string) ([]model.MatchCandidate, error) {
	rows, err := r.db.Query(ctx, `
		SELECT ep.id, ep.user_id, COALESCE(ep.headline, ''), COALESCE(ep.experience_years, 0), COALESCE(ep.specialization, ''),
		       ep.hourly_rate::float8, COALESCE(ep.availability, ''), ep.legal_form, ep.legal_verification_status,
		       ep.level, ep.mentor_id,
		       COALESCE((SELECT m.headline FROM executor_profiles m WHERE m.id = ep.mentor_id), ''),
		       (SELECT COUNT(*) FROM trust_events te WHERE te.executor_id = ep.id),
		       COALESCE((
		           SELECT jsonb_agg(jsonb_build_object(
		               'name', s.name,
		               'proficiency_level', es.proficiency_level,
		               'verified', es.verified
		           ) ORDER BY s.name)
		           FROM executor_skills es
		           JOIN skills s ON s.id = es.skill_id
		           WHERE es.executor_id = ep.user_id
		       ), '[]'::jsonb),
		       COALESCE((
		           SELECT jsonb_agg(jsonb_build_object(
		               'industry', p.industry,
		               'technologies', COALESCE(p.technologies, '{}'::text[]),
		               'verification_status', p.verification_status
		           ) ORDER BY p.created_at DESC, p.id)
		           FROM projects p
		           WHERE p.executor_id = ep.user_id
		       ), '[]'::jsonb)
		FROM executor_profiles ep
		JOIN users u ON u.id = ep.user_id
		WHERE u.role = 'executor' AND u.status IN ('active', 'demo')
		  AND NOT EXISTS (
		      SELECT 1 FROM matches existing
		      WHERE existing.task_id = $1 AND existing.executor_id = ep.id
		  )
		ORDER BY ep.id
	`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	candidates := make([]model.MatchCandidate, 0)
	for rows.Next() {
		var candidate model.MatchCandidate
		var skillsJSON, projectsJSON []byte
		if err := rows.Scan(
			&candidate.ProfileID, &candidate.UserID, &candidate.Headline, &candidate.ExperienceYears,
			&candidate.Specialization, &candidate.HourlyRate, &candidate.Availability, &candidate.LegalForm,
			&candidate.LegalVerificationStatus, &candidate.Level, &candidate.MentorID, &candidate.MentorName,
			&candidate.ConfirmedPilotCount, &skillsJSON, &projectsJSON,
		); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(skillsJSON, &candidate.Skills); err != nil {
			return nil, fmt.Errorf("decode executor skills: %w", err)
		}
		if err := json.Unmarshal(projectsJSON, &candidate.Projects); err != nil {
			return nil, fmt.Errorf("decode executor projects: %w", err)
		}
		candidates = append(candidates, candidate)
	}
	return candidates, rows.Err()
}

const matchColumns = `SELECT m.id, m.task_id, m.executor_id, m.match_score::float8, m.score_coverage::float8,
		       m.status, m.matching_details, m.created_at, m.offer,
		       ep.user_id, COALESCE(ep.headline, ''), COALESCE(ep.experience_years, 0), COALESCE(ep.specialization, ''),
		       ep.hourly_rate::float8, COALESCE(ep.availability, ''), ep.legal_form, ep.legal_verification_status,
		       (SELECT COUNT(*) FROM trust_events te WHERE te.executor_id = ep.id)`
const matchJoins = `
    FROM matches m
    JOIN executor_profiles ep ON ep.id=m.executor_id
`

func scanMatch(row pgx.Row, match *model.Match, extra ...any) error {
	executor := &match.Executor
	var details []byte
	fields := []any{&match.ID, &match.TaskID, &match.ExecutorID, &match.MatchScore, &match.ScoreCoverage,
		&match.Status, &details, &match.CreatedAt, &match.Offer,
		&executor.UserID, &executor.Headline, &executor.ExperienceYears, &executor.Specialization,
		&executor.HourlyRate, &executor.Availability, &executor.LegalForm, &executor.LegalVerificationStatus,
		&executor.ConfirmedPilotCount,
	}
	if err := row.Scan(append(fields, extra...)...); err != nil {
		return err
	}
	match.Details = details
	executor.ProfileID = match.ExecutorID
	return nil
}

func (r *MatchingRepository) ListForTask(ctx context.Context, taskID string) ([]*model.Match, error) {
	rows, err := r.db.Query(ctx, matchColumns+matchJoins+`
		WHERE m.task_id = $1
		ORDER BY m.match_score DESC, m.score_coverage DESC,
                 COALESCE((m.matching_details->>'verified_required_skills')::int, 0) DESC, m.executor_id
	`, taskID)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (*model.Match, error) {
		var match model.Match
		err := scanMatch(row, &match)
		return &match, err
	})
}

func (r *MatchingRepository) ListForExecutor(ctx context.Context, userID string) ([]*model.MatchInvitation, error) {
	rows, err := r.db.Query(ctx, matchColumns+`, t.id, t.title, t.industry`+matchJoins+`
		JOIN tasks t ON t.id = m.task_id
		WHERE ep.user_id = $1 AND (t.status NOT IN ('CANCELLED', 'COMPLETED') OR m.status='SELECTED')
		ORDER BY m.created_at DESC, m.match_score DESC
	`, userID)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (*model.MatchInvitation, error) {
		var inv model.MatchInvitation
		err := scanMatch(row, &inv.Match, &inv.Task.ID, &inv.Task.Title, &inv.Task.Industry)
		return &inv, err
	})
}

func (r *MatchingRepository) AcceptedPilotExecutorIDs(ctx context.Context, customerID string) (map[string]bool, error) {
	rows, err := r.db.Query(ctx, `
		SELECT DISTINCT executor_id::text
		FROM pilots
		WHERE customer_id = $1 AND status = 'ACCEPTED'
	`, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make(map[string]bool)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		result[id] = true
	}
	return result, rows.Err()
}

func (r *MatchingRepository) MatchContext(ctx context.Context, matchID string) (taskID, taskTitle, customerID string, err error) {
	err = r.db.QueryRow(ctx, `
		SELECT m.task_id, t.title, t.customer_id::text
		FROM matches m JOIN tasks t ON t.id = m.task_id
		WHERE m.id = $1
	`, matchID).Scan(&taskID, &taskTitle, &customerID)
	return
}
