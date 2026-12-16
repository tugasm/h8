# Perubahan Day-4 → Day-5: Persistence PostgreSQL

Tujuan sesi 5: data Policy disimpan di PostgreSQL lewat repository, sehingga **tidak hilang saat aplikasi di-restart**. Day-5 adalah salinan `day-4`, lalu ditambah lapisan database.

- `ms-day-4` → di-rename menjadi `ms-day-5` (nama folder, `module` di `go.mod`, dan semua import).
- `ms-notification` → **tidak berubah**, disalin apa adanya.
- Loan → **masih in-memory**. Skema tabelnya sudah disiapkan; repository PostgreSQL-nya di sesi 6.

---

## Ringkasan file

### File baru

| File | Fungsi |
|---|---|
| `config/infra/db.go` | `ProvideDB`: membuat connection pool (`pgxpool`) |
| `scripts/sql/001_create_policies.sql` (+ `_ROLLBACK`) | Tabel `policies` |
| `scripts/sql/002_create_loans.sql` (+ `_ROLLBACK`) | Tabel `loans` (disiapkan untuk sesi 6) |
| `scripts/sql/003_seed_policies.sql` (+ `_ROLLBACK`) | Data awal 2 policy |
| `docker-compose.yml` | PostgreSQL `postgres:16-alpine` untuk lokal |
| `README.md` | Cara menjalankan migration, aplikasi, dan verifikasi |
| `CHANGES.md` | Dokumen ini |

### File yang diubah (isi)

| File | Perubahan singkat |
|---|---|
| `go.mod` / `go.sum` | Tambah `github.com/jackc/pgx/v5` |
| `env/env.yml` | Tambah section `database` |
| `config/config.go` | Struct `Database` + method `Validate()` |
| `config/provider.go` | Panggil `cfg.Validate()`, gagal cepat bila salah |
| `cmd/app.go` | Buat pool DB, inject ke `PolicyRepo`, simpan di `App.DB` |
| `main.go` | Graceful shutdown + `defer app.DB.Close()` |
| `internal/repo/policy_repo.go` | **Ditulis ulang**: in-memory (map + mutex) → PostgreSQL (pgx) |
| `internal/models/policy.go` | Interface `PolicyRepository` dipindah ke sini (domain) |
| `internal/models/error.go` | Tambah `ErrDuplicatePolicyNo`, `ErrDBTimeout` |
| `internal/models/dto/policy.go` | `CashValue` jadi `int64`, tambah `UpdatePolicyRequest` |
| `internal/usecase/policy_usecase.go` | Pakai `models.PolicyRepository`, tambah `Get` & `Update` |
| `internal/handlers/policy_handler.go` | Pakai DTO + validasi, tambah `GetPolicy` & `UpdatePolicy` |
| `internal/error/error.go` | Mapping error baru (409, 504) + pesan error tidak bocor |
| `transport/http.go` | Route `GET` & `PUT /api/v1/policies/:id` |
| `utils/response.go` | Perbaikan bug tag `json:"metadata,omitempty"` |

### File yang hanya berubah import (`ms-day-4` → `ms-day-5`)

`config/logger/logger.go`, `internal/handlers/event_handler.go`, `internal/handlers/loan_handler.go`, `internal/middleware/*.go`, `internal/models/loan.go`, `internal/repo/loan_repo.go`, `internal/repo/broker/sse.go`, `internal/usecase/loan_usecase.go`.

---

## Penjelasan per bagian

### 1. Skema database: `scripts/sql/`

Keputusan desain yang diambil dengan sadar:

| Keputusan | Alasan |
|---|---|
| `id BIGSERIAL` untuk policy, `id UUID` untuk loan | Policy cukup nomor urut; loan ID dibuat di aplikasi (`uuid.NewString()`) dan aman dibagikan ke service lain |
| Uang sebagai `BIGINT` (rupiah penuh) | `FLOAT` punya error pembulatan, tidak boleh untuk uang |
| Waktu sebagai `TIMESTAMPTZ` | Menyimpan zona waktu, tidak ambigu antar server |
| Aturan bisnis sebagai constraint DB | Tetap terjaga walau data masuk bukan lewat aplikasi |

Constraint di tabel `policies`:

```sql
CONSTRAINT uq_policies_policy_no  UNIQUE (policy_no),
CONSTRAINT ck_policies_cash_value CHECK (cash_value > 0),
CONSTRAINT ck_policies_loan_limit CHECK (loan_limit >= 0 AND loan_limit <= cash_value)
```

Aturan file migration:
- **Aman dijalankan ulang**: `CREATE TABLE IF NOT EXISTS`, seed memakai `ON CONFLICT DO NOTHING`.
- Setiap file punya pasangan `_ROLLBACK.sql`.
- **Tidak diedit setelah di-push.** Perubahan skema berikutnya = file baru (`004_...sql`).

### 2. Konfigurasi: `config/config.go`, `config/provider.go`, `env/env.yml`

```yaml
database:
  host: localhost
  port: 5432
  user: postgres
  password: postgres
  name: h8_policy
  sslMode: disable
  maxConns: 10
  connMaxIdleTime: 5m
  connTimeout: 5s
```

- Dibaca oleh viper dari `env.yml`, dan **bisa ditimpa environment variable**: `database.maxConns` → `DATABASE_MAXCONNS`, `database.password` → `DATABASE_PASSWORD`, dst.
- `Validate()` mengecek host, port, user, name, `maxConns > 0`, `connTimeout > 0`. Bila gagal, aplikasi langsung keluar (`exit 1`) dengan pesan jelas, sebelum mencoba konek ke DB.

### 3. Connection pool: `config/infra/db.go`

