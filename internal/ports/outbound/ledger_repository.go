package outbound

import (
	"context"

	"upi-payment-system/internal/domain"
)

type LedgerRepository interface {
	GetByTransactionID(
		ctx context.Context,
		transactionID string,
	) ([]domain.LedgerEntry, error)
}
