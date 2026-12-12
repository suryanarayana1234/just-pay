package domain

import "time"

type EntryType string

const (
	Debit  EntryType = "DEBIT"
	Credit EntryType = "CREDIT"
)

type LedgerEntry struct {
	ID            string
	TransactionID string
	AccountID     string
	EntryType     EntryType
	AmountPaise   int64
	CreatedAt     time.Time
}
