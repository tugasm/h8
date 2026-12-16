package models

import (
	"context"
	"time"
)

type Policy struct {
	ID          int64     `json:"id"`
	PolicyNo    string    `json:"policyNo"`
	HolderName  string    `json:"holderName"`
	ProductName string    `json:"productName"`
	CashValue   int64     `json:"cashValue"`
	LoanLimit   int64     `json:"loanLimit"`
	CreatedAt   time.Time `json:"createdAt"`
	CreatedBy   string    `json:"createdBy"`
	UpdatedAt   time.Time `json:"updatedAt"`
	UpdatedBy   string    `json:"updatedBy"`
}

// PolicyRepository diimplementasikan di layer repo. Error yang dikembalikan hanya error domain
// (ErrPolicyNotFound, ErrDuplicatePolicyNo, ErrDBTimeout) atau error lain yang sudah dibungkus.
type PolicyRepository interface {
	Create(ctx context.Context, p Policy) (Policy, error)
	List(ctx context.Context) ([]Policy, error)
	GetByID(ctx context.Context, id int64) (Policy, error)
	GetByPolicyNo(ctx context.Context, policyNo string) (Policy, error)
	Update(ctx context.Context, p Policy) (Policy, error)
}
