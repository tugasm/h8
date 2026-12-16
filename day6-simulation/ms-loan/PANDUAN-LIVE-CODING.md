# Panduan Live Coding Sesi 6: DB Transaction untuk Pengajuan Pinjaman

Hanya **3 file** yang diubah, semuanya di `ms-loan`:

| # | File | Fungsi | Perkiraan waktu |
|---|---|---|---|
| 1 | `internal/usecase/schedule.go` | `BuildSchedule` | 15 menit |
| 2 | `internal/repo/loan_repo.go` | `CreateWithInstallments` | 35 menit |
| 3 | `internal/usecase/loan_usecase.go` | `Create` (idempotency + simpan) | 30 menit |

Sisa waktu dipakai untuk setup (± 10 menit), demo psql (± 15 menit), dan penjelasan lintas service (± 15 menit).
Kunci jawaban: `day-6/ms-loan`.

---

## 0. Persiapan (sebelum kelas)

```bash
export PGHOST=localhost PGUSER=postgres PGPASSWORD=postgres
createdb h8_loan      && psql -d h8_loan      -f scripts/sql/001_create_loans.sql
createdb h8_loan_test && psql -d h8_loan_test -f scripts/sql/001_create_loans.sql
export TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5432/h8_loan_test?sslmode=disable"

# terminal 1
cd ../ms-policy && APPENVMODE_PORT=8081 go run .
# terminal 2
go run .
```

Bila database sudah ada (`createdb` gagal), cukup jalankan `psql -f` saja. Skemanya aman dijalankan ulang.

### Pembuka: invariant dulu, baru kode

Buka `scripts/sql/001_create_loans.sql` dan tunjukkan aturan yang dijaga database:

| Invariant | Dijaga oleh |
|---|---|
| Jumlah angsuran = tenor, total pokok angsuran = pokok pinjaman | `BuildSchedule` + **transaksi** (langkah 1 & 2) |
| Tidak ada angsuran tanpa pinjaman induk | `REFERENCES tbl_loans (id)` |
| Satu permintaan petugas = paling banyak satu pengajuan | `UNIQUE (idempotency_key)` (langkah 3) |
| Pokok angsuran > 0 | `CHECK (principal > 0)` → dipakai untuk membuktikan rollback |

---

## Langkah 1: `BuildSchedule`

**File:** `internal/usecase/schedule.go`

**Ganti** isi fungsi (hapus komentar TODO dan `return nil`) menjadi:

```go
func BuildSchedule(principal int64, tenorMonths int, start time.Time) []models.Installment {
	base := principal / int64(tenorMonths)
	out := make([]models.Installment, 0, tenorMonths)
	for i := 1; i <= tenorMonths; i++ {
		amount := base
		if i == tenorMonths {
			amount = principal - base*int64(tenorMonths-1)
		}
		out = append(out, models.Installment{
			No:        i,
			DueDate:   start.AddDate(0, i, 0),
			Principal: amount,
		})
	}
	return out
}
```

**Poin penjelasan:**
- Uang selalu `int64` (rupiah penuh), tidak pakai `float`.
- 5.000.000 / 12 = 416.666 sisa 8. Sisanya diserap angsuran terakhir: **416.674**.
- Kalau dibulatkan biasa, total angsuran bisa ≠ pokok → invariant 1 rusak.

**Verifikasi:**
```bash
go test ./internal/usecase/
```
Sebelum: `should have 12 item(s), but has 0`. Sesudah: `ok`.

---

## Langkah 2: `CreateWithInstallments` (inti sesi)

**File:** `internal/repo/loan_repo.go`

### 2a. Ganti isi fungsi

Hapus komentar TODO, `_ = ctx`, dan `return errNotImplemented`, lalu tulis:

