package service

import (
	"context"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
)

type NotificationService struct {
	notifications *repository.NotificationRepository
}

func NewNotificationService(notifications *repository.NotificationRepository) *NotificationService {
	return &NotificationService{notifications: notifications}
}

// NotifyBestEffort пишет уведомление, не прерывая основной сценарий при ошибке.
func (s *NotificationService) NotifyBestEffort(ctx context.Context, userID, typ, title, message, link string) {
	if s == nil || s.notifications == nil || userID == "" {
		return
	}
	_ = s.notifications.Insert(ctx, &model.Notification{
		UserID: userID, Type: typ, Title: title, Message: message, Link: link,
	})
}

func (s *NotificationService) List(ctx context.Context, userID string, unreadOnly bool, limit int) ([]*model.Notification, int, error) {
	return s.notifications.ListForUser(ctx, userID, unreadOnly, limit)
}

func (s *NotificationService) MarkRead(ctx context.Context, userID, id string) error {
	ok, err := s.notifications.MarkRead(ctx, userID, id)
	if err != nil {
		return err
	}
	if !ok {
		return repository.ErrNotificationNotFound
	}
	return nil
}

func (s *NotificationService) MarkAllRead(ctx context.Context, userID string) error {
	return s.notifications.MarkAllRead(ctx, userID)
}
