# ms-policy — Policy service (PostgreSQL)

## 1. Jalankan PostgreSQL
```bash
docker compose up -d          # postgres:16-alpine, db h8_policy
```

## 2. Migration & seed (aman dijalankan ulang)
```bash
export PGHOST=localhost PGUSER=postgres PGPASSWORD=postgres PGDATABASE=h8_policy
for f in 001_create_policies 003_seed_policies; do
  psql -v ON_ERROR_STOP=1 -f scripts/sql/$f.sql
done
```
Rollback: jalankan `*_ROLLBACK.sql` dengan urutan terbalik (003 → 001; 002 dipindah keluar karena tabel loans milik ms-loan).
File migration tidak diedit setelah di-push; perubahan skema = file baru.

## 3. Jalankan aplikasi
```bash
go run .
# override config via env, mis.: DATABASE_MAXCONNS=5 DATABASE_HOST=db go run .
```
Aplikasi berhenti di awal bila `Validate()` gagal atau `Ping` ke DB gagal.

## 4. Verifikasi persistence
```bash
curl -XPOST localhost:<port>/api/v1/policies -H 'Content-Type: application/json' \
  -d '{"policyNo":"POL-100","holderName":"Andi","productName":"Prima","cashValue":50000000}'
# restart aplikasi, lalu:
curl localhost:<port>/api/v1/policies
psql -c "SELECT id, policy_no, cash_value, loan_limit FROM policies ORDER BY id"
```

| Endpoint | Keterangan |
|---|---|
| `GET /api/v1/policies` | list |
| `GET /api/v1/policies/:id` | detail, 404 bila tidak ada |
| `POST /api/v1/policies` | create, 409 bila policyNo duplikat |
| `PUT /api/v1/policies/:id` | update, loanLimit dihitung ulang 80% cashValue |
| `GET /api/v1/policies/by-number/:policyNo` | detail berdasarkan nomor polis (dipakai ms-loan), 404 bila tidak ada |
