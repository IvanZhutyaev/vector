package service

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
)

func validateOffer(in *model.Offer, task *model.Task, now time.Time) error {
	in.Scope = strings.TrimSpace(in.Scope)
	if in.Revision < 0 || in.Revision >= 2147483647 || len([]rune(in.Scope)) > 1500 || in.Scope == "" || len(in.Milestones) < 1 || len(in.Milestones) > 8 {
		return fmt.Errorf("%w: укажите результат работы и от 1 до 8 контрольных точек", ErrMatchingInvalid)
	}
	if validateAgreedPilotAmount(in.Amount, task) != nil || math.Round(in.Amount*100)/100 != in.Amount {
		return fmt.Errorf("%w: проверьте цену и границы бюджета", ErrMatchingInvalid)
	}
	if task.Deadline != nil && in.Deadline.After(*task.Deadline) {
		return fmt.Errorf("%w: срок предложения выходит за срок задачи", ErrMatchingInvalid)
	}
	previous := now
	for i := range in.Milestones {
		m := &in.Milestones[i]
		m.Title = strings.TrimSpace(m.Title)
		if m.Title == "" || len([]rune(m.Title)) > 140 || !m.Due.After(previous) || !m.Due.Before(in.Deadline) {
			return fmt.Errorf("%w: проверьте названия и порядок дат до финальной сдачи", ErrMatchingInvalid)
		}
		previous = m.Due
	}
	return nil
}

func (s *MatchingService) SaveOffer(ctx context.Context, userID, matchID string, offer model.Offer) (*model.Offer, error) {
	if err := s.ensureExecutor(ctx, userID); err != nil {
		return nil, err
	}
	taskID, title, owner, executor, status, err := s.matchChatAccess(ctx, userID, matchID)
	if err != nil {
		return nil, err
	}
	if userID != executor {
		return nil, repository.ErrMatchForbidden
	}
	if status != "ACCEPTED" {
		return nil, repository.ErrMatchState
	}
	task, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if err = validateOffer(&offer, task, time.Now()); err != nil {
		return nil, err
	}
	offer.Revision++
	if err = s.matches.SaveOffer(ctx, userID, matchID, offer); err != nil {
		return nil, err
	}
	s.notifications.NotifyBestEffort(ctx, owner, "invitation_response", "Предложение по пилоту",
		fmt.Sprintf("Исполнитель предложил условия по задаче «%s». Версия %d.", title, offer.Revision), "/request/"+taskID)
	return &offer, nil
}
