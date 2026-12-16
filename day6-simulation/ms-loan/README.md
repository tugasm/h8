# ms-loan — Sesi 6: Database Transaction untuk Pengajuan Pinjaman

> **Versi simulasi (skeleton).** Fungsi inti transaksi dikosongkan untuk live coding.
> Kunci jawaban ada di `../../day-6/ms-loan`.
>
> | TODO | File |
> |---|---|
> | `BuildSchedule` | `internal/usecase/schedule.go` |
> | `CreateWithInstallments` (Begin → tx → Rollback → Commit) | `internal/repo/loan_repo.go` |
> | Langkah idempotency + simpan di `Create` | `internal/usecase/loan_usecase.go` |
>
> Sudah siap pakai: skema SQL, `GetByIdempotencyKey`, `translateErr`, DTO + validasi, handler (cek header),
> policy client, `toLoanResponse`, `newLoanCreated`, wiring DB, dan test.
> Test sengaja **gagal** sampai TODO selesai, jadi bisa dipakai sebagai target saat ngoding.

## Setup
```bash
export PGHOST=localhost PGUSER=postgres PGPASSWORD=postgres
createdb h8_loan && psql -d h8_loan -f scripts/sql/001_create_loans.sql
createdb h8_loan_test && psql -d h8_loan_test -f scripts/sql/001_create_loans.sql

cd ../ms-policy && APPENVMODE_PORT=8081 go run .   # terminal 1
cd ../ms-loan && go run .                         # terminal 2 (port 8082)
```

## Urutan demo ngoding (± 2 jam)

| # | File | Poin yang dijelaskan |
|---|---|---|
| 1 | `scripts/sql/001_create_loans.sql` | Invariant dijaga DB: `UNIQUE(idempotency_key)`, FK angsuran → loan, `CHECK principal > 0` |
| 2 | `internal/usecase/schedule.go` | `BuildSchedule`: sisa pembulatan diserap angsuran terakhir → total angsuran = pokok |
| 3 | `internal/repo/loan_repo.go` → `CreateWithInstallments` | **Begin → defer Rollback → query lewat `tx` → Commit** |
| 4 | `internal/repo/loan_repo_integration_test.go` | Bukti rollback: angsuran ke-2 principal 0 → `tbl_loans` ikut batal |
| 5 | `internal/usecase/loan_usecase.go` | Idempotency: cek key → simpan → kalau kalah balapan (23505) baca hasil pemenang |
| 6 | `internal/handlers/loan_handler.go` | Header `Idempotency-Key` kosong → 400 |

Jebakan yang perlu ditekankan: memakai `r.db.Exec` di dalam transaksi **tidak error**, tapi query itu berjalan di luar transaksi dan tidak ikut di-rollback.

## Verifikasi

```bash
# unit test BuildSchedule
go test ./internal/usecase/

# bukti rollback
TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5432/h8_loan_test?sslmode=disable" \
  go test -tags integration -v ./internal/repo/

# idempotency: jalankan 2x → id sama, hanya 1 baris di DB
curl -XPOST localhost:8082/api/v1/loans -H 'Content-Type: application/json' -H 'Idempotency-Key: demo-1' \
  -d '{"policyNo":"POL-001","principal":5000000,"tenorMonths":12,"disbursementMethod":"TRANSFER"}'

# jumlah angsuran = tenor, total = pokok
psql -d h8_loan -c "SELECT l.idempotency_key, l.principal, count(*) AS angsuran, sum(i.principal) AS total
  FROM tbl_loans l JOIN tbl_loan_installments i ON i.loan_id = l.id GROUP BY 1, 2"
```

Demo manual di psql (dua sesi): sesi A `BEGIN; INSERT INTO tbl_loans ...;` tanpa `COMMIT`, lalu sesi B `SELECT * FROM tbl_loans` → baris belum terlihat. Sesi A `ROLLBACK;` → baris hilang.

## Sengaja tidak dibuat (cukup dijelaskan)
- Potong plafon atomik di Policy (`UPDATE ... SET loan_limit = loan_limit - $1 WHERE loan_limit >= $1`).
- Kompensasi (release plafon) dan transactional outbox. Lihat komentar publish event di `loan_usecase.go`.
