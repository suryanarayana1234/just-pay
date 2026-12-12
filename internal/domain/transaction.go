package domain

import "time"

type TransactionStatus string

const (
	TransactionPending   TransactionStatus = "PENDING"
	TransactionCompleted TransactionStatus = "COMPLETED"
	TransactionFailed    TransactionStatus = "FAILED"
	TransactionReversed  TransactionStatus = "REVERSED"
)

type TransactionType string

const (
	TransactionTransfer    TransactionType = "TRANSFER"
	TransactionWalletTopUp TransactionType = "WALLET_TOPUP"
)

type Transaction struct {
	ID                string            `json:"id"`
	Type              TransactionType   `json:"type"`
	Direction         string            `json:"direction"`
	SenderAccountID   string            `json:"sender_account_id"`
	ReceiverAccountID string            `json:"receiver_account_id"`
	AmountPaise       int64             `json:"amount_paise"`
	Status            TransactionStatus `json:"status"`
	Description       string            `json:"description"`
	IdempotencyKey    string            `json:"idempotency_key"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
}
