package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
)

var ErrMatchChatInvalid = errors.New("match message is invalid")

// matchChatAccess проверяет, что userID — участник матча (заказчик задачи
// или исполнитель), и возвращает контекст для уведомлений.
func (s *MatchingService) matchChatAccess(ctx context.Context, userID, matchID string) (taskID, taskTitle, customerID, executorUserID, status string, err error) {
	taskID, taskTitle, customerID, executorUserID, status, err = s.matches.MatchChatContext(ctx, matchID)
	if err != nil {
		return
	}
	if userID != customerID && userID != executorUserID {
		err = repository.ErrMatchForbidden
	}
	return
}

func chatStatusAllowed(status string) bool {
	return status == string(model.MatchStatusAccepted) || status == string(model.MatchStatusSelected)
}

func (s *MatchingService) ListMatchMessages(ctx context.Context, userID, matchID string) ([]model.MatchMessage, error) {
	_, _, _, _, status, err := s.matchChatAccess(ctx, userID, matchID)
	if err != nil {
		return nil, err
	}
	if !chatStatusAllowed(status) {
		return nil, repository.ErrMatchState
	}
	return s.matches.ListMatchMessages(ctx, matchID)
}

func (s *MatchingService) SendMatchMessage(ctx context.Context, userID, matchID, content string) (model.MatchMessage, error) {
	content = strings.TrimSpace(content)
	if content == "" || len([]rune(content)) > 4000 {
		return model.MatchMessage{}, ErrMatchChatInvalid
	}
	taskID, taskTitle, customerID, executorUserID, status, err := s.matchChatAccess(ctx, userID, matchID)
	if err != nil {
		return model.MatchMessage{}, err
	}
	if !chatStatusAllowed(status) {
		return model.MatchMessage{}, repository.ErrMatchState
	}
	message, err := s.matches.AddMatchMessage(ctx, matchID, userID, content)
	if err != nil {
		return model.MatchMessage{}, err
	}
	// Уведомляем вторую сторону: заказчик видит карточку запроса,
	// исполнитель — карточку возможности.
	recipient, link := customerID, "/request/"+taskID
	if userID == customerID {
		recipient, link = executorUserID, "/opportunity/"+taskID
	}
	s.notifications.NotifyBestEffort(ctx, recipient, "match_message",
		"Новое сообщение",
		fmt.Sprintf("Вам написали в переписке по задаче «%s».", taskTitle),
		link)
	return message, nil
}
