package services

import (
	"fmt"
	"log"
	"net/smtp"

	"auth/internal/config"
)

type EmailService struct {
	config config.EmailConfig
}

func NewEmailService(config config.EmailConfig) *EmailService {
	return &EmailService{
		config: config,
	}
}

func (s *EmailService) SendOTP(email, code string) error {
	if s.config.Username == "" || s.config.Password == "" {
		return fmt.Errorf("email configuration not set")
	}

	subject := "Your OTP Code"
	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Your OTP Code</title>
</head>
<body style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto; padding: 20px;">
    <div style="background-color: #f8f9fa; padding: 30px; border-radius: 10px; text-align: center;">
        <h1 style="color: #333; margin-bottom: 20px;">Your Verification Code</h1>
        <div style="background-color: #007bff; color: white; padding: 20px; border-radius: 5px; margin: 20px 0;">
            <h2 style="margin: 0; font-size: 32px; letter-spacing: 5px;">%s</h2>
        </div>
        <p style="color: #666; margin-top: 20px;">This code will expire in 5 minutes.</p>
        <p style="color: #666; font-size: 14px;">If you didn't request this code, please ignore this email.</p>
    </div>
</body>
</html>
`, code)

	mime := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n\n"
	msg := fmt.Sprintf("To: %s\r\nSubject: %s\r\n%s\r\n%s", email, subject, mime, body)

	auth := smtp.PlainAuth("", s.config.Username, s.config.Password, s.config.Host)
	err := smtp.SendMail(
		s.config.Host+":"+s.config.Port,
		auth,
		s.config.Username,
		[]string{email},
		[]byte(msg),
	)

	if err != nil {
		return fmt.Errorf("failed to send email: %v", err)
	}

	log.Printf("Email OTP sent successfully to %s", email)
	return nil
}
