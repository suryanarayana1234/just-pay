package inbound

import (
	"context"

	"upi-payment-system/internal/domain"
)

type SendPaymentInput struct {
	UserID         string
	ReceiverUPIID  string
	AmountPaise    int64
	Description    string
	IdempotencyKey string
}

type TopUpWalletInput struct {
	UserID         string
	AmountPaise    int64
	IdempotencyKey string
}

type PaymentUseCase interface {
	SendPayment(
		ctx context.Context,
		input SendPaymentInput,
	) (*domain.Transaction, error)

	TopUpWallet(
		ctx context.Context,
		input TopUpWalletInput,
	) (*domain.Transaction, error)

	GetPayment(
		ctx context.Context,
		userID string,
		transactionID string,
	) (*domain.Transaction, error)

GetPaymentHistory(
    ctx context.Context,
    userID string,
    limit int,
    offset int,
    fromDate string,
    toDate string,
) ([]domain.Transaction, error)

	ReversePayment(
		ctx context.Context,
		userID string,
		transactionID string,
		reason string,
	) error
}
