package repository

import (
	"context"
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

	task, err := lockTask(ctx, tx, taskID)
	if err != nil {
		return err
	}
	if task.status != model.TaskStatusMatching && task.status != model.TaskStatusInReview {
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
	if decision == "accept" && task.status == model.TaskStatusMatching {
		if _, err := tx.Exec(ctx, `
			UPDATE tasks SET status = 'IN_REVIEW', updated_at = NOW()
			WHERE id = $1 AND status = 'MATCHING'
		`, taskID); err != nil {
			return err
		}
	}
	if decision == "decline" && task.status == model.TaskStatusMatching {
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

	task, err := lockTask(ctx, tx, taskID)
	if err != nil {
		return err
	}
	if task.customerID != customerID {
		return ErrTaskForbidden
	}
	if task.status != model.TaskStatusInReview {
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

	task, err := lockTask(ctx, tx, taskID)
	if err != nil {
		return err
	}
	switch task.status {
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

	task, err := lockTask(ctx, tx, taskID)
	if err != nil {
		return err
	}
	if task.customerID != customerID {
		return ErrTaskForbidden
	}
	if task.status != model.TaskStatusPublished {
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
