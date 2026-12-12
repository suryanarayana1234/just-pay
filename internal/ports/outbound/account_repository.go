package outbound

import (
	"context"

	"upi-payment-system/internal/domain"
)

type AccountRepository interface {
	Create(ctx context.Context, account *domain.Account) error

	GetByID(ctx context.Context, id string) (*domain.Account, error)

	GetByUPIID(ctx context.Context, upiID string) (*domain.Account, error)

	GetByUserID(ctx context.Context, userID string) (*domain.Account, error)
}