```go
func (r *LoanRepo) CreateWithInstallments(ctx context.Context, l models.Loan) error {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	// 1. Begin: mulai transaksi
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("loan repo: begin: %w", err)
	}
	// 2. Rollback otomatis bila fungsi keluar sebelum Commit. Setelah Commit, Rollback tidak berefek.
	defer tx.Rollback(ctx)

	// 3. Semua query lewat tx, BUKAN r.db. Query lewat r.db berjalan di luar transaksi.
	_, err = tx.Exec(ctx, `INSERT INTO tbl_loans
		(id, idempotency_key, policy_no, holder_name, principal, tenor_months, disbursement_method, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		l.ID, l.IdempotencyKey, l.PolicyNumber, l.HolderName, l.Principal, l.TenorMonths,
		l.DisbursementMethod, l.Status, l.CreatedAt)
	if err != nil {
		return translateErr("loan repo: insert loan", err)
	}

	for _, in := range l.Installments {
		_, err = tx.Exec(ctx, `INSERT INTO tbl_loan_installments
			(loan_id, installment_no, due_date, principal) VALUES ($1, $2, $3, $4)`,
			l.ID, in.No, in.DueDate, in.Principal)
		if err != nil {
			return translateErr(fmt.Sprintf("loan repo: insert installment %d", in.No), err)
		}
	}

	// 4. Commit: baru di titik ini data terlihat oleh koneksi lain
	if err := tx.Commit(ctx); err != nil {
		return translateErr("loan repo: commit", err)
	}
	return nil
}
```

### 2b. Hapus variabel yang tidak dipakai lagi

Di bagian atas file, **hapus**:

```go
var errNotImplemented = errors.New("loan repo: belum diimplementasi")
```

(Import `errors` tetap dipakai oleh `translateErr`, jangan dihapus.)

**Poin penjelasan:**
- Pola 4 langkah: **Begin → defer Rollback → query lewat `tx` → Commit**.
- `defer tx.Rollback` aman: kalau sudah Commit, Rollback tidak berbuat apa-apa.
- **Jebakan utama:** `r.db.Exec(...)` di dalam transaksi **tidak error**, tapi query itu di luar transaksi dan tidak ikut di-rollback. Coba ganti satu `tx.Exec` jadi `r.db.Exec`, lalu jalankan test rollback. Test akan gagal.
- Transaksi dibuka di **repository**, bukan di usecase. Usecase tidak tahu soal pgx.
- (Opsional, sebut saja) `pgx.Batch` bisa mengirim 36 INSERT dalam satu round-trip.

**Verifikasi (bukti rollback):**
```bash
go test -tags integration -v ./internal/repo/
```
Test kedua sengaja memberi angsuran ke-2 `principal = 0` sehingga melanggar `CHECK`. Yang dicek: baris `tbl_loans` yang sudah ter-INSERT lebih dulu **ikut batal**.

**Demo psql dua sesi** (buka dua terminal `psql -d h8_loan`):

```sql
-- Sesi A
BEGIN;
INSERT INTO tbl_loans (id, idempotency_key, policy_no, holder_name, principal, tenor_months, disbursement_method, status)
VALUES (gen_random_uuid(), 'psql-demo', 'POL-001', 'Budi', 3000000, 3, 'CASH', 'APPROVED');

-- Sesi B → baris belum terlihat
SELECT * FROM tbl_loans WHERE idempotency_key = 'psql-demo';

-- Sesi A
ROLLBACK;   -- atau COMMIT; lalu cek lagi di sesi B
```

---

## Langkah 3: `Create` dengan idempotency

**File:** `internal/usecase/loan_usecase.go`

### 3a. Tambahkan import `errors`

```go
import (
	"context"
	"errors"
	"fmt"
	...
)
```

### 3b. Ganti TODO langkah 1 (di awal fungsi, sebelum ambil polis)

```go
	// 1. Key sudah pernah dipakai (mis. petugas klik "Ajukan" dua kali): kembalikan hasil lama.
	existing, err := s.loanRepo.GetByIdempotencyKey(ctx, idempotencyKey)
	if err == nil {
		return toLoanResponse(existing), nil
	}
	if !errors.Is(err, models.ErrLoanNotFound) {
		return nil, fmt.Errorf("loan usecase: cek idempotency key: %w", err)
	}
