package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"upi-payment-system/internal/ports/outbound"
)

type PasswordResetPostgresRepository struct {
	db *pgxpool.Pool
}

func NewPasswordResetPostgresRepository(
	db *pgxpool.Pool,
) *PasswordResetPostgresRepository {
	return &PasswordResetPostgresRepository{
		db: db,
	}
}

func (r *PasswordResetPostgresRepository) SaveOTP(
	ctx context.Context,
	otp *outbound.PasswordResetOTP,
) error {
	query := `
		INSERT INTO password_reset_otps (
			user_id, otp_hash, expires_at, attempts
		)
		VALUES ($1, $2, $3, 0)
		ON CONFLICT (user_id)
		DO UPDATE SET
			otp_hash = EXCLUDED.otp_hash,
			expires_at = EXCLUDED.expires_at,
			attempts = 0,
			created_at = NOW()
	`

	_, err := r.db.Exec(
		ctx,
		query,
		otp.UserID,
		otp.OTPHash,
		otp.ExpiresAt,
	)
	if err != nil {
		return fmt.Errorf("failed to save password reset OTP: %w", err)
	}

	return nil
}

func (r *PasswordResetPostgresRepository) GetOTP(
	ctx context.Context,
	userID string,
) (*outbound.PasswordResetOTP, error) {
	query := `
		SELECT user_id, otp_hash, expires_at, attempts
		FROM password_reset_otps
		WHERE user_id = $1
	`

	otp := &outbound.PasswordResetOTP{}

	err := r.db.QueryRow(ctx, query, userID).Scan(
		&otp.UserID,
		&otp.OTPHash,
		&otp.ExpiresAt,
		&otp.Attempts,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get password reset OTP: %w", err)
	}

	return otp, nil
}

func (r *PasswordResetPostgresRepository) IncrementAttempts(
	ctx context.Context,
	userID string,
) error {
	query := `
		UPDATE password_reset_otps
		SET attempts = attempts + 1
		WHERE user_id = $1 AND attempts < 5
	`

	_, err := r.db.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("failed to increment OTP attempts: %w", err)
	}

	return nil
}

// CompletePasswordReset atomically updates the password and consumes the OTP.
func (r *PasswordResetPostgresRepository) CompletePasswordReset(
	ctx context.Context,
	userID string,
	otpHash string,
	newPasswordHash string,
) (bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("failed to begin password reset transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Lock and validate the OTP record.
	var storedHash string

	err = tx.QueryRow(ctx, `
		SELECT otp_hash
		FROM password_reset_otps
		WHERE user_id = $1
		  AND expires_at > NOW()
		  AND attempts < 5
		FOR UPDATE
	`, userID).Scan(&storedHash)

	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("failed to validate OTP record: %w", err)
	}

	// Ensure the OTP has not changed since the application verified it.
	if storedHash != otpHash {
		return false, nil
	}

	// Update the user's password.
	result, err := tx.Exec(ctx, `
		UPDATE users
		SET password_hash = $1
		WHERE id = $2
	`, newPasswordHash, userID)

	if err != nil {
		return false, fmt.Errorf("failed to update password: %w", err)
	}

	if result.RowsAffected() != 1 {
		return false, fmt.Errorf("user not found during password reset")
	}

	// Consume the OTP so it cannot be reused.
	_, err = tx.Exec(ctx, `
		DELETE FROM password_reset_otps
		WHERE user_id = $1
	`, userID)

	if err != nil {
		return false, fmt.Errorf("failed to delete used OTP: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("failed to commit password reset: %w", err)
	}

	return true, nil
}
