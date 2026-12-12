
BEGIN;

-- Allow sender_account_id to be NULL for wallet top-ups.
ALTER TABLE transactions
ALTER COLUMN sender_account_id DROP NOT NULL;

-- Add a transaction type. Existing transactions become TRANSFER.
ALTER TABLE transactions
ADD COLUMN transaction_type VARCHAR(20) NOT NULL DEFAULT 'TRANSFER';

-- Restrict supported transaction types.
ALTER TABLE transactions
ADD CONSTRAINT chk_transaction_type
CHECK (transaction_type IN ('TRANSFER', 'WALLET_TOPUP'));

-- Replace the old sender/receiver constraint.
ALTER TABLE transactions
DROP CONSTRAINT transactions_check;

-- Transfers need two different accounts.
-- Top-ups need a receiver and no sender.
ALTER TABLE transactions
ADD CONSTRAINT chk_transaction_accounts
CHECK (
    (
        transaction_type = 'TRANSFER'
        AND sender_account_id IS NOT NULL
        AND receiver_account_id IS NOT NULL
        AND sender_account_id <> receiver_account_id
    )
    OR
    (
        transaction_type = 'WALLET_TOPUP'
        AND sender_account_id IS NULL
        AND receiver_account_id IS NOT NULL
    )
);

COMMIT;
