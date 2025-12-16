package domain

import (
	"github.com/google/uuid"
	"time"
)

type Rating struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	RaterID   uuid.UUID `json:"rater_id" gorm:"type:uuid;not null"`
	RateeID   uuid.UUID `json:"ratee_id" gorm:"type:uuid;not null"`
	Score     int       `json:"score" gorm:"not null;check:score >= 1 AND score <= 5"`
	Comment   string    `json:"comment,omitempty"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}