```go
func ProvideDB(ctx context.Context, cfg config.Database) (*pgxpool.Pool, error)
```

Langkahnya:
1. Bangun DSN dengan `url.URL` → password dengan karakter khusus (`@`, `/`, `#`) ter-escape otomatis.
2. `pgxpool.ParseConfig(dsn)`.
3. Set `MaxConns` dan `MaxConnIdleTime` dari config.
4. `pgxpool.NewWithConfig` dengan context ber-timeout `ConnTimeout`.
5. `pool.Ping(ctx)` → `NewWithConfig` belum membuka koneksi, jadi `Ping` memastikan DB benar-benar terjangkau **sebelum HTTP server dibuka**.

Kenapa pool? Membuka koneksi TCP + autentikasi di setiap request itu mahal. Pool menjaga beberapa koneksi tetap terbuka dan meminjamkannya ke tiap query.

Kenapa `maxConns: 10`? PostgreSQL default menerima ~100 koneksi total. Tiga service × 50 koneksi sudah melebihi batas. 10 per service cukup untuk lab.

### 4. Lifecycle: `cmd/app.go`, `main.go`

- `ProvideDB` dipanggil **sekali** di `InitApp()` → satu pool per service.
- Pool disimpan di `App.DB` dan diinject ke `repo.NewPolicyRepo(db)`.
- `main.go` menambahkan **graceful shutdown**:
  1. Tangkap `SIGINT` / `SIGTERM` (`signal.NotifyContext`).
  2. `Router.Shutdown` → berhenti menerima request baru, menunggu request aktif selesai (maks 10 detik).
  3. `defer app.DB.Close()` → pool ditutup **paling akhir**, setelah semua handler selesai.

Tanpa graceful shutdown, proses mati di tengah request dan `defer` tidak pernah dijalankan, sehingga pool tidak pernah ditutup.

### 5. Repository PostgreSQL: `internal/repo/policy_repo.go`

Sebelum (day-4): `map[int64]models.Policy` + `sync.RWMutex`, data hilang saat restart.
Sesudah (day-5): query ke tabel `policies` memakai pgx.

| Method | SQL |
|---|---|
| `Create` | `INSERT ... RETURNING ...` |
| `List` | `SELECT ... ORDER BY id` |
| `GetByID` | `SELECT ... WHERE id = $1` |
| `Update` | `UPDATE ... WHERE id = $1 RETURNING ...` |

Prinsip:
- **Selalu parameter `$1, $2, ...`**, tidak pernah merangkai SQL dari string input → aman dari SQL injection.
- Setiap query diberi timeout `queryTimeout = 3s` lewat `context.WithTimeout`.
- `RETURNING` mengembalikan baris hasil (termasuk `id` dari `BIGSERIAL`) tanpa query kedua.

Interface `PolicyRepository` dipindah ke `internal/models/policy.go` (layer domain), sehingga usecase hanya bergantung pada interface, bukan pada pgx.

### 6. Translasi error: `translateErr` di `policy_repo.go`

Error pgx **tidak boleh keluar** dari repository. Layer di atasnya hanya mengenal error domain:

| Error dari pgx / Go | Diterjemahkan menjadi | HTTP |
|---|---|---|
| `pgx.ErrNoRows` | `models.ErrPolicyNotFound` | 404 |
| `*pgconn.PgError` kode `23505` (unique violation) | `models.ErrDuplicatePolicyNo` | 409 |
| `context.DeadlineExceeded` | `models.ErrDBTimeout` | 504 |
| Lainnya | error dibungkus teks (tanpa tipe pgx) | 500 |

Mapping HTTP ada di `internal/error/error.go`. Di sana juga diperbaiki: pesan yang dikirim ke client sekarang pesan error domain saja (`"policyNo sudah terdaftar"`), bukan rantai wrap internal (`"policy usecase: create: ..."`).

### 7. Usecase, handler, dan route

- `PolicyUsecase` menerima DTO, menghitung `loanLimit = 80% × cashValue` (fungsi `loanLimit`), dan membungkus error dengan `%w` agar `errors.Is` tetap bekerja.
- `PolicyHandler` sekarang memakai `dto.CreatePolicyRequest` / `dto.UpdatePolicyRequest` dengan tag `validate`, dan semua error lewat `utils.RespondError` sehingga status code sesuai mapping.
- Endpoint:

| Method | Path | Respons |
|---|---|---|
| `GET` | `/api/v1/policies` | 200 |
| `GET` | `/api/v1/policies/:id` | 200 / 404 |
| `POST` | `/api/v1/policies` | 201 / 400 / 409 |
| `PUT` | `/api/v1/policies/:id` | 200 / 400 / 404 |

### 8. Perbaikan kecil yang terbawa

- `utils/response.go`: tag `json:"metadata, omitempty"` (ada spasi) → `omitempty` tidak berlaku dan `go vet` gagal. Diperbaiki menjadi `json:"metadata,omitempty"`.
- `internal/models/policy.go`: json tag `HolderName` → `holderName` agar konsisten camelCase.

---

## Cara verifikasi

Lihat `README.md` untuk langkah lengkap. Singkatnya:

1. Jalankan migration `001` → `002` → `003` dengan `psql`.
2. `go run .`
3. `POST /api/v1/policies` → buat policy baru.
4. Restart aplikasi → `GET /api/v1/policies` → policy masih ada.
5. Cek langsung di DB: `SELECT * FROM policies;`

## Belum dikerjakan

- Swagger (`docs/`) belum di-regenerate → jalankan `swag init`.
- Repository Loan ke PostgreSQL → sesi 6 (transaksi & distributed workflow).
