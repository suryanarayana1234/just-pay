package outbound

import (
	"context"
	"time"
)

type RegistrationOTP struct {
	ID           string
	FullName     string
	Email        string
	Phone        string
	PasswordHash string
	OTPHash      string
	ExpiresAt    time.Time
	Attempts     int
}

type RegistrationOTPRepository interface {
	Save(ctx context.Context, registration *RegistrationOTP) error

	GetByEmail(ctx context.Context, email string) (*RegistrationOTP, error)

	IncrementAttempts(ctx context.Context, email string) error

CompleteRegistration(ctx context.Context, email string, expectedOTPHash string) error
}
