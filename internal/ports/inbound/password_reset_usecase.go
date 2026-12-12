package inbound

import "context"

type RequestPasswordResetInput struct {
	Email string
}

type VerifyPasswordResetOTPInput struct {
	Email string
	OTP   string
}

type ResetPasswordInput struct {
	Email       string
	OTP         string
	NewPassword string
}

type PasswordResetUseCase interface {
	RequestPasswordReset(ctx context.Context, input RequestPasswordResetInput) error
	VerifyPasswordResetOTP(ctx context.Context, input VerifyPasswordResetOTPInput) error
	ResetPassword(ctx context.Context, input ResetPasswordInput) error
}
