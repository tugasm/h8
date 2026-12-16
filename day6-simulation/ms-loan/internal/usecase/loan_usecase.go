package usecase

import (
	"context"
	"fmt"
	"ms-loan/internal/models"
	"ms-loan/internal/models/dto"
	"ms-loan/internal/shared"
	"time"

	"github.com/google/uuid"
)

const loanCreatedVersion = 1

type Service struct {
	loanRepo     models.LoanRepository
	policyClient models.PolicyClient
	publisher    models.EventPublisher
}

func NewService(loanRepo models.LoanRepository, policyClient models.PolicyClient, publisher models.EventPublisher) *Service {
	return &Service{loanRepo: loanRepo, policyClient: policyClient, publisher: publisher}
}

func (s *Service) Create(ctx context.Context, idempotencyKey string, req dto.CreateLoanRequest) (*dto.LoanResponse, error) {
	// TODO (sesi 6) langkah 1 — idempotency:
	// s.loanRepo.GetByIdempotencyKey(ctx, idempotencyKey)
	//   - err == nil                         → key sudah dipakai, return toLoanResponse(existing)
	//   - err bukan models.ErrLoanNotFound   → return error
	//   - models.ErrLoanNotFound             → lanjut buat pengajuan baru

	policy, err := s.policyClient.GetByPolicyNo(ctx, req.PolicyNo)
	if err != nil {
		return nil, fmt.Errorf("loan usecase: ambil polis: %w", err)
	}

	now := time.Now()
	l := models.Loan{
		ID:                 uuid.NewString(),
		IdempotencyKey:     idempotencyKey,
		PolicyNumber:       policy.PolicyNo,
		HolderName:         policy.HolderName,
		Principal:          req.Principal,
		TenorMonths:        req.TenorMonths,
		DisbursementMethod: req.DisbursementMethod,
		Status:             models.StatusApproved,
		CreatedAt:          now,
		Installments:       BuildSchedule(req.Principal, req.TenorMonths, now),
	}

	// TODO (sesi 6) langkah 2 — simpan dalam satu transaksi:
	// err = s.loanRepo.CreateWithInstallments(ctx, l)
	//   - errors.Is(err, models.ErrDuplicateIdempotencyKey) → request kembar kalah balapan,
	//     baca hasil pemenang via GetByIdempotencyKey lalu return
	//   - err lain → return error

	// Publish SETELAH commit dan di luar transaksi: kalau gagal, event hilang.
	// Masalah ini yang diselesaikan pola transactional outbox.
	if err := s.publisher.PublishLoanCreated(ctx, newLoanCreated(l)); err != nil {
		shared.Log(ctx).Error("publish LoanCreated failed", "err", err, "loan_id", l.ID)
	}
	return toLoanResponse(l), nil
}

func toLoanResponse(l models.Loan) *dto.LoanResponse {
	installments := make([]dto.InstallmentResponse, 0, len(l.Installments))
	for _, in := range l.Installments {
		installments = append(installments, dto.InstallmentResponse{
			InstallmentNo: in.No,
			DueDate:       in.DueDate.Format(dto.DueDateLayout),
			Principal:     in.Principal,
		})
	}
	return &dto.LoanResponse{
		ID:           l.ID,
		PolicyNumber: l.PolicyNumber,
		HolderName:   l.HolderName,
		Principal:    l.Principal,
		TenorMonths:  l.TenorMonths,
		Status:       l.Status,
		Installments: installments,
		CreatedAt:    l.CreatedAt.Format(time.RFC3339),
	}
}

func newLoanCreated(l models.Loan) dto.LoanCreated {
	return dto.LoanCreated{
		EventID:      uuid.NewString(),
		EventVersion: loanCreatedVersion,
		OccurredAt:   time.Now(),
		LoanID:       l.ID,
		PolicyNo:     l.PolicyNumber,
		HolderName:   l.HolderName,
		Principal:    l.Principal,
		TenorMonths:  l.TenorMonths,
	}
}
