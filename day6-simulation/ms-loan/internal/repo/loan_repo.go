package repo

import (
	"context"
	"errors"
	"fmt"
	"ms-loan/internal/models"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	queryTimeout             = 3 * time.Second
	pgCodeUniqueViolation    = "23505"
	constraintIdempotencyKey = "uq_loans_idempotency_key"
)

var errNotImplemented = errors.New("loan repo: belum diimplementasi")

type LoanRepo struct {
	db *pgxpool.Pool
}

func NewLoanRepo(db *pgxpool.Pool) *LoanRepo {
	return &LoanRepo{db: db}
}

// CreateWithInstallments : loan + angsuran disimpan atomik. Kalau satu INSERT gagal,
// semua batal; tidak ada loan tanpa angsuran, tidak ada angsuran tanpa loan.
func (r *LoanRepo) CreateWithInstallments(ctx context.Context, l models.Loan) error {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	// TODO (sesi 6):
	// 1. Begin      : tx, err := r.db.Begin(ctx)
	// 2. Rollback   : defer tx.Rollback(ctx)
	// 3. INSERT tbl_loans lewat tx (BUKAN r.db), error → translateErr(...)
	// 4. Loop l.Installments, INSERT tbl_loan_installments lewat tx
	// 5. Commit     : tx.Commit(ctx)
	_ = ctx
	return errNotImplemented
}

func (r *LoanRepo) GetByIdempotencyKey(ctx context.Context, key string) (models.Loan, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	var l models.Loan
	err := r.db.QueryRow(ctx, `SELECT id, idempotency_key, policy_no, holder_name, principal,
		tenor_months, disbursement_method, status, created_at
		FROM tbl_loans WHERE idempotency_key = $1`, key).
		Scan(&l.ID, &l.IdempotencyKey, &l.PolicyNumber, &l.HolderName, &l.Principal,
			&l.TenorMonths, &l.DisbursementMethod, &l.Status, &l.CreatedAt)
	if err != nil {
		return models.Loan{}, translateErr("loan repo: get by idempotency key", err)
	}

	rows, err := r.db.Query(ctx, `SELECT installment_no, due_date, principal
		FROM tbl_loan_installments WHERE loan_id = $1 ORDER BY installment_no`, l.ID)
	if err != nil {
		return models.Loan{}, translateErr("loan repo: list installments", err)
	}
	defer rows.Close()

	for rows.Next() {
		var in models.Installment
		if err := rows.Scan(&in.No, &in.DueDate, &in.Principal); err != nil {
			return models.Loan{}, translateErr("loan repo: scan installment", err)
		}
		l.Installments = append(l.Installments, in)
	}
	if err := rows.Err(); err != nil {
		return models.Loan{}, translateErr("loan repo: installments rows", err)
	}
	return l, nil
}

// translateErr memastikan error pgx tidak bocor keluar dari repository.
func translateErr(op string, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return models.ErrLoanNotFound
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%s: %w", op, models.ErrDBTimeout)
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgCodeUniqueViolation && pgErr.ConstraintName == constraintIdempotencyKey {
		return models.ErrDuplicateIdempotencyKey
	}
	return fmt.Errorf("%s: %w", op, err)
}
