package postgres

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"upi-payment-system/internal/domain"
)

type PaymentPostgresProcessor struct {
	db *pgxpool.Pool
}

func NewPaymentPostgresProcessor(
	db *pgxpool.Pool,
) *PaymentPostgresProcessor {
	return &PaymentPostgresProcessor{db: db}
}

// ProcessPayment transfers money atomically between two accounts.
func (r *PaymentPostgresProcessor) ProcessPayment(
	ctx context.Context,
	transaction *domain.Transaction,
) (*domain.Transaction, error) {

	if transaction == nil {
		return nil, fmt.Errorf("%w: transaction is required", domain.ErrInvalidInput)
	}

	if transaction.ID == "" ||
		transaction.SenderAccountID == "" ||
		transaction.ReceiverAccountID == "" ||
		transaction.IdempotencyKey == "" {
		return nil, fmt.Errorf("%w: transaction details are incomplete", domain.ErrInvalidInput)
	}

	if transaction.SenderAccountID == transaction.ReceiverAccountID {
		return nil, fmt.Errorf("%w: sender and receiver cannot be the same", domain.ErrInvalidInput)
	}

	if transaction.AmountPaise <= 0 {
		return nil, fmt.Errorf("%w: amount must be greater than zero", domain.ErrInvalidInput)
	}

	if transaction.Type != "" && transaction.Type != domain.TransactionTransfer {
		return nil, fmt.Errorf("%w: invalid transaction type", domain.ErrInvalidInput)
	}

	dbTx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin payment transaction: %w", err)
	}
	defer dbTx.Rollback(ctx)

	// Serialize requests using the same idempotency key.
	_, err = dbTx.Exec(
		ctx,
		`SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		transaction.IdempotencyKey,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to acquire idempotency lock: %w", err)
	}

	// Check for an existing payment.
	var existing domain.Transaction
	var existingStatus string
	var existingType string
	var existingSenderID *string

	err = dbTx.QueryRow(ctx, `
		SELECT id, transaction_type, sender_account_id,
		       receiver_account_id, amount_paise, status,
		       description, idempotency_key, created_at, updated_at
		FROM transactions
		WHERE idempotency_key = $1
	`, transaction.IdempotencyKey).Scan(
		&existing.ID,
		&existingType,
		&existingSenderID,
		&existing.ReceiverAccountID,
		&existing.AmountPaise,
		&existingStatus,
		&existing.Description,
		&existing.IdempotencyKey,
		&existing.CreatedAt,
		&existing.UpdatedAt,
	)

	if err == nil {
		existing.Type = domain.TransactionType(existingType)
		existing.Status = domain.TransactionStatus(existingStatus)

		if existingSenderID != nil {
			existing.SenderAccountID = *existingSenderID
		}

		if existing.Type != domain.TransactionTransfer ||
			existing.SenderAccountID != transaction.SenderAccountID ||
			existing.ReceiverAccountID != transaction.ReceiverAccountID ||
			existing.AmountPaise != transaction.AmountPaise ||
			existing.Description != transaction.Description {
			return nil, fmt.Errorf(
				"%w: idempotency key was already used for a different payment",
				domain.ErrConflict,
			)
		}

		return &existing, nil
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("failed to check previous payment: %w", err)
	}

	// Lock both accounts in a consistent order.
	accounts, err := lockAccounts(
		ctx,
		dbTx,
		transaction.SenderAccountID,
		transaction.ReceiverAccountID,
	)
	if err != nil {
		return nil, err
	}

	sender := accounts[transaction.SenderAccountID]
	receiver := accounts[transaction.ReceiverAccountID]

	if sender.Currency != receiver.Currency {
		return nil, fmt.Errorf("%w: account currencies do not match", domain.ErrInvalidInput)
	}

	if sender.BalancePaise < transaction.AmountPaise {
		return nil, fmt.Errorf("%w: insufficient account balance", domain.ErrInsufficientFunds)
	}

	if receiver.BalancePaise > math.MaxInt64-transaction.AmountPaise {
		return nil, fmt.Errorf("%w: receiver balance limit exceeded", domain.ErrConflict)
	}

	now := time.Now().UTC()

	transaction.Type = domain.TransactionTransfer
	transaction.Status = domain.TransactionCompleted
	transaction.CreatedAt = now
	transaction.UpdatedAt = now

	// Save the transfer.
	_, err = dbTx.Exec(ctx, `
		INSERT INTO transactions (
			id, transaction_type, sender_account_id,
			receiver_account_id, amount_paise, status,
			description, idempotency_key, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`,
		transaction.ID,
		string(transaction.Type),
		transaction.SenderAccountID,
		transaction.ReceiverAccountID,
		transaction.AmountPaise,
		string(transaction.Status),
		transaction.Description,
		transaction.IdempotencyKey,
		now,
		now,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to save payment transaction: %w", err)
	}

	// Debit sender.
	_, err = dbTx.Exec(ctx, `
		UPDATE accounts
		SET balance_paise = $1
		WHERE id = $2
	`,
		sender.BalancePaise-transaction.AmountPaise,
		transaction.SenderAccountID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to debit sender: %w", err)
	}

	// Credit receiver.
	_, err = dbTx.Exec(ctx, `
		UPDATE accounts
		SET balance_paise = $1
		WHERE id = $2
	`,
		receiver.BalancePaise+transaction.AmountPaise,
		transaction.ReceiverAccountID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to credit receiver: %w", err)
	}

	// Sender DEBIT ledger entry.
	_, err = dbTx.Exec(ctx, `
		INSERT INTO ledger_entries (
			id, transaction_id, account_id,
			entry_type, amount_paise, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6)
	`,
		uuid.NewString(),
		transaction.ID,
		transaction.SenderAccountID,
		string(domain.Debit),
		transaction.AmountPaise,
		now,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create debit ledger entry: %w", err)
	}

	// Receiver CREDIT ledger entry.
	_, err = dbTx.Exec(ctx, `
		INSERT INTO ledger_entries (
			id, transaction_id, account_id,
			entry_type, amount_paise, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6)
	`,
		uuid.NewString(),
		transaction.ID,
		transaction.ReceiverAccountID,
		string(domain.Credit),
		transaction.AmountPaise,
		now,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create credit ledger entry: %w", err)
	}

	if err := dbTx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit payment: %w", err)
	}

	return transaction, nil
}

// TopUpWallet credits a user's wallet atomically.
func (r *PaymentPostgresProcessor) TopUpWallet(
	ctx context.Context,
	transaction *domain.Transaction,
) (*domain.Transaction, error) {

	if transaction == nil ||
		transaction.ID == "" ||
		transaction.ReceiverAccountID == "" ||
		transaction.IdempotencyKey == "" ||
		transaction.AmountPaise <= 0 {
		return nil, fmt.Errorf("%w: invalid wallet top-up details", domain.ErrInvalidInput)
	}

	if transaction.SenderAccountID != "" {
		return nil, fmt.Errorf("%w: top-up cannot have a sender account", domain.ErrInvalidInput)
	}

	if transaction.Type != "" && transaction.Type != domain.TransactionWalletTopUp {
		return nil, fmt.Errorf("%w: invalid transaction type", domain.ErrInvalidInput)
	}

	dbTx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin wallet top-up: %w", err)
	}
	defer dbTx.Rollback(ctx)

	// Serialize requests using the same idempotency key.
	_, err = dbTx.Exec(
		ctx,
		`SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		transaction.IdempotencyKey,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to acquire idempotency lock: %w", err)
	}

	// Check for an existing top-up.
	var existing domain.Transaction
	var existingType string
	var existingStatus string

	err = dbTx.QueryRow(ctx, `
		SELECT id, transaction_type, receiver_account_id,
		       amount_paise, status, description,
		       idempotency_key, created_at, updated_at
		FROM transactions
		WHERE idempotency_key = $1
	`, transaction.IdempotencyKey).Scan(
		&existing.ID,
		&existingType,
		&existing.ReceiverAccountID,
		&existing.AmountPaise,
		&existingStatus,
		&existing.Description,
		&existing.IdempotencyKey,
		&existing.CreatedAt,
		&existing.UpdatedAt,
	)

	if err == nil {
		existing.Type = domain.TransactionType(existingType)
		existing.Status = domain.TransactionStatus(existingStatus)

		if existing.Type != domain.TransactionWalletTopUp ||
			existing.ReceiverAccountID != transaction.ReceiverAccountID ||
			existing.AmountPaise != transaction.AmountPaise {
			return nil, fmt.Errorf("%w: idempotency key already used", domain.ErrConflict)
		}

		return &existing, nil
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("failed to check previous top-up: %w", err)
	}

	// Lock the wallet account.
	var balance int64

	err = dbTx.QueryRow(ctx, `
		SELECT balance_paise
		FROM accounts
		WHERE id = $1
		FOR UPDATE
	`, transaction.ReceiverAccountID).Scan(&balance)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("%w: wallet account not found", domain.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to lock wallet account: %w", err)
	}

	if balance > math.MaxInt64-transaction.AmountPaise {
		return nil, fmt.Errorf("%w: wallet balance limit exceeded", domain.ErrConflict)
	}

	now := time.Now().UTC()

	transaction.Type = domain.TransactionWalletTopUp
	transaction.SenderAccountID = ""
	transaction.Status = domain.TransactionCompleted
	transaction.Description = "Wallet top-up"
	transaction.CreatedAt = now
	transaction.UpdatedAt = now

	// Save transaction with NULL sender account.
	_, err = dbTx.Exec(ctx, `
		INSERT INTO transactions (
			id, transaction_type, sender_account_id,
			receiver_account_id, amount_paise, status,
			description, idempotency_key, created_at, updated_at
		)
		VALUES ($1, $2, NULL, $3, $4, $5, $6, $7, $8, $9)
	`,
		transaction.ID,
		string(transaction.Type),
		transaction.ReceiverAccountID,
		transaction.AmountPaise,
		string(transaction.Status),
		transaction.Description,
		transaction.IdempotencyKey,
		now,
		now,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to save top-up transaction: %w", err)
	}

	// Credit wallet balance.
	_, err = dbTx.Exec(ctx, `
		UPDATE accounts
		SET balance_paise = $1
		WHERE id = $2
	`,
		balance+transaction.AmountPaise,
		transaction.ReceiverAccountID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to credit wallet: %w", err)
	}

	// Create CREDIT ledger entry.
	_, err = dbTx.Exec(ctx, `
		INSERT INTO ledger_entries (
			id, transaction_id, account_id,
			entry_type, amount_paise, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6)
	`,
		uuid.NewString(),
		transaction.ID,
		transaction.ReceiverAccountID,
		string(domain.Credit),
		transaction.AmountPaise,
		now,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create top-up ledger entry: %w", err)
	}

	if err := dbTx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit wallet top-up: %w", err)
	}

	return transaction, nil
}

