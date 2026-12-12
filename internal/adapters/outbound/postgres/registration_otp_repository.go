package postgres

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"upi-payment-system/internal/domain"
	"upi-payment-system/internal/ports/outbound"
)

type RegistrationOTPPostgresRepository struct {
	db *pgxpool.Pool
}

func NewRegistrationOTPPostgresRepository(
	db *pgxpool.Pool,
) *RegistrationOTPPostgresRepository {
	return &RegistrationOTPPostgresRepository{
		db: db,
	}
}

// Save stores a pending registration and its hashed OTP.
func (r *RegistrationOTPPostgresRepository) Save(
	ctx context.Context,
	registration *outbound.RegistrationOTP,
) error {
	query := `
		INSERT INTO registration_otps (
			id, full_name, email, phone, password_hash,
			otp_hash, expires_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (email)
		DO UPDATE SET
			full_name = EXCLUDED.full_name,
			phone = EXCLUDED.phone,
			password_hash = EXCLUDED.password_hash,
			otp_hash = EXCLUDED.otp_hash,
			expires_at = EXCLUDED.expires_at,
			attempts = 0,
			created_at = NOW()
	`

	_, err := r.db.Exec(
		ctx,
		query,
		registration.ID,
		registration.FullName,
		registration.Email,
		registration.Phone,
		registration.PasswordHash,
		registration.OTPHash,
		registration.ExpiresAt,
	)

	if err != nil {
		return fmt.Errorf("failed to save registration OTP: %w", err)
	}

	return nil
}

// GetByEmail retrieves a pending registration.
func (r *RegistrationOTPPostgresRepository) GetByEmail(
	ctx context.Context,
	email string,
) (*outbound.RegistrationOTP, error) {
	query := `
		SELECT id, full_name, email, phone, password_hash,
		       otp_hash, expires_at, attempts
		FROM registration_otps
		WHERE email = $1
	`

	registration := &outbound.RegistrationOTP{}

	err := r.db.QueryRow(ctx, query, email).Scan(
		&registration.ID,
		&registration.FullName,
		&registration.Email,
		&registration.Phone,
		&registration.PasswordHash,
		&registration.OTPHash,
		&registration.ExpiresAt,
		&registration.Attempts,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get registration OTP: %w", err)
	}

	return registration, nil
}

// IncrementAttempts increases failed OTP attempts.
func (r *RegistrationOTPPostgresRepository) IncrementAttempts(
	ctx context.Context,
	email string,
) error {
	query := `
		UPDATE registration_otps
		SET attempts = attempts + 1
		WHERE email = $1 AND attempts < 5
	`

	result, err := r.db.Exec(ctx, query, email)
	if err != nil {
		return fmt.Errorf("failed to increment OTP attempts: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("OTP attempt limit reached or registration not found")
	}

	return nil
}

// generateUPIID creates a unique UPI ID for a new user.
func generateUPIID(fullName, phone string) string {
	name := strings.ToLower(strings.TrimSpace(fullName))
	name = regexp.MustCompile(`[^a-z0-9]`).ReplaceAllString(name, "")

	if name == "" {
		name = "user"
	}

	if len(name) > 20 {
		name = name[:20]
	}

	phoneDigits := regexp.MustCompile(`[^0-9]`).ReplaceAllString(phone, "")

	if len(phoneDigits) > 4 {
		phoneDigits = phoneDigits[len(phoneDigits)-4:]
	}

	randomSuffix := strings.ReplaceAll(uuid.NewString(), "-", "")[:8]

	return name + phoneDigits + randomSuffix + "@justpay"
}

// CompleteRegistration creates a verified user and wallet account
// in a single database transaction.
func (r *RegistrationOTPPostgresRepository) CompleteRegistration(
	ctx context.Context,
	email string,
	expectedOTPHash string,
) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin registration transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var registration outbound.RegistrationOTP

	query := `
		SELECT id, full_name, email, phone, password_hash,
		       otp_hash, expires_at, attempts
		FROM registration_otps
		WHERE email = $1
		FOR UPDATE
	`

	err = tx.QueryRow(ctx, query, email).Scan(
		&registration.ID,
		&registration.FullName,
		&registration.Email,
		&registration.Phone,
		&registration.PasswordHash,
		&registration.OTPHash,
		&registration.ExpiresAt,
		&registration.Attempts,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}

	if err != nil {
		return fmt.Errorf("failed to retrieve pending registration: %w", err)
	}

	if !registration.ExpiresAt.After(time.Now()) {
		return fmt.Errorf("registration OTP has expired")
	}

	if registration.Attempts >= 5 {
		return fmt.Errorf("OTP attempt limit reached")
	}

	if registration.OTPHash != expectedOTPHash {
		return fmt.Errorf("registration OTP has changed; request a new OTP")
	}

	// Step 1: Create the verified user.
	insertUserQuery := `
		INSERT INTO users (
			id, full_name, email, phone, password_hash,
			is_verified, created_at
		)
		VALUES ($1, $2, $3, $4, $5, TRUE, NOW())
	`

	_, err = tx.Exec(
		ctx,
		insertUserQuery,
		registration.ID,
		registration.FullName,
		registration.Email,
		registration.Phone,
		registration.PasswordHash,
	)

	if err != nil {
		return fmt.Errorf("failed to create verified user: %w", err)
	}

	// Step 2: Generate a unique wallet account ID and UPI ID.
	accountID := uuid.NewString()
	upiID := generateUPIID(registration.FullName, registration.Phone)

	// Step 3: Create the wallet with zero balance.
	insertAccountQuery := `
		INSERT INTO accounts (
			id, user_id, upi_id, balance_paise,
			currency, created_at
		)
		VALUES ($1, $2, $3, 0, 'INR', NOW())
	`

	_, err = tx.Exec(
		ctx,
		insertAccountQuery,
		accountID,
		registration.ID,
		upiID,
	)

	if err != nil {
		return fmt.Errorf("failed to create wallet account: %w", err)
	}

	// Step 4: Delete the pending registration OTP.
	_, err = tx.Exec(
		ctx,
		`DELETE FROM registration_otps WHERE email = $1`,
		email,
	)

	if err != nil {
		return fmt.Errorf("failed to delete registration OTP: %w", err)
	}

	// Step 5: Commit user and wallet together.
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit registration: %w", err)
	}

	return nil
}
