package repo

import (
	"context"
	"errors"
	"fmt"
	"ms-policy/internal/models"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	queryTimeout        = 3 * time.Second
	pgCodeUniqueViolate = "23505"
	policyColumns       = `id, policy_no, holder_name, product_name, cash_value, loan_limit,
		created_at, created_by, updated_at, updated_by`
)

type PolicyRepo struct {
	db *pgxpool.Pool
}

func NewPolicyRepo(db *pgxpool.Pool) *PolicyRepo {
	return &PolicyRepo{db: db}
}

func (r *PolicyRepo) Create(ctx context.Context, p models.Policy) (models.Policy, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	const q = `INSERT INTO policies
		(policy_no, holder_name, product_name, cash_value, loan_limit, created_at, created_by, updated_at, updated_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING ` + policyColumns

	row := r.db.QueryRow(ctx, q,
		p.PolicyNo, p.HolderName, p.ProductName, p.CashValue, p.LoanLimit,
		p.CreatedAt, p.CreatedBy, p.UpdatedAt, p.UpdatedBy)
	out, err := scanPolicy(row)
	if err != nil {
		return models.Policy{}, translateErr("policy repo: create", err)
	}
	return out, nil
}

func (r *PolicyRepo) List(ctx context.Context) ([]models.Policy, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	rows, err := r.db.Query(ctx, `SELECT `+policyColumns+` FROM policies ORDER BY id`)
	if err != nil {
		return nil, translateErr("policy repo: list", err)
	}
	defer rows.Close()

	out := make([]models.Policy, 0)
	for rows.Next() {
		p, err := scanPolicy(rows)
		if err != nil {
			return nil, translateErr("policy repo: list scan", err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, translateErr("policy repo: list rows", err)
	}
	return out, nil
}

func (r *PolicyRepo) GetByID(ctx context.Context, id int64) (models.Policy, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	row := r.db.QueryRow(ctx, `SELECT `+policyColumns+` FROM policies WHERE id = $1`, id)
	p, err := scanPolicy(row)
	if err != nil {
		return models.Policy{}, translateErr("policy repo: get by id", err)
	}
	return p, nil
}

func (r *PolicyRepo) GetByPolicyNo(ctx context.Context, policyNo string) (models.Policy, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	row := r.db.QueryRow(ctx, `SELECT `+policyColumns+` FROM policies WHERE policy_no = $1`, policyNo)
	p, err := scanPolicy(row)
	if err != nil {
		return models.Policy{}, translateErr("policy repo: get by policy no", err)
	}
	return p, nil
}

func (r *PolicyRepo) Update(ctx context.Context, p models.Policy) (models.Policy, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	const q = `UPDATE policies
		SET holder_name = $2, product_name = $3, cash_value = $4, loan_limit = $5,
			updated_at = $6, updated_by = $7
		WHERE id = $1
		RETURNING ` + policyColumns

	row := r.db.QueryRow(ctx, q,
		p.ID, p.HolderName, p.ProductName, p.CashValue, p.LoanLimit, p.UpdatedAt, p.UpdatedBy)
	out, err := scanPolicy(row)
	if err != nil {
		return models.Policy{}, translateErr("policy repo: update", err)
	}
	return out, nil
}

func scanPolicy(row pgx.Row) (models.Policy, error) {
	var p models.Policy
	err := row.Scan(&p.ID, &p.PolicyNo, &p.HolderName, &p.ProductName, &p.CashValue, &p.LoanLimit,
		&p.CreatedAt, &p.CreatedBy, &p.UpdatedAt, &p.UpdatedBy)
	return p, err
}

// translateErr memastikan error pgx tidak bocor keluar dari repository.
func translateErr(op string, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return models.ErrPolicyNotFound
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%s: %w", op, models.ErrDBTimeout)
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgCodeUniqueViolate {
		return models.ErrDuplicatePolicyNo
	}
	return fmt.Errorf("%s: %s", op, err.Error())
}
