package domain

import (
	"errors"
	"time"
)

type Pickup struct {
	ID          string
	FoodItemID  string
	ScheduledAt time.Time
}

func NewPickup(id, foodItemID string, scheduledAt time.Time) (*Pickup, error) {
	if id == "" {
		return nil, errors.New("id cannot be empty")
	}
	if foodItemID == "" {
		return nil, errors.New("foodItemID cannot be empty")
	}

	return &Pickup{
		ID:          id,
		FoodItemID:  foodItemID,
		ScheduledAt: scheduledAt,
	}, nil
}
