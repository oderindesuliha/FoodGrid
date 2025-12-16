package repository

import (
	"errors"

	"FoodGrid/internal/domain"
	"context"
)

var ErrFoodItemNotFound = errors.New("food item not found")

type FoodItemRepository interface {
	Create(ctx context.Context, item *domain.FoodItemSimple) error
	FindByID(ctx context.Context, id string) (*domain.FoodItemSimple, error)
	FindByDonorID(ctx context.Context, donorID string) ([]*domain.FoodItemSimple, error)
	List(ctx context.Context, limit, offset int) ([]*domain.FoodItemSimple, error)
	Update(ctx context.Context, item *domain.FoodItemSimple) error
	Delete(ctx context.Context, id string) error
}
