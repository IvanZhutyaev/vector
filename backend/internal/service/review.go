package service

import (
	"context"
	"errors"
	"strings"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
)

var ErrReviewInvalid = errors.New("invalid review")

type ReviewService struct {
	reviews   *repository.ReviewRepository
	executors *repository.ExecutorRepository
}

func NewReviewService(reviews *repository.ReviewRepository, executors *repository.ExecutorRepository) *ReviewService {
	return &ReviewService{reviews: reviews, executors: executors}
}

func (s *ReviewService) Create(ctx context.Context, userID, pilotID string, input model.CreateReviewInput) (*model.Review, error) {
	if input.Rating < 1 || input.Rating > 5 {
		return nil, ErrReviewInvalid
	}
	if len(strings.TrimSpace(input.Text)) > 2000 {
		return nil, ErrReviewInvalid
	}
	return s.reviews.CreateForPilot(ctx, userID, pilotID, input.Rating, input.Text)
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
