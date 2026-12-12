package application

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"upi-payment-system/internal/domain"
	"upi-payment-system/internal/ports/inbound"
	"upi-payment-system/internal/ports/outbound"
)

type AccountService struct {
	accountRepo outbound.AccountRepository
}

func NewAccountService(
	accountRepo outbound.AccountRepository,
) inbound.AccountUseCase {
	return &AccountService{
		accountRepo: accountRepo,
	}
}

// CreateAccount creates a new simulated payment account.
func (s *AccountService) CreateAccount(
	ctx context.Context,
	input inbound.CreateAccountInput,
) (*domain.Account, error) {

	input.UserID = strings.TrimSpace(input.UserID)
	input.UPIID = strings.TrimSpace(strings.ToLower(input.UPIID))

	if input.UserID == "" {
		return nil, errors.New("user ID is required")
	}

	if input.UPIID == "" {
		return nil, errors.New("UPI ID is required")
	}

	// Check whether this UPI ID is already registered.
	existing, err := s.accountRepo.GetByUPIID(ctx, input.UPIID)
	if err != nil {
		return nil, err
	}

	if existing != nil {
		return nil, errors.New("UPI ID is already registered")
	}

	account := &domain.Account{
		ID:           uuid.NewString(),
		UserID:       input.UserID,
		UPIID:        input.UPIID,
		BalancePaise: 0,
		Currency:     "INR",
		CreatedAt:    time.Now().UTC(),
	}

	if err := s.accountRepo.Create(ctx, account); err != nil {
		return nil, err
	}

	return account, nil
}

// GetBalance returns the account balance in paise.
func (s *AccountService) GetBalance(
	ctx context.Context,
	accountID string,
) (int64, error) {

	accountID = strings.TrimSpace(accountID)

	if accountID == "" {
		return 0, errors.New("account ID is required")
	}

	account, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return 0, err
	}

	if account == nil {
		return 0, errors.New("account not found")
	}

	return account.BalancePaise, nil
}

func (s *AccountService) GetBalanceForUser(ctx context.Context, userID string) (int64, error) {
	userID = strings.TrimSpace(userID)

	if userID == "" {
		return 0, errors.New("user ID is required")
	}

	account, err := s.accountRepo.GetByUserID(ctx, userID)
	if err != nil {
		return 0, err
	}

	if account == nil {
		return 0, errors.New("account not found")
	}

	return account.BalancePaise, nil
}

// GetAccountForUser retrieves the account belonging to a user.
func (s *AccountService) GetAccountForUser(
	ctx context.Context,
	userID string,
) (*domain.Account, error) {

	userID = strings.TrimSpace(userID)

	if userID == "" {
		return nil, errors.New("user ID is required")
	}

	account, err := s.accountRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if account == nil {
		return nil, errors.New("account not found")
	}

	return account, nil
}

// ResolveUPIID finds an account using its UPI ID.
func (s *AccountService) ResolveUPIID(
	ctx context.Context,
	upiID string,
) (*domain.Account, error) {

	upiID = strings.TrimSpace(strings.ToLower(upiID))

	if upiID == "" {
		return nil, errors.New("UPI ID is required")
	}

	account, err := s.accountRepo.GetByUPIID(ctx, upiID)
	if err != nil {
		return nil, err
	}

	if account == nil {
		return nil, errors.New("UPI ID not found")
	}

	return account, nil
}