```

Baris ambil polis di bawahnya (`policy, err := ...`) **tidak perlu diubah**: `:=` tetap boleh karena `policy` variabel baru.

### 3c. Ganti TODO langkah 2 (setelah `l := models.Loan{...}`, sebelum publish)

```go
	// 2. Simpan loan + angsuran dalam satu transaksi.
	err = s.loanRepo.CreateWithInstallments(ctx, l)
	if errors.Is(err, models.ErrDuplicateIdempotencyKey) {
		// 3. Dua request kembar datang bersamaan: yang kalah kena UNIQUE, cukup baca hasil pemenang.
		winner, err := s.loanRepo.GetByIdempotencyKey(ctx, idempotencyKey)
		if err != nil {
			return nil, fmt.Errorf("loan usecase: baca hasil pemenang: %w", err)
		}
		return toLoanResponse(winner), nil
	}
	if err != nil {
		return nil, fmt.Errorf("loan usecase: simpan pengajuan: %w", err)
	}
```

**Poin penjelasan:**
- Skenario: respons 201 hilang karena jaringan putus → petugas klik "Ajukan" lagi → tanpa idempotency terjadi **dua pinjaman**.
- `Idempotency-Key` dibuat client **per niat pengajuan**, bukan per request (pola Stripe, Midtrans).
- Cek di langkah 1 saja **tidak cukup** untuk request bersamaan: dua request bisa sama-sama lolos cek. Penjaga terakhirnya adalah `UNIQUE` di DB (error `23505`, sudah diterjemahkan `translateErr` menjadi `ErrDuplicateIdempotencyKey`).
- Publish event terjadi **setelah commit dan di luar transaksi**. Kalau publish gagal, event hilang. Ini jembatan ke materi **transactional outbox**.

**Verifikasi:**
```bash
B='{"policyNo":"POL-001","principal":5000000,"tenorMonths":12,"disbursementMethod":"TRANSFER"}'

# kirim 2x key sama → id sama
curl -XPOST localhost:8082/api/v1/loans -H 'Content-Type: application/json' -H 'Idempotency-Key: demo-1' -d "$B"
curl -XPOST localhost:8082/api/v1/loans -H 'Content-Type: application/json' -H 'Idempotency-Key: demo-1' -d "$B"

# 5 request bersamaan → semua id sama
for i in 1 2 3 4 5; do
  curl -s -XPOST localhost:8082/api/v1/loans -H 'Content-Type: application/json' -H 'Idempotency-Key: demo-2' -d "$B" &
done; wait

# tanpa header → 400
curl -XPOST localhost:8082/api/v1/loans -H 'Content-Type: application/json' -d "$B"
```

Cek di DB: satu key = satu pinjaman, angsuran = tenor, total = pokok.
```sql
SELECT l.idempotency_key, l.principal, count(*) AS angsuran, sum(i.principal) AS total
FROM tbl_loans l JOIN tbl_loan_installments i ON i.loan_id = l.id
GROUP BY 1, 2;
```

---

## Penutup: kenapa tidak cukup dengan transaksi (cukup dijelaskan, tanpa kode)

- **ACID berhenti di batas satu database.** `h8_loan` dan `h8_policy` terpisah, jadi satu `BEGIN` tidak bisa mencakup keduanya.
- **Potong plafon harus atomik**, bukan SELECT lalu cek lalu UPDATE:
  ```sql
  UPDATE policies SET loan_limit = loan_limit - $1
  WHERE policy_no = $2 AND loan_limit >= $1;   -- cek RowsAffected() == 1
  ```
  Demo di psql: dua sesi menjalankan UPDATE ini untuk plafon terakhir, tepat satu yang berhasil.
- **Synchronous (Loan → Policy):** reserve dulu, simpan loan, dan kalau simpan gagal panggil release (kompensasi). Lihat pola Saga.
- **Asynchronous (Loan → Notification):** transactional outbox. Event ditulis ke `tbl_outbox` di transaksi yang sama, lalu dikirim oleh relay.
- 2PC cukup disebut: butuh koordinator, mengunci resource, dan jarang dipakai di microservices.

## Checklist akhir

- [ ] `go test ./internal/usecase/` lulus
- [ ] `go test -tags integration ./internal/repo/` lulus (rollback terbukti)
- [ ] Dua request dengan key sama menghasilkan satu pengajuan, termasuk saat bersamaan
- [ ] Jumlah angsuran = tenor, total pokok = pinjaman
- [ ] Semua query di dalam transaksi memakai `tx`, bukan `r.db`
