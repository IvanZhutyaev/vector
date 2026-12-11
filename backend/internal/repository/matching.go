package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MatchingRepository struct {
	db *pgxpool.Pool
}

func NewMatchingRepository(db *pgxpool.Pool) *MatchingRepository {
	return &MatchingRepository{db: db}
}

func (r *MatchingRepository) ListCandidates(ctx context.Context) ([]model.MatchCandidate, error) {
	rows, err := r.db.Query(ctx, `
		SELECT ep.id, ep.user_id, ep.headline, ep.experience_years, ep.specialization,
		       ep.hourly_rate::float8, ep.availability, ep.legal_form, ep.legal_verification_status,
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
		ORDER BY ep.id
	`)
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
			&candidate.LegalVerificationStatus, &skillsJSON, &projectsJSON,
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

func (r *MatchingRepository) SaveMatches(ctx context.Context, taskID, customerID string, matches []*model.Match) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var ownerID string
	var status model.TaskStatus
	err = tx.QueryRow(ctx, `SELECT customer_id, status FROM tasks WHERE id = $1 FOR UPDATE`, taskID).Scan(&ownerID, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrTaskNotFound
	}
	if err != nil {
		return err
	}
	if ownerID != customerID {
		return ErrTaskForbidden
	}
	if status != model.TaskStatusPublished {
		return ErrTaskState
	}

	for _, match := range matches {
		if _, err := tx.Exec(ctx, `
			INSERT INTO matches (task_id, executor_id, match_score, score_coverage, matching_details, status)
			VALUES ($1, $2, $3, $4, $5::jsonb, 'INVITED')
		`, taskID, match.ExecutorID, match.MatchScore, match.ScoreCoverage, []byte(match.Details)); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `
		UPDATE tasks SET status = 'MATCHING', updated_at = NOW()
		WHERE id = $1 AND status = 'PUBLISHED'
	`, taskID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *MatchingRepository) ListForTask(ctx context.Context, taskID string) ([]*model.Match, error) {
	rows, err := r.db.Query(ctx, `
		SELECT m.id, m.task_id, m.executor_id, m.match_score::float8, m.score_coverage::float8,
		       m.status, m.matching_details, m.created_at,
		       ep.user_id, ep.headline, ep.experience_years, ep.specialization,
		       ep.hourly_rate::float8, ep.availability, ep.legal_form, ep.legal_verification_status
		FROM matches m
		JOIN executor_profiles ep ON ep.id = m.executor_id
		WHERE m.task_id = $1
		ORDER BY m.match_score DESC, m.score_coverage DESC, m.executor_id
	`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanMatches(rows)
}

func (r *MatchingRepository) ListForExecutor(ctx context.Context, userID string) ([]*model.MatchInvitation, error) {
	rows, err := r.db.Query(ctx, `
		SELECT m.id, m.task_id, m.executor_id, m.match_score::float8, m.score_coverage::float8,
		       m.status, m.matching_details, m.created_at,
		       ep.user_id, ep.headline, ep.experience_years, ep.specialization,
		       ep.hourly_rate::float8, ep.availability, ep.legal_form, ep.legal_verification_status,
		       t.id, t.title, t.industry
		FROM matches m
		JOIN executor_profiles ep ON ep.id = m.executor_id
		JOIN tasks t ON t.id = m.task_id
		WHERE ep.user_id = $1 AND t.status NOT IN ('CANCELLED', 'COMPLETED')
		ORDER BY m.created_at DESC, m.match_score DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	invitations := make([]*model.MatchInvitation, 0)
	for rows.Next() {
		var invitation model.MatchInvitation
		var details []byte
		var executor model.MatchCandidate
		var taskID, title, industry string
		match := &invitation.Match
		if err := rows.Scan(
			&match.ID, &match.TaskID, &match.ExecutorID, &match.MatchScore, &match.ScoreCoverage,
			&match.Status, &details, &match.CreatedAt,
			&executor.UserID, &executor.Headline, &executor.ExperienceYears, &executor.Specialization,
			&executor.HourlyRate, &executor.Availability, &executor.LegalForm, &executor.LegalVerificationStatus,
			&taskID, &title, &industry,
		); err != nil {
			return nil, err
		}
		match.Details = append(json.RawMessage(nil), details...)
		match.Executor = executor
		match.Executor.ProfileID = match.ExecutorID
		invitation.Task.ID, invitation.Task.Title, invitation.Task.Industry = taskID, title, industry
		invitations = append(invitations, &invitation)
	}
	return invitations, rows.Err()
}

func scanMatches(rows pgx.Rows) ([]*model.Match, error) {
	matches := make([]*model.Match, 0)
	for rows.Next() {
		var match model.Match
		var details []byte
		var executor model.MatchCandidate
		if err := rows.Scan(
			&match.ID, &match.TaskID, &match.ExecutorID, &match.MatchScore, &match.ScoreCoverage,
			&match.Status, &details, &match.CreatedAt,
			&executor.UserID, &executor.Headline, &executor.ExperienceYears, &executor.Specialization,
			&executor.HourlyRate, &executor.Availability, &executor.LegalForm, &executor.LegalVerificationStatus,
		); err != nil {
			return nil, err
		}
		match.Details = append(json.RawMessage(nil), details...)
		match.Executor = executor
		match.Executor.ProfileID = match.ExecutorID
		matches = append(matches, &match)
	}
	return matches, rows.Err()
}
