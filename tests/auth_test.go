package tests

import (
	"FoodGrid/internal/domain"
	"FoodGrid/internal/repository"
	"FoodGrid/internal/service"
	"FoodGrid/internal/util"
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAuthService_RegisterAndLogin(t *testing.T) {
	db := ConnectTestDB(t)
	defer db.Close()

	userRepo := repository.NewUserRepository(db)
	jwtService := util.NewJWTService("test-secret-key-min-32-characters", 24*time.Hour)
	authService := service.NewAuthService(userRepo, jwtService, nil)

	ctx := context.Background()

	// Register user
	user := &domain.User{
		Name:     "Auth Test User",
		Email:    "auth_test@example.com",
		Phone:    "08123456789",
		Location: domain.Location{Address: "Test Address"},
		Password: "SecurePass@123",
		UserType: domain.UserTypeDonor,
	}

	token, err := authService.RegisterWithVerification(ctx, user)
	require.NoError(t, err)
	require.NotEmpty(t, token)

	// Login with correct credentials
	loginToken, loggedUser, err := authService.LoginWithToken(ctx, "auth_test@example.com", "SecurePass@123")
	require.NoError(t, err)
	require.NotEmpty(t, loginToken)
	require.NotNil(t, loggedUser)
	require.Equal(t, "auth_test@example.com", loggedUser.Email)

	// Cleanup
	_, _ = db.Exec("DELETE FROM users WHERE email = $1", user.Email)
}

func TestAuthService_TokenValidation(t *testing.T) {
	db := ConnectTestDB(t)
	defer db.Close()

	userRepo := repository.NewUserRepository(db)
	jwtService := util.NewJWTService("test-secret-key-min-32-characters", 24*time.Hour)
	authService := service.NewAuthService(userRepo, jwtService, nil)

	ctx := context.Background()

	// Register user
	user := &domain.User{
		Name:     "Token Test User",
		Email:    "token_test@example.com",
		Phone:    "08123456789",
		Location: domain.Location{Address: "Test Address"},
		Password: "TokenPass@123",
		UserType: domain.UserTypeReceiver,
	}

	token, err := authService.RegisterWithVerification(ctx, user)
	require.NoError(t, err)

	// Validate token
	claims, err := authService.ValidateToken(ctx, token)
	require.NoError(t, err)
	require.NotNil(t, claims)
	require.Equal(t, user.Email, claims.Email)
	require.Equal(t, "receiver", claims.UserType)

	// Cleanup
	_, _ = db.Exec("DELETE FROM users WHERE email = $1", user.Email)
}

func TestAuthService_EmailVerification(t *testing.T) {
	db := ConnectTestDB(t)
	defer db.Close()

	userRepo := repository.NewUserRepository(db)
	jwtService := util.NewJWTService("test-secret-key-min-32-characters", 24*time.Hour)
	authService := service.NewAuthService(userRepo, jwtService, nil)

	ctx := context.Background()

	// Register user
	user := &domain.User{
		Name:     "Verify Test User",
		Email:    "verify_test@example.com",
		Phone:    "08123456789",
		Location: domain.Location{Address: "Test Address"},
		Password: "VerifyPass@123",
		UserType: domain.UserTypeDonor,
	}

	_, err := authService.RegisterWithVerification(ctx, user)
	require.NoError(t, err)

	// User should not be verified initially
	savedUser, err := userRepo.FindByEmail(ctx, user.Email)
	require.NoError(t, err)
	require.False(t, savedUser.Verified)

	// Verify email
	err = authService.VerifyEmail(ctx, savedUser.ID)
	require.NoError(t, err)

	// Check user is now verified
	verifiedUser, err := userRepo.FindByEmail(ctx, user.Email)
	require.NoError(t, err)
	require.True(t, verifiedUser.Verified)

	// Cleanup
	_, _ = db.Exec("DELETE FROM users WHERE email = $1", user.Email)
}

func TestAuthService_RefreshToken(t *testing.T) {
	db := ConnectTestDB(t)
	defer db.Close()

	userRepo := repository.NewUserRepository(db)
	jwtService := util.NewJWTService("test-secret-key-min-32-characters", 24*time.Hour)
	authService := service.NewAuthService(userRepo, jwtService, nil)

	ctx := context.Background()

	// Cleanup first in case of previous test failure
	_, _ = db.Exec("DELETE FROM users WHERE email = $1", "refresh_test@example.com")

	// Register user
	user := &domain.User{
		Name:     "Refresh Test User",
		Email:    "refresh_test@example.com",
		Phone:    "08123456789",
		Location: domain.Location{Address: "Test Address"},
		Password: "RefreshPass@123",
		UserType: domain.UserTypeDonor,
	}

	oldToken, err := authService.RegisterWithVerification(ctx, user)
	require.NoError(t, err)

	// Wait a bit to ensure different timestamp
	time.Sleep(1 * time.Second)

	// Refresh token
	newToken, err := authService.RefreshToken(ctx, oldToken)
	require.NoError(t, err)
	require.NotEmpty(t, newToken)

	// New token should be valid
	claims, err := authService.ValidateToken(ctx, newToken)
	require.NoError(t, err)
	require.Equal(t, user.Email, claims.Email)

	// Cleanup
	_, _ = db.Exec("DELETE FROM users WHERE email = $1", user.Email)
}
