# Perubahan Day-5 → Day-6: Pisah ms-policy & ms-loan

`ms-day-5` dipecah menjadi dua microservice. `ms-notification` tidak berubah.

| Service | Port | Isi |
|---|---|---|
| `ms-policy` | 8081 | CRUD polis + PostgreSQL (`h8_policy`) + Swagger |
| `ms-loan` | 8082 | Pengajuan pinjaman + PostgreSQL (`h8_loan`) + SSE `/api/v1/events/loans` |
| `ms-notification` | — | Tetap berlangganan SSE ke `localhost:8082` (sekarang ms-loan) |

## ms-policy

- Folder `ms-day-5` → `ms-policy`, `module ms-policy`, semua import diganti.
- Semua kode loan, SSE broker, dan `scripts/sql/002_create_loans*.sql` dikeluarkan (tabel `loans` milik ms-loan; FK lintas service tidak boleh).
- Endpoint baru `GET /api/v1/policies/by-number/:policyNo` (repo `GetByPolicyNo` → usecase → handler), dipakai ms-loan. Swagger sudah di-regenerate.
- **Perlu diubah manual** di `ms-policy/env/env.yml`: `appEnvMode.port` → `8081` (atau jalankan dengan `APPENVMODE_PORT=8081`), dan `serviceName` → `ms-policy`.

## ms-loan

| File | Fungsi |
|---|---|
| `external/policy/client.go` | HTTP client ke ms-policy; meneruskan `X-Request-ID`; 404 → `ErrPolicyNotFound`, gagal koneksi/non-200 → `ErrPolicyServiceUnavailable` |
| `internal/models/policy.go` | `Policy` (policyNo, holderName) + interface `PolicyClient` |
| `internal/models/error.go`, `internal/error/error.go` | Mapping: polis tidak ada → 422, ms-policy down → 502 |
| `internal/usecase/loan_usecase.go` | Ambil polis dari ms-policy; `policyNo`/`holderName` di loan & event `LoanCreated` tidak lagi di-mock |
| `config/*`, `env/env.yml` | Section `policyService` (`baseUrl`, `timeout`) dan `database` (`h8_loan`) |
| `cmd/app.go`, `main.go`, `transport/http.go` | Wiring pool DB + graceful shutdown, tanpa Swagger |

## Sesi 6: Database transaction (ms-loan)

Detail dan urutan demo ada di `ms-loan/README.md`.

- Loan pindah dari in-memory ke PostgreSQL (`h8_loan`): `tbl_loans` + `tbl_loan_installments`.
- `LoanRepo.CreateWithInstallments` menyimpan loan + angsuran dalam satu transaksi.
- `BuildSchedule` membuat jadwal angsuran.
- Idempotency memakai `UNIQUE(idempotency_key)` di `tbl_loans`. Untuk demo, ini cukup tanpa tabel terpisah.
- Route `POST /api/v1/loan` → `POST /api/v1/loans` (201). Header `Idempotency-Key` wajib.
- Request diubah: `tenorMonts` → `tenorMonths`. Validasi: pokok ≥ 1.000.000, tenor 3–36, metode `TRANSFER`/`CASH`.
- Test: unit test `BuildSchedule` dan integration test rollback (`-tags integration`).

## Cara menjalankan

```bash
cd ms-policy && docker compose up -d && APPENVMODE_PORT=8081 go run .
cd ms-loan && go run .
cd ms-notification && go run .

curl -XPOST localhost:8082/api/v1/loans -H 'Content-Type: application/json' -H 'Idempotency-Key: k1' \
  -d '{"policyNo":"POL-001","principal":1000000,"tenorMonths":12,"disbursementMethod":"TRANSFER"}'
```

## Belum dikerjakan

- Validasi `principal` ≤ `loanLimit` polis.
- Kompensasi dan transactional outbox.
