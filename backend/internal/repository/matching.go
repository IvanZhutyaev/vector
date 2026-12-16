package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MatchingRepository struct {
	db *pgxpool.Pool
}

var (
	ErrMatchNotFound  = errors.New("match not found")
	ErrMatchForbidden = errors.New("match belongs to another executor")
	ErrMatchState     = errors.New("match is not in the required state")
)

func NewMatchingRepository(db *pgxpool.Pool) *MatchingRepository {
	return &MatchingRepository{db: db}
}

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

func (r *MatchingRepository) RespondToInvitation(ctx context.Context, userID, matchID, decision string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var taskID string
	err = tx.QueryRow(ctx, `SELECT task_id FROM matches WHERE id = $1`, matchID).Scan(&taskID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrMatchNotFound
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
	if taskStatus != model.TaskStatusMatching && taskStatus != model.TaskStatusInReview {
		return ErrTaskState
	}

	var executorID, currentStatus string
	var ownerUserID string
	err = tx.QueryRow(ctx, `
		SELECT m.executor_id, m.status, ep.user_id
		FROM matches m
		JOIN executor_profiles ep ON ep.id = m.executor_id
		WHERE m.id = $1 AND m.task_id = $2
		FOR UPDATE OF m
	`, matchID, taskID).Scan(&executorID, &currentStatus, &ownerUserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrMatchNotFound
	}
	if err != nil {
		return err
	}
	if ownerUserID != userID {
		return ErrMatchForbidden
	}
	if currentStatus != string(model.MatchStatusInvited) {
		return ErrMatchState
	}

	var nextStatus model.MatchStatus
	switch decision {
	case "accept":
		nextStatus = model.MatchStatusAccepted
	case "decline":
		nextStatus = model.MatchStatusDeclined
	default:
		return fmt.Errorf("unsupported invitation decision %q", decision)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE matches
		SET status = $2, responded_at = NOW(), closed_at = NOW()
		WHERE id = $1
	`, matchID, nextStatus); err != nil {
		return err
	}
	if decision == "accept" && taskStatus == model.TaskStatusMatching {
		if _, err := tx.Exec(ctx, `
			UPDATE tasks SET status = 'IN_REVIEW', updated_at = NOW()
			WHERE id = $1 AND status = 'MATCHING'
		`, taskID); err != nil {
			return err
		}
	}
	if decision == "decline" && taskStatus == model.TaskStatusMatching {
		var activeCount int
		if err := tx.QueryRow(ctx, `
			SELECT COUNT(*) FROM matches
			WHERE task_id = $1 AND status IN ('INVITED', 'ACCEPTED')
		`, taskID).Scan(&activeCount); err != nil {
			return err
		}
		if activeCount == 0 {
			if _, err := tx.Exec(ctx, `
				UPDATE tasks SET status = 'PUBLISHED', updated_at = NOW()
				WHERE id = $1 AND status = 'MATCHING'
			`, taskID); err != nil {
				return err
			}
		}
	}
	return tx.Commit(ctx)
}

func (r *MatchingRepository) AssignExecutor(ctx context.Context, taskID, customerID, matchID string, revision int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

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
		return ErrTaskForbidden
	}
	if taskStatus != model.TaskStatusInReview {
		return ErrTaskState
	}

	var executorID string
	var matchStatus string
	var offer *model.Offer
	err = tx.QueryRow(ctx, `
		SELECT executor_id, status, offer FROM matches
		WHERE id = $1 AND task_id = $2
		FOR UPDATE
	`, matchID, taskID).Scan(&executorID, &matchStatus, &offer)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrMatchNotFound
	}
	if err != nil {
		return err
	}
	var deadline *time.Time
	if offer != nil {
		if offer.Revision != revision || len(offer.Milestones) == 0 || !offer.Milestones[0].Due.After(time.Now()) {
			return fmt.Errorf("%w: условия изменились или срок первой точки прошёл. Обновите предложения", ErrMatchState)
		}
		deadline = &offer.Deadline
	} else if revision != 0 {
		return ErrMatchState
	}
	if matchStatus != string(model.MatchStatusAccepted) {
		return ErrMatchState
	}

	if _, err := tx.Exec(ctx, `
		UPDATE tasks
		SET assigned_executor_id = $2, deadline=COALESCE($3,deadline), status = 'ASSIGNED', updated_at = NOW()
		WHERE id = $1 AND status = 'IN_REVIEW'
	`, taskID, executorID, deadline); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE matches
		SET status = CASE WHEN id = $2 THEN 'SELECTED' ELSE 'NOT_SELECTED' END,
		    closed_at = COALESCE(closed_at, NOW())
		WHERE task_id = $1 AND status IN ('INVITED', 'ACCEPTED')
	`, taskID, matchID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ApplyToTask фиксирует самостоятельный отклик исполнителя: match со статусом
// ACCEPTED (отклик = согласие участвовать) и переводит задачу в IN_REVIEW,
// если она ещё не перешагнула эту стадию.
func (r *MatchingRepository) ApplyToTask(ctx context.Context, taskID, executorProfileID string, match *model.Match) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var status model.TaskStatus
	err = tx.QueryRow(ctx, `SELECT status FROM tasks WHERE id = $1 FOR UPDATE`, taskID).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrTaskNotFound
	}
	if err != nil {
		return err
	}
	switch status {
	case model.TaskStatusPublished, model.TaskStatusMatching, model.TaskStatusInReview:
	default:
		return ErrTaskState
	}

	command, err := tx.Exec(ctx, `
		INSERT INTO matches (task_id, executor_id, match_score, score_coverage, matching_details, status)
		VALUES ($1, $2, $3, $4, $5::jsonb, 'ACCEPTED')
		ON CONFLICT (task_id, executor_id) DO NOTHING
	`, taskID, executorProfileID, match.MatchScore, match.ScoreCoverage, []byte(match.Details))
	if err != nil {
		return err
	}
	if command.RowsAffected() == 0 {
		return ErrMatchState
	}
	if _, err := tx.Exec(ctx, `
		UPDATE tasks SET status = 'IN_REVIEW', updated_at = NOW()
		WHERE id = $1 AND status IN ('PUBLISHED', 'MATCHING')
	`, taskID); err != nil {
		return err
	}
	return tx.Commit(ctx)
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
		       m.status, m.matching_details, m.created_at, m.offer,
		       ep.user_id, COALESCE(ep.headline, ''), COALESCE(ep.experience_years, 0), COALESCE(ep.specialization, ''),
		       ep.hourly_rate::float8, COALESCE(ep.availability, ''), ep.legal_form, ep.legal_verification_status,
		       (SELECT COUNT(*) FROM trust_events te WHERE te.executor_id = ep.id)
		FROM matches m
		JOIN executor_profiles ep ON ep.id = m.executor_id
		WHERE m.task_id = $1
		ORDER BY m.match_score DESC, m.score_coverage DESC,
                 COALESCE((m.matching_details->>'verified_required_skills')::int, 0) DESC, m.executor_id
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
		       m.status, m.matching_details, m.created_at, m.offer,
		       ep.user_id, COALESCE(ep.headline, ''), COALESCE(ep.experience_years, 0), COALESCE(ep.specialization, ''),
		       ep.hourly_rate::float8, COALESCE(ep.availability, ''), ep.legal_form, ep.legal_verification_status,
		       (SELECT COUNT(*) FROM trust_events te WHERE te.executor_id = ep.id),
		       t.id, t.title, t.industry
		FROM matches m
		JOIN executor_profiles ep ON ep.id = m.executor_id
		JOIN tasks t ON t.id = m.task_id
		WHERE ep.user_id = $1 AND (t.status NOT IN ('CANCELLED', 'COMPLETED') OR m.status='SELECTED')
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
			&match.Status, &details, &match.CreatedAt, &match.Offer,
			&executor.UserID, &executor.Headline, &executor.ExperienceYears, &executor.Specialization,
			&executor.HourlyRate, &executor.Availability, &executor.LegalForm, &executor.LegalVerificationStatus,
			&executor.ConfirmedPilotCount,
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
			&match.Status, &details, &match.CreatedAt, &match.Offer,
			&executor.UserID, &executor.Headline, &executor.ExperienceYears, &executor.Specialization,
			&executor.HourlyRate, &executor.Availability, &executor.LegalForm, &executor.LegalVerificationStatus,
			&executor.ConfirmedPilotCount,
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

// MatchChatContext возвращает участников и статус матча для проверки доступа к переписке.
func (r *MatchingRepository) MatchChatContext(ctx context.Context, matchID string) (taskID, taskTitle, customerID, executorUserID, status string, err error) {
	err = r.db.QueryRow(ctx, `
		SELECT m.task_id, t.title, t.customer_id::text, ep.user_id::text, m.status
		FROM matches m
		JOIN tasks t ON t.id = m.task_id
		JOIN executor_profiles ep ON ep.id = m.executor_id
		WHERE m.id = $1
	`, matchID).Scan(&taskID, &taskTitle, &customerID, &executorUserID, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrMatchNotFound
	}
	return
}

func (r *MatchingRepository) ListMatchMessages(ctx context.Context, matchID string) ([]model.MatchMessage, error) {
	rows, err := r.db.Query(ctx, `
		SELECT mm.id, mm.match_id, mm.sender_id, mm.content, mm.created_at,
		       COALESCE(NULLIF(TRIM(CONCAT_WS(' ', u.first_name, u.last_name)), ''), u.email, 'Участник'),
		       CASE WHEN t.customer_id = mm.sender_id THEN 'customer' ELSE 'executor' END
		FROM match_messages mm
		JOIN matches m ON m.id = mm.match_id
		JOIN tasks t ON t.id = m.task_id
		JOIN users u ON u.id = mm.sender_id
		WHERE mm.match_id = $1
		ORDER BY mm.created_at, mm.id
	`, matchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	messages := []model.MatchMessage{}
	for rows.Next() {
		var message model.MatchMessage
		if err := rows.Scan(&message.ID, &message.MatchID, &message.SenderID,
			&message.Content, &message.CreatedAt, &message.SenderName, &message.SenderRole); err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}
	return messages, rows.Err()
}

func (r *MatchingRepository) AddMatchMessage(ctx context.Context, matchID, senderID, content string) (model.MatchMessage, error) {
	var message model.MatchMessage
	err := r.db.QueryRow(ctx, `
		INSERT INTO match_messages (match_id, sender_id, content)
		VALUES ($1, $2, $3)
		RETURNING id
	`, matchID, senderID, content).Scan(&message.ID)
	if err != nil {
		return message, err
	}
	err = r.db.QueryRow(ctx, `
		SELECT mm.id, mm.match_id, mm.sender_id, mm.content, mm.created_at,
		       COALESCE(NULLIF(TRIM(CONCAT_WS(' ', u.first_name, u.last_name)), ''), u.email, 'Участник'),
		       CASE WHEN t.customer_id = mm.sender_id THEN 'customer' ELSE 'executor' END
		FROM match_messages mm
		JOIN matches m ON m.id = mm.match_id
		JOIN tasks t ON t.id = m.task_id
		JOIN users u ON u.id = mm.sender_id
		WHERE mm.id = $1
	`, message.ID).Scan(&message.ID, &message.MatchID, &message.SenderID,
		&message.Content, &message.CreatedAt, &message.SenderName, &message.SenderRole)
	return message, err
}

// Both this conditional update and assignment lock the same match row.
func (r *MatchingRepository) SaveOffer(ctx context.Context, userID, matchID string, offer model.Offer) error {
	tag, err := r.db.Exec(ctx, `
        UPDATE matches m SET offer=$3::jsonb
        FROM executor_profiles e, tasks t
        WHERE m.id=$1 AND e.id=m.executor_id AND e.user_id=$2
          AND t.id=m.task_id AND t.status='IN_REVIEW' AND m.status='ACCEPTED'
          AND COALESCE((m.offer->>'revision')::int,0)=$4
    `, matchID, userID, offer, offer.Revision-1)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("%w: предложение изменилось или выбор завершён", ErrMatchState)
	}
	return nil
}
