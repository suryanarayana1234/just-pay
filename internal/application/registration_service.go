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

	"github.com/google/uuid"
)

type registrationService struct {
	registrationRepo outbound.RegistrationOTPRepository
	userRepo         outbound.UserRepository
	hasher           outbound.PasswordHasher
	emailSender      outbound.EmailSender
}

func NewRegistrationService(
	registrationRepo outbound.RegistrationOTPRepository,
	userRepo outbound.UserRepository,
	hasher outbound.PasswordHasher,
	emailSender outbound.EmailSender,
) inbound.RegistrationUseCase {
	return &registrationService{
		registrationRepo: registrationRepo,
		userRepo:         userRepo,
		hasher:           hasher,
		emailSender:      emailSender,
	}
}

func (s *registrationService) StartRegistration(
	ctx context.Context,
	input inbound.RegisterUserInput,
) error {
	input.FullName = strings.TrimSpace(input.FullName)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	input.Phone = strings.TrimSpace(input.Phone)

	if input.FullName == "" || input.Email == "" ||
		input.Phone == "" || input.Password == "" {
		return fmt.Errorf("all registration fields are required")
	}

	if len(input.Password) < 8 {
		return fmt.Errorf("password must contain at least 8 characters")
	}

	// Check whether this email already belongs to a registered user.
	existingUser, err := s.userRepo.GetByEmail(ctx, input.Email)
	if err != nil {
		return err
	}
	if existingUser != nil {
		return fmt.Errorf("email is already registered")
	}

	existingPhone, err := s.userRepo.GetByPhone(ctx, input.Phone)
	if err == nil && existingPhone != nil {
		return fmt.Errorf("phone number is already registered")
	}
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return err
	}
	// Hash the password before storing pending registration data.
	passwordHash, err := s.hasher.Hash(input.Password)
	if err != nil {
		return err
	}

	// Generate a six-digit OTP.
	otpNumber, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return err
	}
	otp := fmt.Sprintf("%06d", otpNumber.Int64())

	otpHash, err := s.hasher.Hash(otp)
	if err != nil {
		return err
	}

	registration := &outbound.RegistrationOTP{
		ID:           uuid.NewString(),
		FullName:     input.FullName,
		Email:        input.Email,
		Phone:        input.Phone,
		PasswordHash: passwordHash,
		OTPHash:      otpHash,
		ExpiresAt:    time.Now().Add(5 * time.Minute),
	}

	if err := s.registrationRepo.Save(ctx, registration); err != nil {
		return err
	}

	return s.emailSender.SendOTP(ctx, input.Email, otp)
}

func (s *registrationService) VerifyRegistrationOTP(
	ctx context.Context,
	input inbound.VerifyRegistrationOTPInput,
) error {
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	input.OTP = strings.TrimSpace(input.OTP)

	if input.Email == "" || len(input.OTP) != 6 {
    return fmt.Errorf("valid email and six-digit OTP are required")
}

for _, digit := range input.OTP {
    if digit < '0' || digit > '9' {
        return fmt.Errorf("OTP must contain only digits")
    }
}

	registration, err := s.registrationRepo.GetByEmail(ctx, input.Email)
	if err != nil {
		return err
	}

	if !registration.ExpiresAt.After(time.Now()) {
		return fmt.Errorf("registration OTP has expired")
	}

	if registration.Attempts >= 5 {
		return fmt.Errorf("maximum OTP attempts exceeded")
	}

	// Compare the entered OTP with its bcrypt hash.
	if err := s.hasher.Compare(registration.OTPHash, input.OTP); err != nil {
		_ = s.registrationRepo.IncrementAttempts(ctx, input.Email)
		return fmt.Errorf("invalid registration OTP")
	}

	// CompleteRegistration checks that the pending OTP record
	// has not changed since it was verified.
	return s.registrationRepo.CompleteRegistration(
		ctx,
		input.Email,
		registration.OTPHash,
	)
}
