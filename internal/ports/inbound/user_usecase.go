package inbound

import (
	"context"

	"upi-payment-system/internal/domain"
)

type RegisterUserInput struct {
	FullName string
	Email    string
	Phone    string
	Password string
}

type VerifyRegistrationOTPInput struct {
	Email string
	OTP   string
}

type UserUseCase interface {
	Login(ctx context.Context, identifier string, password string) (string, error)
	GetProfile(ctx context.Context, userID string) (*domain.User, error)
}
type RegistrationUseCase interface {
	StartRegistration(ctx context.Context, input RegisterUserInput) error
	VerifyRegistrationOTP(ctx context.Context, input VerifyRegistrationOTPInput) error
}
