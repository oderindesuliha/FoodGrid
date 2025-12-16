package tests

import (
	"FoodGrid/internal/util"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEmailService_Configuration(t *testing.T) {
	// Load environment variables
	LoadTestConfig()

	// Check if email is configured
	smtpHost := os.Getenv("SMTP_HOST")
	smtpPort := os.Getenv("SMTP_PORT")
	fromEmail := os.Getenv("FROM_EMAIL")

	if smtpHost == "" || smtpPort == "" || fromEmail == "" {
		t.Skip("Email service not configured, skipping test")
	}

	// Create email service
	emailService, err := util.NewEmailServiceFromEnv()
	require.NoError(t, err, "Email service should be created successfully")
	require.NotNil(t, emailService, "Email service should not be nil")

	t.Logf("✅ Email service configured successfully")
	t.Logf("   SMTP Host: %s", smtpHost)
	t.Logf("   SMTP Port: %s", smtpPort)
	t.Logf("   From Email: %s", fromEmail)
}

// Note: Uncomment this test only if you want to send a real test email
// func TestEmailService_SendTestEmail(t *testing.T) {
// 	LoadTestConfig()
//
// 	emailService, err := util.NewEmailServiceFromEnv()
// 	if err != nil {
// 		t.Skip("Email service not configured")
// 	}
//
// 	// Send test email to yourself
// 	testEmail := os.Getenv("SMTP_USERNAME") // Send to your own email
// 	err = emailService.SendWelcomeEmail(testEmail, "Test User")
// 	require.NoError(t, err, "Should send email successfully")
//
// 	t.Logf("✅ Test email sent to %s", testEmail)
// }
