-- Update precision to 2 decimal places
ALTER TABLE wallets MODIFY balance DECIMAL(20,2) NOT NULL DEFAULT 0;
ALTER TABLE ledger_entries MODIFY amount DECIMAL(20,2) NOT NULL;
ALTER TABLE ledger_entries MODIFY balance_after DECIMAL(20,2) NOT NULL;
ALTER TABLE topups MODIFY amount DECIMAL(20,2) NOT NULL;
ALTER TABLE payments MODIFY amount DECIMAL(20,2) NOT NULL;
ALTER TABLE transfers MODIFY amount DECIMAL(20,2) NOT NULL;
