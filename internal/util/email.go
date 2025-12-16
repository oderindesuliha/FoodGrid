package util

import (
	"bytes"
	"crypto/tls"
	"errors"
	"fmt"
	"html/template"
	"net/smtp"
	"os"
)

var (
	ErrEmailSendFailed    = errors.New("failed to send email")
	ErrInvalidEmailConfig = errors.New("invalid email configuration")
)

type EmailService interface {
	SendVerificationEmail(to, name, verificationLink string) error
	SendPasswordResetEmail(to, name, resetLink string) error
	SendWelcomeEmail(to, name string) error
	SendCustomEmail(to, subject, body string) error
}

type emailService struct {
	smtpHost     string
	smtpPort     string
	smtpUsername string
	smtpPassword string
	fromEmail    string
	fromName     string
}

type EmailConfig struct {
	SMTPHost     string
	SMTPPort     string
	SMTPUsername string
	SMTPPassword string
	FromEmail    string
	FromName     string
}

func NewEmailService(config EmailConfig) (EmailService, error) {
	if config.SMTPHost == "" || config.SMTPPort == "" || config.FromEmail == "" {
		return nil, ErrInvalidEmailConfig
	}

	return &emailService{
		smtpHost:     config.SMTPHost,
		smtpPort:     config.SMTPPort,
		smtpUsername: config.SMTPUsername,
		smtpPassword: config.SMTPPassword,
		fromEmail:    config.FromEmail,
		fromName:     config.FromName,
	}, nil
}

func NewEmailServiceFromEnv() (EmailService, error) {
	config := EmailConfig{
		SMTPHost:     os.Getenv("SMTP_HOST"),
		SMTPPort:     os.Getenv("SMTP_PORT"),
		SMTPUsername: os.Getenv("SMTP_USERNAME"),
		SMTPPassword: os.Getenv("SMTP_PASSWORD"),
		FromEmail:    os.Getenv("FROM_EMAIL"),
		FromName:     os.Getenv("FROM_NAME"),
	}

	return NewEmailService(config)
}

func (s *emailService) SendVerificationEmail(to, name, verificationLink string) error {
	subject := "Verify Your FoodGrid Account"
	body := fmt.Sprintf(`
		<html>
		<body>
			<h2>Welcome to FoodGrid, %s!</h2>
			<p>Thank you for registering. Please verify your email address by clicking the link below:</p>
			<p><a href="%s">Verify Email</a></p>
			<p>If you didn't create this account, please ignore this email.</p>
			<br>
			<p>Best regards,<br>The FoodGrid Team</p>
		</body>
		</html>
	`, name, verificationLink)

	return s.sendEmail(to, subject, body)
}

func (s *emailService) SendPasswordResetEmail(to, name, resetLink string) error {
	subject := "Reset Your FoodGrid Password"
	body := fmt.Sprintf(`
		<html>
		<body>
			<h2>Password Reset Request</h2>
			<p>Hi %s,</p>
			<p>We received a request to reset your password. Click the link below to create a new password:</p>
			<p><a href="%s">Reset Password</a></p>
			<p>This link will expire in 1 hour.</p>
			<p>If you didn't request this, please ignore this email.</p>
			<br>
			<p>Best regards,<br>The FoodGrid Team</p>
		</body>
		</html>
	`, name, resetLink)

	return s.sendEmail(to, subject, body)
}

func (s *emailService) SendWelcomeEmail(to, name string) error {
	subject := "Welcome to FoodGrid!"
	body := fmt.Sprintf(`
		<html>
		<body>
			<h2>Welcome to FoodGrid, %s!</h2>
			<p>Your account has been successfully verified.</p>
			<p>You can now start using FoodGrid to donate or receive food.</p>
			<p>Thank you for joining our community!</p>
			<br>
			<p>Best regards,<br>The FoodGrid Team</p>
		</body>
		</html>
	`, name)

	return s.sendEmail(to, subject, body)
}

func (s *emailService) SendCustomEmail(to, subject, body string) error {
	return s.sendEmail(to, subject, body)
}

func (s *emailService) sendEmail(to, subject, body string) error {
	// Build email message
	message := s.buildEmailMessage(to, subject, body)

	// Setup authentication
	auth := smtp.PlainAuth("", s.smtpUsername, s.smtpPassword, s.smtpHost)

	addr := fmt.Sprintf("%s:%s", s.smtpHost, s.smtpPort)

	// Use different methods based on port
	if s.smtpPort == "465" {
		// Port 465: Use SSL/TLS from the start
		return s.sendEmailWithSSL(addr, auth, to, message)
	} else {
		// Port 587: Use STARTTLS
		err := smtp.SendMail(addr, auth, s.fromEmail, []string{to}, []byte(message))
		if err != nil {
			return fmt.Errorf("%w: %v", ErrEmailSendFailed, err)
		}
		return nil
	}
}

func (s *emailService) sendEmailWithSSL(addr string, auth smtp.Auth, to string, message string) error {
	// TLS config
	tlsConfig := &tls.Config{
		ServerName: s.smtpHost,
	}

	// Connect with TLS
	conn, err := tls.Dial("tcp", addr, tlsConfig)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrEmailSendFailed, err)
	}
	defer conn.Close()

	// Create SMTP client
	client, err := smtp.NewClient(conn, s.smtpHost)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrEmailSendFailed, err)
	}
	defer client.Quit()

	// Authenticate
	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("%w: authentication failed: %v", ErrEmailSendFailed, err)
	}

	// Set sender
	if err := client.Mail(s.fromEmail); err != nil {
		return fmt.Errorf("%w: %v", ErrEmailSendFailed, err)
	}

	// Set recipient
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("%w: %v", ErrEmailSendFailed, err)
	}

	// Send message
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrEmailSendFailed, err)
	}

	_, err = w.Write([]byte(message))
	if err != nil {
		return fmt.Errorf("%w: %v", ErrEmailSendFailed, err)
	}

	err = w.Close()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrEmailSendFailed, err)
	}

	return nil
}

func (s *emailService) buildEmailMessage(to, subject, body string) string {
	from := s.fromEmail
	if s.fromName != "" {
		from = fmt.Sprintf("%s <%s>", s.fromName, s.fromEmail)
	}

	headers := make(map[string]string)
	headers["From"] = from
	headers["To"] = to
	headers["Subject"] = subject
	headers["MIME-Version"] = "1.0"
	headers["Content-Type"] = "text/html; charset=UTF-8"

	message := ""
	for k, v := range headers {
		message += fmt.Sprintf("%s: %s\r\n", k, v)
	}
	message += "\r\n" + body

	return message
}

// Template-based email helper
func RenderEmailTemplate(templateStr string, data interface{}) (string, error) {
	tmpl, err := template.New("email").Parse(templateStr)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}
