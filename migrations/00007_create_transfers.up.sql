CREATE TABLE IF NOT EXISTS transfers (
  id CHAR(36) PRIMARY KEY DEFAULT (UUID()),
  from_wallet_id CHAR(36) NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
  to_wallet_id CHAR(36) NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
  amount DECIMAL(20,4) NOT NULL,
  currency VARCHAR(3) NOT NULL,
  status VARCHAR(50) NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at TIMESTAMP
);

CREATE INDEX idx_transfers_from_wallet_id ON transfers(from_wallet_id);
CREATE INDEX idx_transfers_to_wallet_id ON transfers(to_wallet_id);
CREATE INDEX idx_transfers_status ON transfers(status);
