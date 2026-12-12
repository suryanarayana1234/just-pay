package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"upi-payment-system/internal/domain"
)

type TransactionPostgresRepository struct {
	db *pgxpool.Pool
}

func NewTransactionPostgresRepository(
	db *pgxpool.Pool,
) *TransactionPostgresRepository {
	return &TransactionPostgresRepository{db: db}
}

// Create inserts a transaction into PostgreSQL.
func (r *TransactionPostgresRepository) Create(
	ctx context.Context,
	transaction *domain.Transaction,
) error {
	query := `
		INSERT INTO transactions (
			id, transaction_type, sender_account_id,
			receiver_account_id, amount_paise, status,
			description, idempotency_key, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		transaction.ID,
		string(transaction.Type),
		nullableString(transaction.SenderAccountID),
		transaction.ReceiverAccountID,
		transaction.AmountPaise,
		string(transaction.Status),
		transaction.Description,
		transaction.IdempotencyKey,
		transaction.CreatedAt,
		transaction.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}

	return nil
}

// nullableString converts an empty sender ID into SQL NULL.
func nullableString(value string) interface{} {
	if value == "" {
		return nil
	}
	return value
}

// scanTransaction scans a database row into a Transaction.
func scanTransaction(
	row pgx.Row,
) (*domain.Transaction, error) {
	transaction := &domain.Transaction{}

	var (
		transactionType string
		senderID        pgtype.Text
		status          string
	)

	err := row.Scan(
		&transaction.ID,
		&transactionType,
		&senderID,
		&transaction.ReceiverAccountID,
		&transaction.AmountPaise,
		&status,
		&transaction.Description,
		&transaction.IdempotencyKey,
		&transaction.CreatedAt,
		&transaction.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	transaction.Type = domain.TransactionType(transactionType)
	transaction.Status = domain.TransactionStatus(status)

	if senderID.Valid {
		transaction.SenderAccountID = senderID.String
	}

	return transaction, nil
}

func scanTransactionWithDirection(
	row pgx.Row,
) (*domain.Transaction, error) {
	transaction := &domain.Transaction{}

	var (
		transactionType string
		direction       string
		senderID        pgtype.Text
		status          string
	)

	err := row.Scan(
		&transaction.ID,
		&transactionType,
		&direction,
		&senderID,
		&transaction.ReceiverAccountID,
		&transaction.AmountPaise,
		&status,
		&transaction.Description,
		&transaction.IdempotencyKey,
		&transaction.CreatedAt,
		&transaction.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	transaction.Type = domain.TransactionType(transactionType)
	transaction.Direction = direction
	transaction.Status = domain.TransactionStatus(status)

	if senderID.Valid {
		transaction.SenderAccountID = senderID.String
	}

	return transaction, nil
}

// GetByID retrieves a transaction using its ID.
func (r *TransactionPostgresRepository) GetByID(
	ctx context.Context,
	id string,
) (*domain.Transaction, error) {
	query := `
		SELECT id, transaction_type, sender_account_id,
			receiver_account_id, amount_paise, status,
			description, idempotency_key, created_at, updated_at
		FROM transactions
		WHERE id = $1
	`

	transaction, err := scanTransaction(r.db.QueryRow(ctx, query, id))

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}

	return transaction, nil
}

// GetByIdempotencyKey retrieves a transaction using its idempotency key.
func (r *TransactionPostgresRepository) GetByIdempotencyKey(
	ctx context.Context,
	key string,
) (*domain.Transaction, error) {
	query := `
		SELECT id, transaction_type, sender_account_id,
			receiver_account_id, amount_paise, status,
			description, idempotency_key, created_at, updated_at
		FROM transactions
		WHERE idempotency_key = $1
	`

	transaction, err := scanTransaction(r.db.QueryRow(ctx, query, key))

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get transaction by idempotency key: %w", err)
	}

	return transaction, nil
}

// GetByAccountID retrieves transactions where the account is sender or receiver.

func (r *TransactionPostgresRepository) GetByAccountID(
	ctx context.Context,
	accountID string,
	limit, offset int,
	fromTime *time.Time,
	toTime *time.Time,
) ([]domain.Transaction, error) {

	query := `
		SELECT
			id,
			transaction_type,
			CASE
				WHEN transaction_type = 'WALLET_TOPUP' THEN 'WALLET_TOPUP'
				WHEN sender_account_id = $1 THEN 'SENT'
				WHEN receiver_account_id = $1 THEN 'RECEIVED'
				ELSE 'UNKNOWN'
			END AS direction,
			sender_account_id,
			receiver_account_id,
			amount_paise,
			status,
			description,
			idempotency_key,
			created_at,
			updated_at
		FROM transactions
		WHERE
			(sender_account_id = $1 OR receiver_account_id = $1)
			AND ($2::timestamptz IS NULL OR created_at >= $2)
			AND ($3::timestamptz IS NULL OR created_at < $3)
		ORDER BY created_at DESC
		LIMIT $4 OFFSET $5
	`

	rows, err := r.db.Query(
		ctx,
		query,
		accountID,
		fromTime,
		toTime,
		limit,
		offset,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to get transaction history: %w",
			err,
		)
	}

	defer rows.Close()

	transactions := make([]domain.Transaction, 0)

	for rows.Next() {
		transaction, err := scanTransactionWithDirection(rows)
		if err != nil {
			return nil, fmt.Errorf(
				"failed to scan transaction: %w",
				err,
			)
		}

		transactions = append(transactions, *transaction)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"failed while reading transactions: %w",
			err,
		)
	}

	return transactions, nil
}
