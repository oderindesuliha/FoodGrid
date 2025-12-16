package service

import (
	"FoodGrid/internal/domain"
	"FoodGrid/internal/repository"
	"context"
	"errors"
	"fmt"
	"time"
)

var (
	ErrPickupAlreadyExists = errors.New("pickup already exists")
	ErrInvalidPickupTime   = errors.New("pickup time must be in the future")
)

type Notifier interface {
	SendNotification(ctx context.Context, recipient, message string) error
}

type PickupService interface {
	SchedulePickup(ctx context.Context, id, foodItemID string, scheduledAt time.Time) (*domain.Pickup, error)
	GetPickup(ctx context.Context, id string) (*domain.Pickup, error)
	ListPickupsByFoodItem(ctx context.Context, foodItemID string) ([]*domain.Pickup, error)
}

type pickupService struct {
	repo     repository.PickupRepository
	notifier Notifier
}

func NewPickupService(repo repository.PickupRepository) PickupService {
	return &pickupService{
		repo:     repo,
		notifier: nil,
	}
}

func NewPickupServiceWithNotifier(repo repository.PickupRepository, notifier Notifier) PickupService {
	return &pickupService{
		repo:     repo,
		notifier: notifier,
	}
}

func (s *pickupService) SchedulePickup(ctx context.Context, id, foodItemID string, scheduledAt time.Time) (*domain.Pickup, error) {
	if scheduledAt.Before(time.Now()) {
		return nil, ErrInvalidPickupTime
	}

	pickup, err := domain.NewPickup(id, foodItemID, scheduledAt)
	if err != nil {
		return nil, err
	}

	existing, err := s.repo.FindByID(ctx, id)
	if err == nil && existing != nil {
		return nil, ErrPickupAlreadyExists
	}
	if err != nil && !errors.Is(err, repository.ErrPickupNotFound) {
		return nil, err
	}

	if err := s.repo.Create(ctx, pickup); err != nil {
		return nil, err
	}

	if s.notifier != nil {
		message := fmt.Sprintf("Pickup scheduled: %s for food item %s at %s",
			pickup.ID, pickup.FoodItemID, pickup.ScheduledAt.Format(time.RFC3339))
		s.notifier.SendNotification(ctx, foodItemID, message)
	}

	return pickup, nil
}

func (s *pickupService) GetPickup(ctx context.Context, id string) (*domain.Pickup, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *pickupService) ListPickupsByFoodItem(ctx context.Context, foodItemID string) ([]*domain.Pickup, error) {
	return s.repo.FindByFoodItemID(ctx, foodItemID)
}
