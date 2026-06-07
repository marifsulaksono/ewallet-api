# System Specification - E-Wallet System

## 1. Pendahuluan

Sistem E-Wallet ini merupakan core ledger untuk aplikasi fintech yang mendukung operasional multi-currency secara aman dan akurat. Sistem menjamin integritas data saldo dengan akurasi desimal yang tinggi.

## 2. Model Data Utama

### 2.1 Wallet

Setiap Wallet memiliki atribut sebagai berikut:

- **wallet_id**: Identifier unik untuk setiap wallet.
- **owner_id**: Identifier pemilik wallet.
- **currency**: Kode mata uang ISO (contoh: USD, IDR, EUR).
- **balance**: Saldo dalam format decimal/fixed-point.
- **status**: Status wallet (`ACTIVE` atau `SUSPENDED`).

**Aturan Bisnis Wallet:**

- Satu pengguna dapat memiliki beberapa wallet, namun dibatasi maksimal satu wallet untuk setiap jenis mata uang.
- Saldo wallet tidak diperbolehkan bernilai negatif.
- Sistem mampu menangani saldo dalam jumlah besar secara aman (hingga 1.000.000.000,00 atau lebih).

### 2.2 Ledger

Sistem menggunakan pendekatan _ledger-based_ sebagai sumber kebenaran data:

- Mencatat setiap perubahan pada saldo wallet.
- Entri ledger bersifat _append-only_ (tidak dapat diubah atau dihapus).
- Saldo wallet harus selalu sama dengan total akumulasi dari seluruh entri ledger terkait.
- Setiap entri ledger harus mencatat mata uang dan nominal secara detail.

## 3. Operasi Sistem

1.  **Pembuatan Wallet**: Membuat wallet baru berdasarkan mata uang tertentu untuk pengguna.
2.  **Top-up**: Menambahkan dana ke wallet dalam mata uang yang sesuai.
3.  **Pembayaran (Payment)**: Mengurangi dana dari wallet untuk transaksi pembelanjaan.
4.  **Transfer**: Memindahkan dana antar wallet pengguna. Operasi ini hanya diizinkan jika kedua wallet memiliki mata uang yang sama.
5.  **Penangguhan Wallet (Suspend)**: Memblokir operasional wallet sehingga tidak dapat melakukan transaksi.
6.  **Query Wallet**: Mengambil informasi saldo terkini dan status wallet.
7.  **Validasi Multi-Currency**: Mencegah operasi lintas mata uang yang tidak valid.

## 4. Aturan Teknis

- **Akurasi Finansial**: Semua nominal harus menggunakan tipe data _decimal/fixed-point_. Jangan menggunakan aritmatika _floating-point_ (float32/float64).
- **Atomisitas**: Semua operasi yang mempengaruhi saldo harus bersifat atomik dan transaksional (ACID).
- **Keamanan Konkurensi**: Sistem harus mampu menangani request konkuren secara aman untuk mencegah _race condition_ pada saldo.

## 5. Penanganan Kasus Khusus (Edge Cases)

- **Presisi Desimal**:
  - Top-up dengan nilai desimal lebih dari 2 angka di belakang koma akan dibulatkan ke atas (contoh: 12.345 menjadi 12.35).
  - Pembayaran dengan nilai di bawah unit terkecil akan ditolak.
- **Ketidakcocokan Mata uang**: Transfer antar wallet dengan mata uang berbeda akan ditolak secara otomatis.
- **Nominal Tidak Valid**: Menolak operasi dengan nominal 0.00 atau negatif.
*   **Duplikasi Request**: Sistem menjamin bahwa request ganda dengan ID yang sama akan menghasilkan response yang identik (Idempotency).
    *   **Mekanisme Deterministik**: Jika dua request identik datang secara konkuren, sistem akan menahan request kedua hingga request pertama selesai diproses, kemudian memberikan hasil yang sama persis (Replay Response) tanpa mengembalikan error teknis.
*   **Pembelanjaan Konkuren**: Beberapa pembayaran yang terjadi bersamaan tidak boleh menyebabkan saldo menjadi negatif.

- **Kegagalan Parsial**: Proses _debit_ dan _credit_ dalam satu transfer harus diproses secara atomik.
- **Integritas Saldo vs Ledger**: Saldo wallet harus selalu sinkron dengan total entri ledger.
- **Operasi pada Wallet Tertangguhkan**: Wallet dengan status `SUSPENDED` tidak diizinkan melakukan top-up, pembayaran, maupun transfer.
- **Konsistensi Urutan**: Operasi harus tetap konsisten terlepas dari urutan kedatangan request.
- **Konsistensi Read-After-Write**: Query saldo harus mencerminkan hasil dari transaksi terakhir yang telah berhasil di-commit.
- **Pemulihan Sistem**: Transaksi yang terhenti akibat gangguan sistem tidak boleh meninggalkan wallet dalam kondisi tidak konsisten.
