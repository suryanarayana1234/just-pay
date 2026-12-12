package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"upi-payment-system/internal/domain"
)

type LedgerPostgresRepository struct {
	db *pgxpool.Pool
}

func NewLedgerPostgresRepository(
	db *pgxpool.Pool,
) *LedgerPostgresRepository {
	return &LedgerPostgresRepository{
		db: db,
	}
}

// GetByTransactionID retrieves all ledger entries for a payment.
func (r *LedgerPostgresRepository) GetByTransactionID(
	ctx context.Context,
	transactionID string,
) ([]domain.LedgerEntry, error) {
	query := `
		SELECT
			id,
			transaction_id,
			account_id,
			entry_type,
			amount_paise,
			created_at
		FROM ledger_entries
		WHERE transaction_id = $1
		ORDER BY created_at ASC, id ASC
	`

	rows, err := r.db.Query(ctx, query, transactionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get ledger entries: %w", err)
	}
	defer rows.Close()

	entries := make([]domain.LedgerEntry, 0)

	for rows.Next() {
		var entry domain.LedgerEntry
		var entryType string

		err := rows.Scan(
			&entry.ID,
			&entry.TransactionID,
			&entry.AccountID,
			&entryType,
			&entry.AmountPaise,
			&entry.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan ledger entry: %w", err)
		}

		entry.EntryType = domain.EntryType(entryType)
		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error reading ledger entries: %w", err)
	}

	return entries, nil
}
