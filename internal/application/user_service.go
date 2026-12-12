package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"upi-payment-system/internal/domain"
	"upi-payment-system/internal/ports/inbound"
	"upi-payment-system/internal/ports/outbound"
)

type UserService struct {
	userRepo  outbound.UserRepository
	hasher    outbound.PasswordHasher
	jwtSecret string
	jwtExpiry time.Duration
}

func NewUserService(
	userRepo outbound.UserRepository,
	hasher outbound.PasswordHasher,
	jwtSecret string,
	jwtExpiryHours int,
) inbound.UserUseCase {
	return &UserService{
		userRepo:  userRepo,
		hasher:    hasher,
		jwtSecret: jwtSecret,
		jwtExpiry: time.Duration(jwtExpiryHours) * time.Hour,
	}
}

// Login supports both email address and phone number.
func (s *UserService) Login(
	ctx context.Context,
	identifier string,
	password string,
) (string, error) {

	identifier = strings.TrimSpace(identifier)

	if identifier == "" || password == "" {
		return "", errors.New("email or phone and password are required")
	}

	// Email addresses are stored in lowercase.
	// Phone numbers are kept unchanged.
	if strings.Contains(identifier, "@") {
		identifier = strings.ToLower(identifier)
	}

	user, err := s.userRepo.GetByEmailOrPhone(ctx, identifier)
	if err != nil {
		return "", fmt.Errorf("failed to find user: %w", err)
	}

	if user == nil {
		return "", errors.New("invalid email or password")
	}

	if err := s.hasher.Compare(user.PasswordHash, password); err != nil {
		return "", errors.New("invalid email or password")
	}

	// Do not allow login until email verification is completed.
	if !user.IsVerified {
		return "", errors.New("please verify your email before logging in")
	}

	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"exp":     time.Now().Add(s.jwtExpiry).Unix(),
		"iat":     time.Now().Unix(),
		"iss":     "upi-payment-system",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", fmt.Errorf("failed to generate JWT: %w", err)
	}

	return tokenString, nil
}

// GetProfile retrieves the profile of a user.
func (s *UserService) GetProfile(
	ctx context.Context,
	userID string,
) (*domain.User, error) {

	userID = strings.TrimSpace(userID)

	if userID == "" {
		return nil, errors.New("user ID is required")
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("user not found")
	}

	// Never expose the password hash.
	user.PasswordHash = ""

	return user, nil
}
