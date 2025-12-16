package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type FoodStatus string

const (
	FoodAvailable FoodStatus = "available"
	FoodReserved  FoodStatus = "reserved"
	FoodCollected FoodStatus = "collected"
	FoodExpired   FoodStatus = "expired"
)

type FoodItem struct {
	ID          uuid.UUID  `json:"id" gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	DonorID     uuid.UUID  `json:"donor_id" gorm:"type:uuid;not null"`
	Name        string     `json:"name" gorm:"not null"`
	Description string     `json:"description"`
	Quantity    int        `json:"quantity" gorm:"not null"`
	Category    string     `json:"category" gorm:"not null"`
	Expiration  time.Time  `json:"expiration" gorm:"not null"`
	Location    Location   `json:"location" gorm:"embedded;embeddedPrefix:location_"`
	ImageURL    string     `json:"image_url,omitempty"`
	PickupTime  time.Time  `json:"pickup_time" gorm:"not null"`
	Status      FoodStatus `json:"status" gorm:"type:food_status;default:'available'"`
	CreatedAt   time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
}

type FoodItemSimple struct {
	ID        string
	DonorID   string
	Name      string
	Quantity  int
	ExpiresAt time.Time
}

func NewFoodItem(id, donorID, name string, quantity int, expiresAt time.Time) (*FoodItemSimple, error) {
	if id == "" {
		return nil, errors.New("id cannot be empty")
	}
	if donorID == "" {
		return nil, errors.New("donorID cannot be empty")
	}
	if name == "" {
		return nil, errors.New("name cannot be empty")
	}
	if quantity <= 0 {
		return nil, errors.New("quantity must be greater than 0")
	}

	return &FoodItemSimple{
		ID:        id,
		DonorID:   donorID,
		Name:      name,
		Quantity:  quantity,
		ExpiresAt: expiresAt,
	}, nil
}
