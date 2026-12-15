package models

import (
	"context"
	"ms-day-5/internal/models/dto"
	"time"
)

type Loan struct {
	ID             string
	IdempotencyKey string
	PolicyNumber   string
	HolderName     string
	Status         string
	CreatedAt      time.Time
}

type LoanRepository interface {
	Create(ctx context.Context, l *Loan) error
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
