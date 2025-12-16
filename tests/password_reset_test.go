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

func TestPasswordReset_RequestAndReset(t *testing.T) {
	db := ConnectTestDB(t)
	defer db.Close()

	// Cleanup first
	testEmail := "password_reset_test@example.com"
	_, _ = db.Exec("DELETE FROM users WHERE email = $1", testEmail)

	userRepo := repository.NewUserRepository(db)
	jwtService := util.NewJWTService("test-secret-key-min-32-characters", 24*time.Hour)

	// Create email service if configured
	emailService, _ := util.NewEmailServiceFromEnv()

	authService := service.NewAuthService(userRepo, jwtService, emailService)
	ctx := context.Background()

	// Step 1: Register user
	user := &domain.User{
		Name:     "Password Reset Test",
		Email:    testEmail,
		Phone:    "08123456789",
		Location: domain.Location{Address: "Test Address"},
		Password: "OldPassword@123",
		UserType: domain.UserTypeDonor,
	}

	_, err := authService.RegisterWithVerification(ctx, user)
	require.NoError(t, err)

	// Step 2: Request password reset
	err = authService.RequestPasswordReset(ctx, testEmail)
	require.NoError(t, err)
	t.Log("✅ Password reset email sent (if email service configured)")

	// Step 3: Reset password
	newPassword := "NewPassword@456"
	err = authService.ResetPassword(ctx, user.ID, newPassword)
	require.NoError(t, err)
	t.Log("✅ Password reset successfully")

	// Step 4: Try logging in with old password (should fail)
	_, _, err = authService.LoginWithToken(ctx, testEmail, "OldPassword@123")
	require.Error(t, err)
	require.Equal(t, service.ErrInvalidCredentials, err)
	t.Log("✅ Old password no longer works")

	// Step 5: Login with new password (should succeed)
	token, loggedUser, err := authService.LoginWithToken(ctx, testEmail, newPassword)
	require.NoError(t, err)
	require.NotEmpty(t, token)
	require.NotNil(t, loggedUser)
	require.Equal(t, testEmail, loggedUser.Email)
	t.Log("✅ New password works")

	// Cleanup
	_, _ = db.Exec("DELETE FROM users WHERE email = $1", testEmail)
}

func TestPasswordReset_InvalidEmail(t *testing.T) {
	db := ConnectTestDB(t)
	defer db.Close()

	userRepo := repository.NewUserRepository(db)
	jwtService := util.NewJWTService("test-secret-key-min-32-characters", 24*time.Hour)
	authService := service.NewAuthService(userRepo, jwtService, nil)
	ctx := context.Background()

	// Request password reset for non-existent email
	err := authService.RequestPasswordReset(ctx, "nonexistent@example.com")
	require.Error(t, err)
	require.Equal(t, service.ErrUserNotFound, err)
}

func TestPasswordReset_WeakPassword(t *testing.T) {
	db := ConnectTestDB(t)
	defer db.Close()

	// Cleanup first
	testEmail := "weak_password_test@example.com"
	_, _ = db.Exec("DELETE FROM users WHERE email = $1", testEmail)

	userRepo := repository.NewUserRepository(db)
	jwtService := util.NewJWTService("test-secret-key-min-32-characters", 24*time.Hour)
	authService := service.NewAuthService(userRepo, jwtService, nil)
	ctx := context.Background()

	// Register user
	user := &domain.User{
		Name:     "Weak Password Test",
		Email:    testEmail,
		Phone:    "08123456789",
		Location: domain.Location{Address: "Test Address"},
		Password: "StrongPass@123",
		UserType: domain.UserTypeDonor,
	}

	_, err := authService.RegisterWithVerification(ctx, user)
	require.NoError(t, err)

	// Try to reset with weak password
	err = authService.ResetPassword(ctx, user.ID, "weak")
	require.Error(t, err)
	t.Log("✅ Weak password rejected")

	// Cleanup
	_, _ = db.Exec("DELETE FROM users WHERE email = $1", testEmail)
}
