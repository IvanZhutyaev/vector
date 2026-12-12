package service

import (
	"context"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
)

type NotificationService struct {
	notifications *repository.NotificationRepository
	users         *repository.UserRepository
}

func NewNotificationService(notifications *repository.NotificationRepository, users *repository.UserRepository) *NotificationService {
	return &NotificationService{notifications: notifications, users: users}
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

// NotifyAdminsBestEffort рассылает уведомление всем пользователям с ролью admin.
func (s *NotificationService) NotifyAdminsBestEffort(ctx context.Context, typ, title, message, link string) {
	if s == nil || s.users == nil {
		return
	}
	ids, err := s.users.ListIDsByRole(ctx, model.RoleAdmin)
	if err != nil {
		return
	}
	for _, id := range ids {
		s.NotifyBestEffort(ctx, id, typ, title, message, link)
	}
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
