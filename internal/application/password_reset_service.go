package application

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"upi-payment-system/internal/domain"
	"upi-payment-system/internal/ports/inbound"
	"upi-payment-system/internal/ports/outbound"
)

type PasswordResetService struct {
	userRepo    outbound.UserRepository
	resetRepo   outbound.PasswordResetRepository
	hasher      outbound.PasswordHasher
	emailSender outbound.EmailSender
}

func NewPasswordResetService(
	userRepo outbound.UserRepository,
	resetRepo outbound.PasswordResetRepository,
	hasher outbound.PasswordHasher,
	emailSender outbound.EmailSender,
) *PasswordResetService {
	return &PasswordResetService{
		userRepo:    userRepo,
		resetRepo:   resetRepo,
		hasher:      hasher,
		emailSender: emailSender,
	}
}

// RequestPasswordReset generates and emails a six-digit OTP.
func (s *PasswordResetService) RequestPasswordReset(
	ctx context.Context,
	input inbound.RequestPasswordResetInput,
) error {
	email := strings.TrimSpace(strings.ToLower(input.Email))
	if email == "" {
		return domain.ErrInvalidInput
	}

	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			// Do not reveal whether this email is registered.
			return nil
		}
		return err
	}

	otp, err := generateOTP()
	if err != nil {
		return err
	}

	otpHash, err := s.hasher.Hash(otp)
	if err != nil {
		return err
	}

	resetOTP := &outbound.PasswordResetOTP{
		UserID:    user.ID,
		OTPHash:   otpHash,
		ExpiresAt: time.Now().Add(5 * time.Minute),
		Attempts:  0,
	}

	if err := s.resetRepo.SaveOTP(ctx, resetOTP); err != nil {
		return err
	}

	return s.emailSender.SendOTP(ctx, user.Email, otp)
}

// VerifyPasswordResetOTP checks whether the submitted OTP is valid.
func (s *PasswordResetService) VerifyPasswordResetOTP(
	ctx context.Context,
	input inbound.VerifyPasswordResetOTPInput,
) error {
	user, err := s.findUser(ctx, input.Email)
	if err != nil {
		return err
	}

	storedOTP, err := s.resetRepo.GetOTP(ctx, user.ID)
	if err != nil {
		return domain.ErrInvalidCredentials
	}

	if time.Now().After(storedOTP.ExpiresAt) || storedOTP.Attempts >= 5 {
		return domain.ErrInvalidCredentials
	}

	if err := s.hasher.Compare(storedOTP.OTPHash, input.OTP); err != nil {
		_ = s.resetRepo.IncrementAttempts(ctx, user.ID)
		return domain.ErrInvalidCredentials
	}

	return nil
}

// ResetPassword verifies the OTP and changes the password.
func (s *PasswordResetService) ResetPassword(
	ctx context.Context,
	input inbound.ResetPasswordInput,
) error {
	if len(input.NewPassword) < 8 {
		return domain.ErrInvalidInput
	}

	user, err := s.findUser(ctx, input.Email)
	if err != nil {
		return domain.ErrInvalidCredentials
	}

	storedOTP, err := s.resetRepo.GetOTP(ctx, user.ID)
	if err != nil {
		return domain.ErrInvalidCredentials
	}

	if time.Now().After(storedOTP.ExpiresAt) || storedOTP.Attempts >= 5 {
		return domain.ErrInvalidCredentials
	}

	if err := s.hasher.Compare(storedOTP.OTPHash, input.OTP); err != nil {
		_ = s.resetRepo.IncrementAttempts(ctx, user.ID)
		return domain.ErrInvalidCredentials
	}

	newPasswordHash, err := s.hasher.Hash(input.NewPassword)
	if err != nil {
		return err
	}

	updated, err := s.resetRepo.CompletePasswordReset(
		ctx,
		user.ID,
		storedOTP.OTPHash,
		newPasswordHash,
	)
	if err != nil {
		return err
	}

	if !updated {
		return domain.ErrInvalidCredentials
	}

	return nil
}

func (s *PasswordResetService) findUser(
	ctx context.Context,
	email string,
) (*domain.User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" {
		return nil, domain.ErrInvalidInput
	}

	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func generateOTP() (string, error) {
	number, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%06d", number.Int64()), nil
}
