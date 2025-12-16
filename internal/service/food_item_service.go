package service

import (
	"FoodGrid/internal/domain"
	"FoodGrid/internal/repository"
	"context"
	"errors"
	"time"
)

var ErrFoodItemAlreadyExists = errors.New("food item already exists")

type FoodItemService interface {
	AddFoodItem(ctx context.Context, id, donorID, name string, quantity int, expiresAt time.Time) (*domain.FoodItemSimple, error)
	GetFoodItem(ctx context.Context, id string) (*domain.FoodItemSimple, error)
	ListFoodByDonor(ctx context.Context, donorID string) ([]*domain.FoodItemSimple, error)
	ListAvailableFoodNearby(ctx context.Context, limit, offset int) ([]*domain.FoodItemSimple, error)
}

type foodItemService struct {
	repo repository.FoodItemRepository
}

func NewFoodItemService(repo repository.FoodItemRepository) FoodItemService {
	return &foodItemService{
		repo: repo,
	}
}

func (s *foodItemService) AddFoodItem(ctx context.Context, id, donorID, name string, quantity int, expiresAt time.Time) (*domain.FoodItemSimple, error) {
	item, err := domain.NewFoodItem(id, donorID, name, quantity, expiresAt)
	if err != nil {
		return nil, err
	}

	existing, err := s.repo.FindByID(ctx, id)
	if err == nil && existing != nil {
		return nil, ErrFoodItemAlreadyExists
	}
	if err != nil && !errors.Is(err, repository.ErrFoodItemNotFound) {
		return nil, err
	}

	if err := s.repo.Create(ctx, item); err != nil {
		return nil, err
	}

	return item, nil
}

func (s *foodItemService) GetFoodItem(ctx context.Context, id string) (*domain.FoodItemSimple, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *foodItemService) ListFoodByDonor(ctx context.Context, donorID string) ([]*domain.FoodItemSimple, error) {
	return s.repo.FindByDonorID(ctx, donorID)
}

func (s *foodItemService) ListAvailableFoodNearby(ctx context.Context, limit, offset int) ([]*domain.FoodItemSimple, error) {
	return s.repo.List(ctx, limit, offset)
}
