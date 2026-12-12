package application

import (
	"upi-payment-system/internal/domain"
)
var (
	ErrInvalidInput       = domain.ErrInvalidInput
	ErrNotFound           = domain.ErrNotFound
	ErrConflict           = domain.ErrConflict
	ErrForbidden          = domain.ErrForbidden
	ErrInsufficientFunds  = domain.ErrInsufficientFunds
	ErrInvalidCredentials = domain.ErrInvalidCredentials
	ErrUserAlreadyExists  = domain.ErrUserAlreadyExists
)
