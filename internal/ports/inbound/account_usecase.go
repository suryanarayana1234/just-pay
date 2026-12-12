package inbound

import (
	"context"

	"upi-payment-system/internal/domain"
)

type CreateAccountInput struct {
	UserID string
	UPIID  string
}

type AccountUseCase interface {
	CreateAccount(ctx context.Context, input CreateAccountInput) (*domain.Account, error)

	GetBalance(ctx context.Context, accountID string) (int64, error)

	GetBalanceForUser(ctx context.Context, userID string) (int64, error)

	// Retrieve the logged-in user's own account.
	GetAccountForUser(ctx context.Context, userID string) (*domain.Account, error)

	ResolveUPIID(ctx context.Context, upiID string) (*domain.Account, error)
}
