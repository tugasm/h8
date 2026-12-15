package usecase

import (
	"context"
	"fmt"
	"ms-day-4/internal/models"
	"ms-day-4/internal/models/dto"
	"ms-day-4/internal/shared"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	loanRepo  models.LoanRepository
	publisher models.EventPublisher
}

func NewService(loanRepo models.LoanRepository, publisher models.EventPublisher) *Service {
	return &Service{loanRepo: loanRepo, publisher: publisher}
}

func toLoanResponse(l models.Loan) *dto.LoanResponse {

	return &dto.LoanResponse{
		ID: l.ID, HolderName: l.HolderName, Status: l.Status,
		CreatedAt: l.CreatedAt.Format(time.RFC3339),
	}
}

func (s *Service) Create(ctx context.Context, idempotencyKey string, req dto.CreateLoanRequest) (*dto.LoanResponse, error) {

	now := time.Now()
	l := models.Loan{
		ID:             uuid.NewString(),
		IdempotencyKey: idempotencyKey,
		PolicyNumber:   "mock-01",
		HolderName:     "Teguh",
		Status:         "APPROVED",
		CreatedAt:      now,
	}

	if err := s.loanRepo.Create(ctx, &l); err != nil {
		return nil, fmt.Errorf("loan usecase : gagal simpan pengajuan: %w", err)
	}

	if err := s.publisher.PublishLoanCreated(ctx, newLoanCreated(l)); err != nil {
		shared.Log(ctx).Error("publish LoanCreated failed", "err", err, "loan_id", l.ID)
	}
	return toLoanResponse(l), nil
}
func newLoanCreated(l models.Loan) dto.LoanCreated {

	return dto.LoanCreated{
		EventID:      uuid.NewString(),
		EventVersion: 1,
		LoanID:       l.ID,
		PolicyNo:     "POL-000001",
		HolderName:   "Tegar",
	}
}
