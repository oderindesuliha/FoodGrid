package dto

import (
	"FoodGrid/internal/domain"
	"time"

	"github.com/google/uuid"
)

// RegisterUserRequest represents the request payload for user registration
type RegisterUserRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Phone    string `json:"phone" binding:"required"`
	Address  string `json:"address" binding:"required"`
	Password string `json:"password" binding:"required,min=8"`
	UserType string `json:"user_type" binding:"required,oneof=donor receiver admin"`
}

// LoginRequest represents the request payload for user login
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// UpdateUserRequest represents the request payload for updating user profile
type UpdateUserRequest struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	Address string `json:"address"`
}

// UserResponse represents the response payload for user data
type UserResponse struct {
	ID        uuid.UUID        `json:"id"`
	Name      string           `json:"name"`
	Email     string           `json:"email"`
	Phone     string           `json:"phone"`
	Location  LocationResponse `json:"location"`
	Verified  bool             `json:"verified"`
	Rating    float64          `json:"rating"`
	UserType  string           `json:"user_type"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}

// LocationResponse represents location data in responses
type LocationResponse struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Address   string  `json:"address"`
}

// LoginResponse represents the response after successful login
type LoginResponse struct {
	User  UserResponse `json:"user"`
	Token string       `json:"token,omitempty"`
}

// ToUserResponse converts domain.User to UserResponse (hides sensitive data like password)
func ToUserResponse(user *domain.User) UserResponse {
	return UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Phone: user.Phone,
		Location: LocationResponse{
			Latitude:  user.Location.Latitude,
			Longitude: user.Location.Longitude,
			Address:   user.Location.Address,
		},
		Verified:  user.Verified,
		Rating:    user.Rating,
		UserType:  user.UserType.String(),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

// ToUserDomain converts RegisterUserRequest to domain.User
func (r *RegisterUserRequest) ToUserDomain() (*domain.User, error) {
	userType, err := domain.ParseUserType(r.UserType)
	if err != nil {
		return nil, err
	}

	return &domain.User{
		Name:     r.Name,
		Email:    r.Email,
		Phone:    r.Phone,
		Password: r.Password,
		Location: domain.Location{
			Address: r.Address,
		},
		UserType: userType,
	}, nil
}

// ToUserListResponse converts a slice of domain.User to a slice of UserResponse
func ToUserListResponse(users []*domain.User) []UserResponse {
	responses := make([]UserResponse, len(users))
	for i, user := range users {
		responses[i] = ToUserResponse(user)
	}
	return responses
}
