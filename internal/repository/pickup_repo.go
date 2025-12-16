package repository

import (
	"errors"

	"FoodGrid/internal/domain"
	"context"
)

var ErrPickupNotFound = errors.New("pickup not found")

type PickupRepository interface {
	Create(ctx context.Context, pickup *domain.Pickup) error
	FindByID(ctx context.Context, id string) (*domain.Pickup, error)
	FindByFoodItemID(ctx context.Context, foodItemID string) ([]*domain.Pickup, error)
	List(ctx context.Context, limit, offset int) ([]*domain.Pickup, error)
	Update(ctx context.Context, pickup *domain.Pickup) error
	Delete(ctx context.Context, id string) error
}
