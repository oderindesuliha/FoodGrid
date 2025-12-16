package repository

import (
	"context"
	"errors"
)

var ErrInvalidRating = errors.New("rating must be between 1 and 5")

type DonorRating struct {
	DonorID       string
	AverageRating float64
	TotalRatings  int
}

type RatingRepository interface {
	AddRating(ctx context.Context, donorID string, rating int) error
	GetAverageRating(ctx context.Context, donorID string) (float64, error)
	GetTopDonors(ctx context.Context, limit int) ([]DonorRating, error)
}
