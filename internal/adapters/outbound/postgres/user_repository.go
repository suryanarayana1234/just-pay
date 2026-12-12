package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"upi-payment-system/internal/domain"
)

type UserPostgresRepository struct {
	db *pgxpool.Pool
}

func NewUserPostgresRepository(db *pgxpool.Pool) *UserPostgresRepository {
	return &UserPostgresRepository{
		db: db,
	}
}

// Create inserts a new user into PostgreSQL.
func (r *UserPostgresRepository) Create(
	ctx context.Context,
	user *domain.User,
) error {
	query := `
		INSERT INTO users (
			id,
			full_name,
			email,
			phone,
			password_hash,
			is_verified,
			created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		user.ID,
		user.FullName,
		user.Email,
		user.Phone,
		user.PasswordHash,
		user.IsVerified,
		user.CreatedAt,
	)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf(
				"%w: email or phone already registered",
				domain.ErrUserAlreadyExists,
			)
		}

		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

// GetByID retrieves a user using their ID.
func (r *UserPostgresRepository) GetByID(
	ctx context.Context,
	id string,
) (*domain.User, error) {
	query := `
		SELECT id, full_name, email, phone, password_hash,
		       is_verified, created_at
		FROM users
		WHERE id = $1
	`

	user := &domain.User{}

	err := r.db.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.FullName,
		&user.Email,
		&user.Phone,
		&user.PasswordHash,
		&user.IsVerified,
		&user.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get user by ID: %w", err)
	}

	return user, nil
}

// GetByEmail retrieves a user using their email.
func (r *UserPostgresRepository) GetByEmail(
	ctx context.Context,
	email string,
) (*domain.User, error) {
	query := `
		SELECT id, full_name, email, phone, password_hash,
		       is_verified, created_at
		FROM users
		WHERE email = $1
	`

	user := &domain.User{}

	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.FullName,
		&user.Email,
		&user.Phone,
		&user.PasswordHash,
		&user.IsVerified,
		&user.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	return user, nil
}

// GetByPhone retrieves a user using their phone number.
func (r *UserPostgresRepository) GetByPhone(
	ctx context.Context,
	phone string,
) (*domain.User, error) {
	query := `
		SELECT id, full_name, email, phone, password_hash,
		       is_verified, created_at
		FROM users
		WHERE phone = $1
	`

	user := &domain.User{}

	err := r.db.QueryRow(ctx, query, phone).Scan(
		&user.ID,
		&user.FullName,
		&user.Email,
		&user.Phone,
		&user.PasswordHash,
		&user.IsVerified,
		&user.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get user by phone: %w", err)
	}

	return user, nil
}

// GetByEmailOrPhone retrieves a user using either email or phone.
func (r *UserPostgresRepository) GetByEmailOrPhone(
	ctx context.Context,
	identifier string,
) (*domain.User, error) {
	query := `
		SELECT id, full_name, email, phone, password_hash,
		       is_verified, created_at
		FROM users
		WHERE email = $1 OR phone = $1
	`

	user := &domain.User{}

	err := r.db.QueryRow(ctx, query, identifier).Scan(
		&user.ID,
		&user.FullName,
		&user.Email,
		&user.Phone,
		&user.PasswordHash,
		&user.IsVerified,
		&user.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf(
			"failed to get user by email or phone: %w",
			err,
		)
	}

	return user, nil
}

// VerifyEmail marks a user's email as verified.
func (r *UserPostgresRepository) VerifyEmail(
	ctx context.Context,
	userID string,
) error {
	query := `
		UPDATE users
		SET is_verified = TRUE
		WHERE id = $1
	`

	result, err := r.db.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("failed to verify email: %w", err)
	}

	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return nil
}
