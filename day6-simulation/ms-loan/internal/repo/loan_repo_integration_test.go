//go:build integration

package repo_test

import (
	"context"
	"ms-loan/internal/models"
	"ms-loan/internal/repo"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testDB membuka koneksi ke database test (bukan database aplikasi).
// Contoh: TEST_DATABASE_URL=postgres://postgres:postgres@localhost:5432/h8_loan_test?sslmode=disable
func testDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL belum di-set")
	}
	db, err := pgxpool.New(context.Background(), url)
	require.NoError(t, err)
	t.Cleanup(db.Close)
	return db
}

func newLoan(installmentPrincipals ...int64) models.Loan {
	now := time.Now()
	l := models.Loan{
		ID:                 uuid.NewString(),
		IdempotencyKey:     uuid.NewString(),
		PolicyNumber:       "POL-001",
		HolderName:         "Budi Santoso",
		Principal:          3_000_000,
		TenorMonths:        len(installmentPrincipals),
		DisbursementMethod: "TRANSFER",
		Status:             models.StatusApproved,
		CreatedAt:          now,
	}
	for i, p := range installmentPrincipals {
		l.Installments = append(l.Installments, models.Installment{No: i + 1, DueDate: now.AddDate(0, i+1, 0), Principal: p})
	}
	return l
}

func countRows(t *testing.T, db *pgxpool.Pool, query, loanID string) int {
	t.Helper()
	var n int
	require.NoError(t, db.QueryRow(context.Background(), query, loanID).Scan(&n))
	return n
}

func TestCreateWithInstallments(t *testing.T) {
	db := testDB(t)
	r := repo.NewLoanRepo(db)

	tests := []struct {
		name             string
		loan             models.Loan
		wantErr          bool
		wantLoans        int
		wantInstallments int
	}{
		{
			name:             "sukses: loan + 3 angsuran tersimpan",
			loan:             newLoan(1_000_000, 1_000_000, 1_000_000),
			wantLoans:        1,
			wantInstallments: 3,
		},
		{
			// angsuran ke-2 principal = 0 melanggar CHECK → seluruh transaksi harus batal,
			// termasuk baris tbl_loans yang sudah ter-INSERT lebih dulu.
			name:             "gagal di angsuran ke-2: semua di-rollback",
			loan:             newLoan(1_000_000, 0, 2_000_000),
			wantErr:          true,
			wantLoans:        0,
			wantInstallments: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := r.CreateWithInstallments(context.Background(), tt.loan)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.wantLoans, countRows(t, db, `SELECT count(*) FROM tbl_loans WHERE id = $1`, tt.loan.ID))
			assert.Equal(t, tt.wantInstallments, countRows(t, db, `SELECT count(*) FROM tbl_loan_installments WHERE loan_id = $1`, tt.loan.ID))
		})
	}
}
