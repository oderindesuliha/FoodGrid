package service

import (
	"context"

	"FoodGrid/internal/repository"
)

type RatingService interface {
	AddRating(ctx context.Context, donorID string, rating int) error
	GetAverageRating(ctx context.Context, donorID string) (float64, error)
	GetTopDonors(ctx context.Context, limit int) ([]repository.DonorRating, error)
}

type ratingService struct {
	repo repository.RatingRepository
}

func NewRatingService(repo repository.RatingRepository) RatingService {
	return &ratingService{repo: repo}
}

func (s *ratingService) AddRating(ctx context.Context, donorID string, rating int) error {
	return s.repo.AddRating(ctx, donorID, rating)
}

func (s *ratingService) GetAverageRating(ctx context.Context, donorID string) (float64, error) {
	return s.repo.GetAverageRating(ctx, donorID)
}

func (s *ratingService) GetTopDonors(ctx context.Context, limit int) ([]repository.DonorRating, error) {
	return s.repo.GetTopDonors(ctx, limit)
}
