package repo

import (
	"context"
	"ms-day-5/internal/models"
	"sync"
)

type loanRepository struct {
	mu    sync.RWMutex
	items map[string]models.Loan
	byKey map[string]string
}

func NewLoanRepository() models.LoanRepository {
	return &loanRepository{items: map[string]models.Loan{}, byKey: map[string]string{}}
}

func (r *loanRepository) Create(_ context.Context, l *models.Loan) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.items[l.ID] = *l

	if l.IdempotencyKey != "" {
		r.byKey[l.IdempotencyKey] = l.ID
	}
	return nil
}
