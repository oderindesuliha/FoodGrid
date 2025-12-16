package repository

import (
	"errors"

	"FoodGrid/internal/domain"
	"context"
)

var ErrDonorNotFound = errors.New("donor not found")

type DonorRepository interface {
	Create(ctx context.Context, donor *domain.Donor) error
	FindByID(ctx context.Context, id string) (*domain.Donor, error)
	List(ctx context.Context, limit, offset int) ([]*domain.Donor, error)
	Update(ctx context.Context, donor *domain.Donor) error
	Delete(ctx context.Context, id string) error
}
