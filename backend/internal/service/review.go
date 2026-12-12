package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
)

var ErrReviewInvalid = errors.New("invalid review")

type ReviewService struct {
	reviews       *repository.ReviewRepository
	executors     *repository.ExecutorRepository
	notifications *NotificationService
}

func NewReviewService(reviews *repository.ReviewRepository, executors *repository.ExecutorRepository, notifications *NotificationService) *ReviewService {
	return &ReviewService{reviews: reviews, executors: executors, notifications: notifications}
}

func (s *ReviewService) Create(ctx context.Context, userID, pilotID string, input model.CreateReviewInput) (*model.Review, error) {
	if input.Rating < 1 || input.Rating > 5 {
		return nil, ErrReviewInvalid
	}
	if len(strings.TrimSpace(input.Text)) > 2000 {
		return nil, ErrReviewInvalid
	}
	review, err := s.reviews.CreateForPilot(ctx, userID, pilotID, input.Rating, input.Text)
	if err != nil {
		return nil, err
	}
	subjectUserID := review.SubjectID
	if review.SubjectType == "executor" {
		if profile, perr := s.executors.GetByID(ctx, review.SubjectID); perr == nil {
			subjectUserID = profile.UserID
		}
	}
	s.notifications.NotifyBestEffort(ctx, subjectUserID, "review",
		"Новый отзыв",
		fmt.Sprintf("Вам оставлен отзыв (%d/5) по завершённому пилоту.", review.Rating),
		"")
	return review, nil
}

func (s *ReviewService) ListForExecutor(ctx context.Context, profileID string, limit, offset int) (*model.ReviewList, error) {
	if _, err := s.executors.GetByID(ctx, profileID); err != nil {
		return nil, err
	}
	return s.reviews.ListBySubject(ctx, "executor", profileID, limit, offset)
}

func (s *ReviewService) ListMine(ctx context.Context, userID string, limit, offset int) (*model.ReviewList, error) {
	return s.reviews.ListByAuthor(ctx, userID, limit, offset)
}
