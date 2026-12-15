package repo

import (
	"context"
	"errors"
	"fmt"
	"ms-day-5/internal/models"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	queryTimeout    = 3 * time.Second
	policyColumns   = `id, policy_no, holder_name, product_name, cash_value, loan_limit, created_at, created_by, updated_at, updated_by`
	pgCodeDuplicate = "23505"
)

type PolicyRepo struct {
	db *pgxpool.Pool
}

func NewPolicyRepo(db *pgxpool.Pool) *PolicyRepo {
	return &PolicyRepo{db: db}
}

func (r *PolicyRepo) Add(ctx context.Context, p models.Policy) (models.Policy, error) {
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
		return models.Policy{}, mapErrorData("data policy repo: create", err)
	}
	return out, nil

}

func scanPolicy(row pgx.Row) (models.Policy, error) {
	var p models.Policy
	err := row.Scan(&p.ID, &p.PolicyNo, &p.HolderName, &p.ProductName, &p.CashValue,
		&p.LoanLimit, &p.CreatedAt, &p.CreatedBy, &p.UpdatedAt, &p.UpdatedBy)
	return p, err
}

func (r *PolicyRepo) List(ctx context.Context) ([]models.Policy, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	rows, err := r.db.Query(ctx, `SELECT `+policyColumns+` FROM policies ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("data policy repo: list: %w", err)
	}

	defer rows.Close()
	output := make([]models.Policy, 0)
	for rows.Next() {
		p, err := scanPolicy(rows)
		if err != nil {
			return nil, fmt.Errorf("data policy repo: list scan: %w", err)
		}
		output = append(output, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("data policy repo: list row: %w", err)
	}
	return output, nil
}

var (
	ErrPolicyNotFound = errors.New("Policy Not Found")
	ErrInvalidPolicy  = errors.New("")
)

func mapErrorData(req string, err error) error {

	if errors.Is(err, pgx.ErrNoRows) {
		return models.ErrPolicyNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgCodeDuplicate {
		return models.ErrDuplicatePolicyNo
	}

	return fmt.Errorf("%s : %s", req, err.Error())
}
