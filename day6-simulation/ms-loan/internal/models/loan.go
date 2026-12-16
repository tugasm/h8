package models

import (
	"context"
	"ms-loan/internal/models/dto"
	"time"
)

const StatusApproved = "APPROVED"

type Loan struct {
	ID                 string
	IdempotencyKey     string
	PolicyNumber       string
	HolderName         string
	Principal          int64
	TenorMonths        int
	DisbursementMethod string
	Status             string
	CreatedAt          time.Time
	Installments       []Installment
}

type Installment struct {
	No        int
	DueDate   time.Time
	Principal int64
}

// LoanRepository diimplementasikan di layer repo (PostgreSQL).
type LoanRepository interface {
	// CreateWithInstallments menyimpan loan + semua angsurannya dalam SATU transaksi.
	CreateWithInstallments(ctx context.Context, l Loan) error
	GetByIdempotencyKey(ctx context.Context, key string) (Loan, error)
}

type LoanUsecase interface {
	Create(ctx context.Context, idempotencyKey string, req dto.CreateLoanRequest) (*dto.LoanResponse, error)
}

type EventPublisher interface {
	PublishLoanCreated(ctx context.Context, ev dto.LoanCreated) error
}

type EventStream interface {
	Subscribe() (events <-chan []byte, cancel func())
}
