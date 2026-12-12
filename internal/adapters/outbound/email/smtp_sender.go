package email

import (
	"context"
	"fmt"
	"net/smtp"
	"strings"
)

type SMTPSender struct {
	host     string
	port     string
	username string
	password string
	from     string
}

func NewSMTPSender(
	host string,
	port string,
	username string,
	password string,
	from string,
) *SMTPSender {
	return &SMTPSender{
		host:     host,
		port:     port,
		username: username,
		password: password,
		from:     from,
	}
}

func (s *SMTPSender) SendOTP(
	ctx context.Context,
	toEmail string,
	otp string,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if s.host == "" || s.port == "" || s.username == "" ||
		s.password == "" || s.from == "" {
		return fmt.Errorf("SMTP configuration is incomplete")
	}

	toEmail = strings.TrimSpace(toEmail)

	auth := smtp.PlainAuth(
		"",
		s.username,
		s.password,
		s.host,
	)

	subject := "Just Pay - Email Verification OTP"

	body := fmt.Sprintf(
		"Welcome to Just Pay!\n\n"+
			"Your email verification OTP is: %s\n\n"+
			"This OTP expires in 5 minutes.\n"+
			"If you did not request this, please ignore this email.\n",
		otp,
	)

	message := []byte(
		"From: " + s.from + "\r\n" +
			"To: " + toEmail + "\r\n" +
			"Subject: " + subject + "\r\n" +
			"MIME-Version: 1.0\r\n" +
			"Content-Type: text/plain; charset=UTF-8\r\n" +
			"\r\n" +
			body,
	)

	address := s.host + ":" + s.port

	if err := smtp.SendMail(
		address,
		auth,
		s.from,
		[]string{toEmail},
		message,
	); err != nil {
		return fmt.Errorf("failed to send OTP email: %w", err)
	}

	return nil
}
