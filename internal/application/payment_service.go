package application

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"upi-payment-system/internal/domain"
	"upi-payment-system/internal/ports/inbound"
	"upi-payment-system/internal/ports/outbound"
)

type PaymentService struct {
	accountRepo     outbound.AccountRepository
	transactionRepo outbound.TransactionRepository
	processor       outbound.PaymentProcessor
}

func NewPaymentService(
	accountRepo outbound.AccountRepository,
	transactionRepo outbound.TransactionRepository,
	processor outbound.PaymentProcessor,
) inbound.PaymentUseCase {
	return &PaymentService{
		accountRepo:     accountRepo,
		transactionRepo: transactionRepo,
		processor:       processor,
	}
}

// SendPayment transfers money between two simulated accounts.
func (s *PaymentService) SendPayment(
	ctx context.Context,
	input inbound.SendPaymentInput,
) (*domain.Transaction, error) {

	input.UserID = strings.TrimSpace(input.UserID)
	input.ReceiverUPIID = strings.TrimSpace(strings.ToLower(input.ReceiverUPIID))
	input.IdempotencyKey = strings.TrimSpace(input.IdempotencyKey)
	input.Description = strings.TrimSpace(input.Description)

	if input.UserID == "" {
		return nil, fmt.Errorf("%w: user ID is required", ErrInvalidInput)
	}

	if input.ReceiverUPIID == "" {
		return nil, fmt.Errorf("%w: receiver UPI ID is required", ErrInvalidInput)
	}

	if input.AmountPaise <= 0 {
		return nil, fmt.Errorf("%w: payment amount must be greater than zero", ErrInvalidInput)
	}

	if input.IdempotencyKey == "" {
		return nil, fmt.Errorf("%w: idempotency key is required", ErrInvalidInput)
	}

	// Find the sender's account using the authenticated user ID.
	sender, err := s.accountRepo.GetByUserID(ctx, input.UserID)
	if err != nil {
		return nil, fmt.Errorf("get sender account: %w", err)
	}

	if sender == nil {
		return nil, fmt.Errorf("%w: sender account not found", ErrNotFound)
	}

	// Find the receiver using their UPI ID.
	receiver, err := s.accountRepo.GetByUPIID(ctx, input.ReceiverUPIID)
	if err != nil {
		return nil, fmt.Errorf("get receiver account: %w", err)
	}

	if receiver == nil {
		return nil, fmt.Errorf("%w: receiver account not found", ErrNotFound)
	}

	if receiver.ID == sender.ID {
		return nil, fmt.Errorf("%w: sender and receiver cannot be the same account", ErrInvalidInput)
	}

	now := time.Now().UTC()

	transaction := &domain.Transaction{
		ID:                uuid.NewString(),
		SenderAccountID:   sender.ID,
		ReceiverAccountID: receiver.ID,
		AmountPaise:       input.AmountPaise,
		Status:            domain.TransactionPending,
		Description:       input.Description,
		IdempotencyKey:    input.IdempotencyKey,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	// The processor handles the atomic database transaction.
	result, err := s.processor.ProcessPayment(ctx, transaction)
	if err != nil {
		return nil, fmt.Errorf("process payment: %w", err)
	}

	return result, nil
}

// TopUpWallet adds simulated money to the authenticated user's wallet.
func (s *PaymentService) TopUpWallet(
	ctx context.Context,
	input inbound.TopUpWalletInput,
) (*domain.Transaction, error) {

	input.UserID = strings.TrimSpace(input.UserID)
	input.IdempotencyKey = strings.TrimSpace(input.IdempotencyKey)

	if input.UserID == "" {
		return nil, fmt.Errorf("%w: user ID is required", ErrInvalidInput)
	}

	if input.AmountPaise <= 0 {
		return nil, fmt.Errorf("%w: top-up amount must be greater than zero", ErrInvalidInput)
	}

	if input.IdempotencyKey == "" {
		return nil, fmt.Errorf("%w: idempotency key is required", ErrInvalidInput)
	}

	if len(input.IdempotencyKey) > 128 {
		return nil, fmt.Errorf("%w: idempotency key is too long", ErrInvalidInput)
	}

	// Find the wallet belonging to the authenticated user.
	account, err := s.accountRepo.GetByUserID(ctx, input.UserID)
	if err != nil {
		return nil, fmt.Errorf("get wallet account: %w", err)
	}

	if account == nil {
		return nil, fmt.Errorf("%w: wallet account not found", ErrNotFound)
	}

	now := time.Now().UTC()

	transaction := &domain.Transaction{
		ID:                uuid.NewString(),
		Type:              domain.TransactionWalletTopUp,
		SenderAccountID:   "",
		ReceiverAccountID: account.ID,
		AmountPaise:       input.AmountPaise,
		Status:            domain.TransactionPending,
		Description:       "Wallet top-up",
		IdempotencyKey:    input.IdempotencyKey,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	// The processor handles the balance update and ledger entry atomically.
	result, err := s.processor.TopUpWallet(ctx, transaction)
	if err != nil {
		return nil, fmt.Errorf("process wallet top-up: %w", err)
	}

	return result, nil
}

// GetPayment retrieves a transaction by its ID.
func (s *PaymentService) GetPayment(
	ctx context.Context,
	userID string,
	transactionID string,
) (*domain.Transaction, error) {

	userID = strings.TrimSpace(userID)
	transactionID = strings.TrimSpace(transactionID)

	if userID == "" || transactionID == "" {
		return nil, fmt.Errorf("%w: user ID and transaction ID are required", ErrInvalidInput)
	}

	account, err := s.accountRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get account: %w", err)
	}

	if account == nil {
		return nil, fmt.Errorf("%w: account not found", ErrNotFound)
	}

	transaction, err := s.transactionRepo.GetByID(ctx, transactionID)
	if err != nil {
		return nil, fmt.Errorf("get transaction: %w", err)
	}

	if transaction == nil {
		return nil, fmt.Errorf("%w: transaction not found", ErrNotFound)
	}

	// Do not reveal transactions belonging to unrelated users.
	if transaction.SenderAccountID != account.ID &&
		transaction.ReceiverAccountID != account.ID {
		return nil, fmt.Errorf("%w: transaction not found", ErrNotFound)
	}

	return transaction, nil
}

// GetPaymentHistory retrieves an account's transaction history.

func (s *PaymentService) GetPaymentHistory(
	ctx context.Context,
	userID string,
	limit int,
	offset int,
	fromDate string,
	toDate string,
) ([]domain.Transaction, error) {

	userID = strings.TrimSpace(userID)
	fromDate = strings.TrimSpace(fromDate)
	toDate = strings.TrimSpace(toDate)

	if userID == "" {
		return nil, fmt.Errorf("%w: user ID is required", ErrInvalidInput)
	}

	account, err := s.accountRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get account: %w", err)
	}

	if account == nil {
		return nil, fmt.Errorf("%w: account not found", ErrNotFound)
	}

	if limit <= 0 {
		limit = 20
	}

	if limit > 100 {
		limit = 100
	}

	if offset < 0 {
		return nil, fmt.Errorf("%w: offset cannot be negative", ErrInvalidInput)
	}

	var fromTime *time.Time
	var toTime *time.Time

	// Both dates must be provided together.
	if (fromDate == "") != (toDate == "") {
		return nil, fmt.Errorf(
			"%w: both from_date and to_date are required",
			ErrInvalidInput,
		)
	}

	if fromDate != "" {
		// India uses UTC+05:30.
		ist := time.FixedZone("IST", 5*60*60+30*60)

		startDate, err := time.ParseInLocation(
			"2006-01-02",
			fromDate,
			ist,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"%w: invalid from_date, expected YYYY-MM-DD",
				ErrInvalidInput,
			)
		}

		endDate, err := time.ParseInLocation(
			"2006-01-02",
			toDate,
			ist,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"%w: invalid to_date, expected YYYY-MM-DD",
				ErrInvalidInput,
			)
		}

		if startDate.After(endDate) {
			return nil, fmt.Errorf(
				"%w: from_date cannot be after to_date",
				ErrInvalidInput,
			)
		}

		// Use an exclusive upper boundary so the entire
		// selected end date is included.
		endExclusive := endDate.AddDate(0, 0, 1)

		fromTime = &startDate
		toTime = &endExclusive
	}

	transactions, err := s.transactionRepo.GetByAccountID(
		ctx,
		account.ID,
		limit,
		offset,
		fromTime,
		toTime,
	)
	if err != nil {
		return nil, fmt.Errorf("get payment history: %w", err)
	}

	return transactions, nil
}

