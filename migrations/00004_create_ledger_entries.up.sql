CREATE TABLE IF NOT EXISTS ledger_entries (
  id CHAR(36) PRIMARY KEY DEFAULT (UUID()),
  wallet_id CHAR(36) NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
  type VARCHAR(50) NOT NULL,
  amount DECIMAL(20,4) NOT NULL,
  balance_after DECIMAL(20,4) NOT NULL,
  reference_type VARCHAR(50) NOT NULL,
  reference_id CHAR(36) NULL,
  description TEXT,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_ledger_entries_wallet_id ON ledger_entries(wallet_id);
CREATE INDEX idx_ledger_entries_wallet_created ON ledger_entries(wallet_id, created_at);
CREATE INDEX idx_ledger_entries_type ON ledger_entries(type);
CREATE INDEX idx_ledger_entries_reference_type ON ledger_entries(reference_type);
CREATE INDEX idx_ledger_entries_reference_id ON ledger_entries(reference_id);