// lockedAccount contains account data read under a row lock.
type lockedAccount struct {
	BalancePaise int64
	Currency     string
}

// lockAccounts locks two accounts in sorted ID order.
func lockAccounts(
	ctx context.Context,
	tx pgx.Tx,
	firstID string,
	secondID string,
) (map[string]lockedAccount, error) {

	ids := []string{firstID, secondID}
	sort.Strings(ids)

	accounts := make(map[string]lockedAccount, 2)

	for _, id := range ids {
		var account lockedAccount

		err := tx.QueryRow(
			ctx,
			`SELECT balance_paise, currency
			 FROM accounts
			 WHERE id = $1
			 FOR UPDATE`,
			id,
		).Scan(
			&account.BalancePaise,
			&account.Currency,
		)

		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: account %s", domain.ErrNotFound, id)
		}

		if err != nil {
			return nil, fmt.Errorf("failed to lock account %s: %w", id, err)
		}

		accounts[id] = account
	}

	return accounts, nil
}

// ReversePayment reverses a previously completed transfer.
func (r *PaymentPostgresProcessor) ReversePayment(
	ctx context.Context,
	transactionID string,
	reason string,
) error {

	if transactionID == "" {
		return fmt.Errorf("%w: transaction ID is required", domain.ErrInvalidInput)
	}

	if reason == "" {
		return fmt.Errorf("%w: reversal reason is required", domain.ErrInvalidInput)
	}

	dbTx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin reversal: %w", err)
	}
	defer dbTx.Rollback(ctx)

	var senderID *string
	var receiverID string
	var amount int64
	var status string
	var transactionType string

	err = dbTx.QueryRow(ctx, `
		SELECT transaction_type, sender_account_id,
		       receiver_account_id, amount_paise, status
		FROM transactions
		WHERE id = $1
		FOR UPDATE
	`, transactionID).Scan(
		&transactionType,
		&senderID,
		&receiverID,
		&amount,
		&status,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: transaction not found", domain.ErrNotFound)
	}
	if err != nil {
		return fmt.Errorf("failed to retrieve transaction: %w", err)
	}

	// Top-ups require a separate refund operation.
	if transactionType != string(domain.TransactionTransfer) || senderID == nil {
		return fmt.Errorf("%w: only transfers can be reversed using this operation", domain.ErrConflict)
	}

	if status == string(domain.TransactionReversed) {
		return fmt.Errorf(
			"%w: transaction has already been reversed",
			domain.ErrConflict,
		)
	}
	if status != string(domain.TransactionCompleted) {
		return fmt.Errorf("%w: only completed payments can be reversed", domain.ErrConflict)
	}

	originalSenderID := *senderID

	accounts, err := lockAccounts(ctx, dbTx, originalSenderID, receiverID)
	if err != nil {
		return err
	}

	sender := accounts[originalSenderID]
	receiver := accounts[receiverID]

	if receiver.BalancePaise < amount {
		return fmt.Errorf("%w: receiver has insufficient balance for reversal", domain.ErrInsufficientFunds)
	}

	if sender.BalancePaise > math.MaxInt64-amount {
		return fmt.Errorf("%w: sender balance limit exceeded", domain.ErrConflict)
	}

	now := time.Now().UTC()

	// Refund original sender.
	_, err = dbTx.Exec(ctx, `
		UPDATE accounts
		SET balance_paise = $1
		WHERE id = $2
	`,
		sender.BalancePaise+amount,
		originalSenderID,
	)
	if err != nil {
		return fmt.Errorf("failed to refund sender: %w", err)
	}

	// Debit original receiver.
	_, err = dbTx.Exec(ctx, `
		UPDATE accounts
		SET balance_paise = $1
		WHERE id = $2
	`,
		receiver.BalancePaise-amount,
		receiverID,
	)
	if err != nil {
		return fmt.Errorf("failed to debit receiver: %w", err)
	}

	// Reversal DEBIT ledger entry.
	_, err = dbTx.Exec(ctx, `
		INSERT INTO ledger_entries (
			id, transaction_id, account_id,
			entry_type, amount_paise, is_reversal, created_at
		)
		VALUES ($1, $2, $3, $4, $5, TRUE, $6)
	`,
		uuid.NewString(),
		transactionID,
		receiverID,
		string(domain.Debit),
		amount,
		now,
	)
	if err != nil {
		return fmt.Errorf("failed to create receiver reversal entry: %w", err)
	}

	// Reversal CREDIT ledger entry.
	_, err = dbTx.Exec(ctx, `
		INSERT INTO ledger_entries (
			id, transaction_id, account_id,
			entry_type, amount_paise, is_reversal, created_at
		)
		VALUES ($1, $2, $3, $4, $5, TRUE, $6)
	`,
		uuid.NewString(),
		transactionID,
		originalSenderID,
		string(domain.Credit),
		amount,
		now,
	)
	if err != nil {
		return fmt.Errorf("failed to create sender reversal entry: %w", err)
	}

	// Mark original transaction as reversed.
	_, err = dbTx.Exec(ctx, `
		UPDATE transactions
		SET status = $1, reversal_reason = $2, updated_at = $3
		WHERE id = $4
	`,
		string(domain.TransactionReversed),
		reason,
		now,
		transactionID,
	)
	if err != nil {
		return fmt.Errorf("failed to update transaction status: %w", err)
	}

	if err := dbTx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit reversal: %w", err)
	}

	return nil
}
