package repository

import (
	"context"
	"errors"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/jackc/pgx/v5"
)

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

const messageQuery = `SELECT mm.id, mm.match_id, mm.sender_id, mm.content, mm.created_at,
		       COALESCE(NULLIF(TRIM(CONCAT_WS(' ', u.first_name, u.last_name)), ''), u.email, 'Участник'),
		       CASE WHEN t.customer_id = mm.sender_id THEN 'customer' ELSE 'executor' END
		FROM match_messages mm
		JOIN matches m ON m.id = mm.match_id
		JOIN tasks t ON t.id = m.task_id
		JOIN users u ON u.id = mm.sender_id`

func (r *MatchingRepository) ListMatchMessages(ctx context.Context, matchID string) ([]model.MatchMessage, error) {
	rows, err := r.db.Query(ctx, messageQuery+`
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
	err = r.db.QueryRow(ctx, messageQuery+`
		WHERE mm.id = $1
	`, message.ID).Scan(&message.ID, &message.MatchID, &message.SenderID,
		&message.Content, &message.CreatedAt, &message.SenderName, &message.SenderRole)
	return message, err
}
