package outbound

import (
	"context"
	"time"
)

type PasswordResetOTP struct {
	UserID    string
	OTPHash   string
	ExpiresAt time.Time
	Attempts  int
}

type PasswordResetRepository interface {
	SaveOTP(ctx context.Context, otp *PasswordResetOTP) error

	GetOTP(ctx context.Context, userID string) (*PasswordResetOTP, error)

	IncrementAttempts(ctx context.Context, userID string) error

	CompletePasswordReset(
		ctx context.Context,
		userID string,
		otpHash string,
		newPasswordHash string,
	) (bool, error)
}
