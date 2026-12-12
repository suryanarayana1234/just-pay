package outbound

import (
	"context"

	"upi-payment-system/internal/domain"
)

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error

	GetByID(ctx context.Context, id string) (*domain.User, error)

	// Used during registration.
	GetByEmail(ctx context.Context, email string) (*domain.User, error)


	GetByPhone(ctx context.Context, phone string) (*domain.User, error)
	// Used during login with either email or phone.
	GetByEmailOrPhone(ctx context.Context, identifier string) (*domain.User, error)

	// Marks a user's email as verified.
	VerifyEmail(ctx context.Context, userID string) error
}
