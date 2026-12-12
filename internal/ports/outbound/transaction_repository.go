package outbound

import (
	"context"
	"time"
	"upi-payment-system/internal/domain"
)

type TransactionRepository interface {
	Create(ctx context.Context, transaction *domain.Transaction) error

	GetByID(ctx context.Context, id string) (*domain.Transaction, error)

	GetByIdempotencyKey(ctx context.Context, key string) (*domain.Transaction, error)

	GetByAccountID(
		ctx context.Context,
		accountID string,
		limit int,
		offset int,
		fromTime *time.Time,
		toTime *time.Time,
	) ([]domain.Transaction, error)
}