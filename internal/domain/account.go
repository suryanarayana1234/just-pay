package domain

import "time"

type Account struct {
	ID           string
	UserID       string
	UPIID        string
	BalancePaise int64
	Currency     string
	CreatedAt    time.Time
}
