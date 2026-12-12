package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrReviewNotFound  = errors.New("review not found")
	ErrReviewForbidden = errors.New("review access is forbidden")
	ErrReviewState     = errors.New("pilot is not accepted yet")
	ErrReviewExists    = errors.New("review already exists for this pilot")
	ErrReviewInvalid   = errors.New("invalid review")
)

type ReviewRepository struct {
	db *pgxpool.Pool
}

func NewReviewRepository(db *pgxpool.Pool) *ReviewRepository {
	return &ReviewRepository{db: db}
}

// CreateForPilot inserts a review authored by one of the pilot's parties.
// The subject is the counterparty: customers review the executor profile,
// executors review the customer user.
func (r *ReviewRepository) CreateForPilot(ctx context.Context, userID, pilotID string, rating int, text string) (*model.Review, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var customerID, executorProfileID, executorUserID, taskID, pilotStatus string
	err = tx.QueryRow(ctx, `
		SELECT p.customer_id, p.executor_id, ep.user_id, p.task_id, p.status
		FROM pilots p
		JOIN executor_profiles ep ON ep.id = p.executor_id
		WHERE p.id = $1
		FOR UPDATE OF p
	`, pilotID).Scan(&customerID, &executorProfileID, &executorUserID, &taskID, &pilotStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrPilotNotFound
	}
	if err != nil {
		return nil, err
	}

	var authorRole, subjectType, subjectID string
	switch userID {
	case customerID:
		authorRole, subjectType, subjectID = "customer", "executor", executorProfileID
	case executorUserID:
		authorRole, subjectType, subjectID = "executor", "customer", customerID
	default:
		return nil, ErrReviewForbidden
	}
	if pilotStatus != string(model.PilotStatusAccepted) {
		return nil, ErrReviewState
	}

	review := &model.Review{}
	err = tx.QueryRow(ctx, `
		INSERT INTO reviews (pilot_id, task_id, author_id, author_role, subject_type, subject_id, rating, text)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at
	`, pilotID, taskID, userID, authorRole, subjectType, subjectID, rating, strings.TrimSpace(text)).
		Scan(&review.ID, &review.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrReviewExists
		}
		return nil, err
	}
	review.PilotID, review.TaskID = pilotID, taskID
	review.AuthorID, review.AuthorRole = userID, authorRole
	review.SubjectType, review.SubjectID = subjectType, subjectID
	review.Rating, review.Text = rating, strings.TrimSpace(text)

	if err := insertPilotEvent(ctx, tx, pilotID, &userID, "REVIEW_LEFT", map[string]any{
		"author_role": authorRole, "subject_type": subjectType, "rating": rating,
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return review, nil
}

func (r *ReviewRepository) ListBySubject(ctx context.Context, subjectType, subjectID string, limit, offset int) (*model.ReviewList, error) {
	list := &model.ReviewList{Items: make([]model.ReviewWithAuthor, 0)}
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*), AVG(rating)
		FROM reviews WHERE subject_type = $1 AND subject_id = $2
	`, subjectType, subjectID).Scan(&list.Summary.Count, &list.Summary.AvgRating)
	if err != nil {
		return nil, err
	}
	rows, err := r.db.Query(ctx, `
		SELECT rv.id, rv.pilot_id, rv.task_id, rv.author_id, rv.author_role,
		       rv.subject_type, rv.subject_id, rv.rating, rv.text, rv.created_at,
		       rv.author_role,
		       COALESCE(ep.headline, c.name, NULLIF(TRIM(CONCAT_WS(' ', u.first_name, u.last_name)), ''), u.email)
		FROM reviews rv
		JOIN users u ON u.id = rv.author_id
		LEFT JOIN executor_profiles ep ON ep.user_id = u.id AND rv.author_role = 'executor'
		LEFT JOIN companies c ON c.owner_id = u.id AND rv.author_role = 'customer'
		WHERE rv.subject_type = $1 AND rv.subject_id = $2
		ORDER BY rv.created_at DESC, rv.id DESC
		LIMIT $3 OFFSET $4
	`, subjectType, subjectID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var item model.ReviewWithAuthor
		if err := rows.Scan(
			&item.ID, &item.PilotID, &item.TaskID, &item.AuthorID, &item.AuthorRole,
			&item.SubjectType, &item.SubjectID, &item.Rating, &item.Text, &item.CreatedAt,
			&item.Author.Role, &item.Author.Name,
		); err != nil {
			return nil, err
		}
		item.Author.ID = item.AuthorID
		list.Items = append(list.Items, item)
	}
	return list, rows.Err()
}

func (r *ReviewRepository) ListByAuthor(ctx context.Context, authorID string, limit, offset int) (*model.ReviewList, error) {
	list := &model.ReviewList{Items: make([]model.ReviewWithAuthor, 0)}
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*), AVG(rating)
		FROM reviews WHERE author_id = $1
	`, authorID).Scan(&list.Summary.Count, &list.Summary.AvgRating)
	if err != nil {
		return nil, err
	}
	rows, err := r.db.Query(ctx, `
		SELECT rv.id, rv.pilot_id, rv.task_id, rv.author_id, rv.author_role,
		       rv.subject_type, rv.subject_id, rv.rating, rv.text, rv.created_at,
		       rv.author_role,
		       COALESCE(ep.headline, c.name, NULLIF(TRIM(CONCAT_WS(' ', u.first_name, u.last_name)), ''), u.email)
		FROM reviews rv
		JOIN users u ON u.id = rv.author_id
		LEFT JOIN executor_profiles ep ON ep.user_id = u.id AND rv.author_role = 'executor'
		LEFT JOIN companies c ON c.owner_id = u.id AND rv.author_role = 'customer'
		WHERE rv.author_id = $1
		ORDER BY rv.created_at DESC, rv.id DESC
		LIMIT $2 OFFSET $3
	`, authorID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var item model.ReviewWithAuthor
		if err := rows.Scan(
			&item.ID, &item.PilotID, &item.TaskID, &item.AuthorID, &item.AuthorRole,
			&item.SubjectType, &item.SubjectID, &item.Rating, &item.Text, &item.CreatedAt,
			&item.Author.Role, &item.Author.Name,
		); err != nil {
			return nil, err
		}
		item.Author.ID = item.AuthorID
		list.Items = append(list.Items, item)
	}
	return list, rows.Err()
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
