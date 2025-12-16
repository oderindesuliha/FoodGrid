package tests

import (
	"FoodGrid/internal/domain"
	"FoodGrid/internal/repository"
	"FoodGrid/internal/service"
	"FoodGrid/internal/util"
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestEmailIntegration_RegisterWithEmail tests the full registration flow with email
func TestEmailIntegration_RegisterWithEmail(t *testing.T) {
	// Skip if email not configured
	if os.Getenv("SMTP_HOST") == "" {
		t.Skip("Email service not configured, skipping integration test")
	}

	db := ConnectTestDB(t)
	defer db.Close()

	// Cleanup first
	testEmail := "email_integration_test@example.com"
	_, _ = db.Exec("DELETE FROM users WHERE email = $1", testEmail)

	userRepo := repository.NewUserRepository(db)
	jwtService := util.NewJWTService("test-secret-key-min-32-characters", 24*time.Hour)
	emailService, err := util.NewEmailServiceFromEnv()
	require.NoError(t, err)

	authService := service.NewAuthService(userRepo, jwtService, emailService)
	ctx := context.Background()

	// Register user - this should trigger email sending
	user := &domain.User{
		Name:     "Email Test User",
		Email:    testEmail,
		Phone:    "08123456789",
		Location: domain.Location{Address: "Test Address"},
		Password: "EmailTest@123",
		UserType: domain.UserTypeDonor,
	}

	token, err := authService.RegisterWithVerification(ctx, user)
	require.NoError(t, err)
	require.NotEmpty(t, token)

	t.Logf("✅ User registered successfully")
	t.Logf("   Email: %s", user.Email)
	t.Logf("   Token: %s...", token[:20])
	t.Logf("   Note: Verification email should be sent to %s", os.Getenv("SMTP_USERNAME"))

	// Verify the user
	err = authService.VerifyEmail(ctx, user.ID)
	require.NoError(t, err)

	t.Logf("✅ Email verified successfully")
	t.Logf("   Note: Welcome email should be sent to %s", os.Getenv("SMTP_USERNAME"))

	// Cleanup
	_, _ = db.Exec("DELETE FROM users WHERE email = $1", testEmail)
}

// TestEmailService_SendVerificationEmail tests sending verification email
// Uncomment to send a real test email to your inbox
/*
func TestEmailService_SendVerificationEmail(t *testing.T) {
	LoadTestConfig()

	emailService, err := util.NewEmailServiceFromEnv()
	if err != nil {
		t.Skip("Email service not configured")
	}

	// Send to your own email
	recipientEmail := os.Getenv("SMTP_USERNAME")
	verificationLink := "http://localhost:8080/v1/auth/verify?token=test-token-123"

	err = emailService.SendVerificationEmail(recipientEmail, "Test User", verificationLink)
	require.NoError(t, err)

	t.Logf("✅ Verification email sent to %s", recipientEmail)
	t.Logf("   Check your inbox!")
}
*/

// TestEmailService_SendWelcomeEmail tests sending welcome email
// Uncomment to send a real test email to your inbox
/*
func TestEmailService_SendWelcomeEmail(t *testing.T) {
	LoadTestConfig()

	emailService, err := util.NewEmailServiceFromEnv()
	if err != nil {
		t.Skip("Email service not configured")
	}

	// Send to your own email
	recipientEmail := os.Getenv("SMTP_USERNAME")

	err = emailService.SendWelcomeEmail(recipientEmail, "Test User")
	require.NoError(t, err)

	t.Logf("✅ Welcome email sent to %s", recipientEmail)
	t.Logf("   Check your inbox!")
}
*/
