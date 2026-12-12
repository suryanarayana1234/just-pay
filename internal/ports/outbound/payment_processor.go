package outbound

import (
	"context"

	"upi-payment-system/internal/domain"
)

// PaymentProcessor performs money movement atomically.
type PaymentProcessor interface {
	ProcessPayment(
		ctx context.Context,
		transaction *domain.Transaction,
	) (*domain.Transaction, error)

	TopUpWallet(
		ctx context.Context,
		transaction *domain.Transaction,
	) (*domain.Transaction, error)

	ReversePayment(
		ctx context.Context,
		transactionID string,
		reason string,
	) error
}
