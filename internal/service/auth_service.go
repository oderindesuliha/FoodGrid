package service

import (
	"FoodGrid/internal/domain"
	"FoodGrid/internal/repository"
	"FoodGrid/internal/util"
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"
)

var (
	ErrVerificationFailed  = errors.New("verification failed")
	ErrTokenExpired        = errors.New("verification token expired")
	ErrPasswordResetFailed = errors.New("password reset failed")
)

type AuthService interface {
	RegisterWithVerification(ctx context.Context, user *domain.User) (string, error)
	LoginWithToken(ctx context.Context, email, password string) (string, *domain.User, error)
	VerifyEmail(ctx context.Context, userID uuid.UUID) error
	RefreshToken(ctx context.Context, token string) (string, error)
	ValidateToken(ctx context.Context, token string) (*util.Claims, error)
	RequestPasswordReset(ctx context.Context, email string) error
	ResetPassword(ctx context.Context, userID uuid.UUID, newPassword string) error
}

type authService struct {
	userRepo     repository.UserRepository
	jwtService   util.JWTService
	emailService util.EmailService
}

func NewAuthService(userRepo repository.UserRepository, jwtService util.JWTService, emailService util.EmailService) AuthService {
	return &authService{
		userRepo:     userRepo,
		jwtService:   jwtService,
		emailService: emailService,
	}
}

func (s *authService) RegisterWithVerification(ctx context.Context, user *domain.User) (string, error) {
	// Validate user input
	if err := user.Validate(); err != nil {
		return "", err
	}

	// Check if user already exists
	existingUser, _ := s.userRepo.FindByEmail(ctx, user.Email)
	if existingUser != nil {
		return "", ErrUserAlreadyExists
	}

	// Hash password
	hashedPassword, err := util.HashPassword(user.Password)
	if err != nil {
		return "", err
	}
	user.Password = hashedPassword

	// Create user
	if err := s.userRepo.RegisterUser(ctx, user); err != nil {
		return "", err
	}

	// Generate verification token
	token, err := s.jwtService.GenerateToken(user.ID, user.Email, user.UserType.String())
	if err != nil {
		return "", err
	}

	// Send verification email
	appURL := os.Getenv("APP_URL")
	if appURL == "" {
		appURL = "http://localhost:8080"
	}
	verificationLink := fmt.Sprintf("%s/v1/auth/verify?token=%s", appURL, token)

	if s.emailService != nil {
		if err := s.emailService.SendVerificationEmail(user.Email, user.Name, verificationLink); err != nil {
			// Log error but don't fail registration
			fmt.Printf("Failed to send verification email: %v\n", err)
		}
	}

	return token, nil
}

func (s *authService) LoginWithToken(ctx context.Context, email, password string) (string, *domain.User, error) {
	// Find user by email
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return "", nil, ErrInvalidCredentials
	}

	// Compare password
	if err := util.CheckPassword(user.Password, password); err != nil {
		return "", nil, ErrInvalidCredentials
	}

	// Generate JWT token
	token, err := s.jwtService.GenerateToken(user.ID, user.Email, user.UserType.String())
	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}

func (s *authService) VerifyEmail(ctx context.Context, userID uuid.UUID) error {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return ErrUserNotFound
	}

	if user.Verified {
		return nil // Already verified
	}

	user.Verified = true
	if err := s.userRepo.Update(ctx, user); err != nil {
		return ErrVerificationFailed
	}

	// Send welcome email
	if s.emailService != nil {
		if err := s.emailService.SendWelcomeEmail(user.Email, user.Name); err != nil {
			// Log error but don't fail verification
			fmt.Printf("Failed to send welcome email: %v\n", err)
		}
	}

	return nil
}

func (s *authService) RefreshToken(ctx context.Context, token string) (string, error) {
	return s.jwtService.RefreshToken(token)
}

func (s *authService) ValidateToken(ctx context.Context, token string) (*util.Claims, error) {
	return s.jwtService.ValidateToken(token)
}

func (s *authService) RequestPasswordReset(ctx context.Context, email string) error {
	// Find user by email
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return ErrUserNotFound
	}

	// Generate password reset token (short-lived, 1 hour)
	jwtService := util.NewJWTService(os.Getenv("JWT_SECRET"), 1*time.Hour)
	token, err := jwtService.GenerateToken(user.ID, user.Email, user.UserType.String())
	if err != nil {
		return err
	}

	// Send password reset email
	appURL := os.Getenv("APP_URL")
	if appURL == "" {
		appURL = "http://localhost:8080"
	}
	resetLink := fmt.Sprintf("%s/v1/auth/reset-password?token=%s", appURL, token)

	if s.emailService != nil {
		if err := s.emailService.SendPasswordResetEmail(user.Email, user.Name, resetLink); err != nil {
			// Log error but don't fail the request
			fmt.Printf("Failed to send password reset email: %v\n", err)
			return err
		}
	}

	return nil
}

func (s *authService) ResetPassword(ctx context.Context, userID uuid.UUID, newPassword string) error {
	// Find user
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return ErrUserNotFound
	}

	// Validate new password strength only
	if len(newPassword) < domain.MinPasswordLength {
		return domain.ErrWeakPassword
	}

	// Check password complexity
	tempUser := &domain.User{
		Email:    user.Email,
		Name:     user.Name,
		Phone:    user.Phone,
		Location: user.Location,
		Password: newPassword,
		UserType: user.UserType,
	}
	if err := tempUser.Validate(); err != nil {
		return err
	}

	// Hash new password
	hashedPassword, err := util.HashPassword(newPassword)
	if err != nil {
		return err
	}

	// Update password
	user.Password = hashedPassword
	if err := s.userRepo.Update(ctx, user); err != nil {
		return ErrPasswordResetFailed
	}

	return nil
}

// Helper function to initialize auth service from environment
func NewAuthServiceFromEnv(userRepo repository.UserRepository) (AuthService, error) {
	// JWT Service
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "default-secret-key-change-in-production"
	}

	expirationHours := 24
	if expStr := os.Getenv("JWT_EXPIRATION_HOURS"); expStr != "" {
		fmt.Sscanf(expStr, "%d", &expirationHours)
	}

	jwtService := util.NewJWTService(jwtSecret, time.Duration(expirationHours)*time.Hour)

	// Email Service (optional)
	var emailService util.EmailService
	emailService, err := util.NewEmailServiceFromEnv()
	if err != nil {
		// Email service is optional, log warning
		fmt.Printf("Warning: Email service not configured: %v\n", err)
		emailService = nil
	}

	return NewAuthService(userRepo, jwtService, emailService), nil
}