// ReversePayment reverses a previously completed payment.
func (s *PaymentService) ReversePayment(
	ctx context.Context,
	userID string,
	transactionID string,
	reason string,
) error {

	userID = strings.TrimSpace(userID)
	transactionID = strings.TrimSpace(transactionID)
	reason = strings.TrimSpace(reason)

	if userID == "" || transactionID == "" || reason == "" {
		return fmt.Errorf("%w: user ID, transaction ID and reason are required", ErrInvalidInput)
	}

	account, err := s.accountRepo.GetByUserID(ctx, userID)
	if err != nil {
		return fmt.Errorf("get account: %w", err)
	}

	if account == nil {
		return fmt.Errorf("%w: account not found", ErrNotFound)
	}

	transaction, err := s.transactionRepo.GetByID(ctx, transactionID)
	if err != nil {
		return fmt.Errorf("get transaction: %w", err)
	}

	if transaction == nil {
		return fmt.Errorf("%w: transaction not found", ErrNotFound)
	}

	if transaction.SenderAccountID != account.ID {
		return fmt.Errorf("%w: only the original sender can reverse this payment", ErrForbidden)
	}

	if err := s.processor.ReversePayment(ctx, transactionID, reason); err != nil {
		return fmt.Errorf("reverse payment: %w", err)
	}

	return nil
}
