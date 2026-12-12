package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"upi-payment-system/internal/domain"
)

type AccountPostgresRepository struct {
	db *pgxpool.Pool
}

func NewAccountPostgresRepository(db *pgxpool.Pool) *AccountPostgresRepository {
	return &AccountPostgresRepository{
		db: db,
	}
}

// Create inserts a new account.
func (r *AccountPostgresRepository) Create(
	ctx context.Context,
	account *domain.Account,
) error {
	query := `
		INSERT INTO accounts (
			id, user_id, upi_id, balance_paise, currency, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		account.ID,
		account.UserID,
		account.UPIID,
		account.BalancePaise,
		account.Currency,
		account.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create account: %w", err)
	}

	return nil
}

// GetByID retrieves an account using its ID.
func (r *AccountPostgresRepository) GetByID(
	ctx context.Context,
	id string,
) (*domain.Account, error) {
	query := `
		SELECT id, user_id, upi_id, balance_paise, currency, created_at
		FROM accounts
		WHERE id = $1
	`

	account := &domain.Account{}

	err := r.db.QueryRow(ctx, query, id).Scan(
		&account.ID,
		&account.UserID,
		&account.UPIID,
		&account.BalancePaise,
		&account.Currency,
		&account.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get account by ID: %w", err)
	}

	return account, nil
}

// GetByUPIID retrieves an account using its UPI ID.
func (r *AccountPostgresRepository) GetByUPIID(
	ctx context.Context,
	upiID string,
) (*domain.Account, error) {
	query := `
		SELECT id, user_id, upi_id, balance_paise, currency, created_at
		FROM accounts
		WHERE upi_id = $1
	`

	account := &domain.Account{}

	err := r.db.QueryRow(ctx, query, upiID).Scan(
		&account.ID,
		&account.UserID,
		&account.UPIID,
		&account.BalancePaise,
		&account.Currency,
		&account.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get account by UPI ID: %w", err)
	}

	return account, nil
}

// GetByUserID retrieves an account belonging to a user.
func (r *AccountPostgresRepository) GetByUserID(
	ctx context.Context,
	userID string,
) (*domain.Account, error) {
	query := `
		SELECT id, user_id, upi_id, balance_paise, currency, created_at
		FROM accounts
		WHERE user_id = $1
	`

	account := &domain.Account{}

	err := r.db.QueryRow(ctx, query, userID).Scan(
		&account.ID,
		&account.UserID,
		&account.UPIID,
		&account.BalancePaise,
		&account.Currency,
		&account.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get account by user ID: %w", err)
	}

	return account, nil
}
