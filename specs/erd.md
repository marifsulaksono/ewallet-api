# Entity Relationship Diagram (ERD) - E-Wallet System

## Analysis (Updated)

Berdasarkan PRD dan boilerplate yang ada, sistem E-Wallet ini dirancang dengan prinsip **ledger-based audit**. Artinya, saldo wallet merupakan hasil akumulasi dari seluruh entri ledger. Untuk efisiensi query, saldo tetap disimpan di tabel `wallets` namun harus selalu sinkron dengan tabel `ledger_entries`.

Berdasarkan feedback, desain database disempurnakan untuk meningkatkan kemampuan audit dan fleksibilitas filtering dengan penambahan index pada kolom-kolom kritikal.

### Key Business Rules:

1. **Multi-Currency**: Satu user dapat memiliki banyak wallet, tetapi hanya satu wallet untuk setiap currency (misal: 1 wallet USD, 1 wallet IDR).
2. **Atomic Transactions**: Operasi transfer melibatkan debit dari satu wallet dan credit ke wallet lain dalam satu transaksi database. Penambahan record di tabel header dan ledger harus dilakukan dalam satu transaksi database.
3. **Decimal Precision**: Semua nominal menggunakan tipe data decimal/fixed-point (DECIMAL(20,4)) untuk menghindari floating point error.
4. **Append-Only Ledger**: Tabel ledger hanya boleh ditambah (INSERT), tidak boleh diubah atau dihapus.
5. **Idempotency**: Untuk mencegah double top-up/payment akibat retry request.
6. **Ledger Integrity**: `ledger_entries` menyimpan nominal positif dengan kolom `type` (DEBIT/CREDIT) untuk menentukan arah arus kas.
7. **Transaction Headers**: Setiap operasi bisnis (`topups`, `payments`, `transfers`) memiliki tabel header sendiri untuk menyimpan metadata spesifik, sementara `ledger_entries` mencatat dampaknya ke saldo wallet.

---

## DBML (Database Markup Language)

```dbml
// Use snake_case as per Constitution

Table users {
  id uuid [pk]
  name varchar(100)
  email varchar(300) [unique, not null]
  password varchar
  role_id uuid
  created_at timestamp
  updated_at timestamp
}

Table roles {
  id uuid [pk]
  name varchar
}

Table wallets {
  id uuid [pk]
  user_id uuid [not null, ref: > users.id]
  currency varchar(3) [not null]
  balance decimal(20,4) [not null, default: 0]
  status varchar [not null, default: 'ACTIVE'] // ACTIVE, SUSPENDED
  created_at timestamp
  updated_at timestamp
  deleted_at timestamp

  Indexes {
    (user_id, currency) [unique]
    status
  }
}

Table ledger_entries {
  id uuid [pk]
  wallet_id uuid [not null, ref: > wallets.id]
  type varchar [not null] // DEBIT (mengurangi saldo), CREDIT (menambah saldo)
  amount decimal(20,4) [not null] // Selalu positif
  balance_after decimal(20,4) [not null]
  reference_type varchar [not null] // TOPUP, PAYMENT, TRANSFER_OUT, TRANSFER_IN
  reference_id uuid [note: 'ID dari tabel topups/payments/transfers']
  description text
  created_at timestamp

  Indexes {
    wallet_id
    (wallet_id, created_at) // Mempercepat query histori balance
    type
    reference_type
  }
}

Table topups {
  id uuid [pk]
  wallet_id uuid [not null, ref: > wallets.id]
  amount decimal(20,4) [not null]
  status varchar [not null] // SUCCESS, FAILED
  created_at timestamp

  Indexes {
    wallet_id
    status
  }
}

Table payments {
  id uuid [pk]
  wallet_id uuid [not null, ref: > wallets.id]
  amount decimal(20,4) [not null]
  status varchar [not null] // SUCCESS, FAILED
  created_at timestamp

  Indexes {
    wallet_id
    status
  }
}

Table transfers {
  id uuid [pk]
  from_wallet_id uuid [not null, ref: > wallets.id]
  to_wallet_id uuid [not null, ref: > wallets.id]
  amount decimal(20,4) [not null]
  currency varchar(3) [not null]
  status varchar [not null] // SUCCESS, FAILED, CANCELLED
  created_at timestamp

  Indexes {
    from_wallet_id
    to_wallet_id
    status
  }
}

Table idempotency_keys {
  key varchar [pk]
  response_code integer
  response_body text
  created_at timestamp
}
```

---

## Tabel Penjelasan

| Tabel              | Tanggung Jawab Bisnis                                                                 |
| ------------------ | ------------------------------------------------------------------------------------- |
| `users`            | Data identitas pengguna.                                                              |
| `wallets`          | Saldo riil dan status wallet (ACTIVE/SUSPENDED).                                      |
| `ledger_entries`   | **Source of Truth**. Rekaman detail arus kas (Debit/Credit).                          |
| `topups`           | Rekaman aksi penambahan saldo.                                                        |
| `payments`         | Rekaman aksi pembelanjaan saldo.                                                      |
| `transfers`        | Rekaman aksi perpindahan saldo antar wallet dengan status (SUCCESS/FAILED/CANCELLED). |
| `idempotency_keys` | Menjamin request identik tidak diproses ulang.                                        |
