package service

import (
	"FoodGrid/internal/domain"
	"FoodGrid/internal/repository"
	"FoodGrid/internal/util"
	"context"
	"errors"

	"github.com/google/uuid"
)

var (
	ErrUserAlreadyExists  = errors.New("user with this email already exists")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserNotFound       = errors.New("user not found")
)

type UserService interface {
	Register(ctx context.Context, user *domain.User) error
	Login(ctx context.Context, email, password string) (*domain.User, error)
	GetProfile(ctx context.Context, userID uuid.UUID) (*domain.User, error)
	UpdateProfile(ctx context.Context, user *domain.User) error
	VerifyUser(ctx context.Context, userID uuid.UUID) error
	GetUsersByType(ctx context.Context, userType domain.UserType, limit, offset int) ([]*domain.User, error)
}

type userService struct {
	userRepository repository.UserRepository
}

func NewUserService(userRepository repository.UserRepository) UserService {
	return &userService{
		userRepository: userRepository,
	}
}

func (s *userService) Register(ctx context.Context, user *domain.User) error {
	// Validate user input
	if err := user.Validate(); err != nil {
		return err
	}

	// Check if user already exists
	existingUser, _ := s.userRepository.FindByEmail(ctx, user.Email)
	if existingUser != nil {
		return ErrUserAlreadyExists
	}

	// Hash password
	hashedPassword, err := util.HashPassword(user.Password)
	if err != nil {
		return err
	}
	user.Password = hashedPassword

	// Geocode address if needed - placeholder for future implementation
	// if user.Location.Latitude == 0 && user.Location.Longitude == 0 && user.Location.Address != "" {
	// 	location, err := GeocodeAddress(user.Location.Address)
	// 	if err == nil {
	// 		user.Location = location
	// 	}
	// }

	// Create user
	return s.userRepository.RegisterUser(ctx, user)
}

func (s *userService) Login(ctx context.Context, email, password string) (*domain.User, error) {
	// Find user by email
	user, err := s.userRepository.FindByEmail(ctx, email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	// Compare password
	if err := util.CheckPassword(user.Password, password); err != nil {
		return nil, ErrInvalidCredentials
	}

	return user, nil
}

func (s *userService) GetProfile(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	user, err := s.userRepository.FindByID(ctx, userID)
	if err != nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}

func (s *userService) UpdateProfile(ctx context.Context, user *domain.User) error {
	// Validate user input
	if err := user.Validate(); err != nil {
		return err
	}

	// Check if user exists
	existingUser, err := s.userRepository.FindByID(ctx, user.ID)
	if err != nil {
		return ErrUserNotFound
	}

	// Don't allow email change if it's taken by another user
	if user.Email != existingUser.Email {
		emailTaken, _ := s.userRepository.FindByEmail(ctx, user.Email)
		if emailTaken != nil {
			return ErrUserAlreadyExists
		}
	}

	// Update user
	return s.userRepository.Update(ctx, user)
}

func (s *userService) VerifyUser(ctx context.Context, userID uuid.UUID) error {
	user, err := s.userRepository.FindByID(ctx, userID)
	if err != nil {
		return ErrUserNotFound
	}

	user.Verified = true
	return s.userRepository.Update(ctx, user)
}

func (s *userService) GetUsersByType(ctx context.Context, userType domain.UserType, limit, offset int) ([]*domain.User, error) {
	return s.userRepository.FindByType(ctx, userType, limit, offset)
}
