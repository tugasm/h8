package usecase

import (
	"context"
	"errors"
	"ms-sentosa-loanapp/internal/models"
	"ms-sentosa-loanapp/internal/repo"
	"time"
)

const loanLimitPercent = 80

var (
	ErrInvalidPolicy  = errors.New("policyNo & holderName wajib diisi, cashValue harus > 0")
	ErrPolicyNotFound = errors.New("policy Not Found")
)

type PolicyUsecase struct {
	repo *repo.PolicyRepo
}

func NewPolicyUsecase() *PolicyUsecase {
	return &PolicyUsecase{
		repo: repo.NewPolicyRepo(),
	}
}

func (uc *PolicyUsecase) List(ctx context.Context) []models.Policy {
	return uc.repo.List(ctx)
}

func (uc *PolicyUsecase) Create(ctx context.Context, req models.Policy) (models.Policy, error) {
	if req.PolicyNo == "" || req.HolderName == "" || req.CashValue <= 0 {
		return models.Policy{}, ErrInvalidPolicy
	}
	return uc.repo.Add(ctx, models.Policy{
		PolicyNo:    req.PolicyNo,
		HolderName:  req.HolderName,
		CashValue:   req.CashValue,
		ProductName: req.ProductName,
		LoanLimit:   req.CashValue * loanLimitPercent / 100,
		CreatedAt:   time.Now(),
		CreatedBy:   "admin",
		UpdatedAt:   time.Now(),
		UpdatedBy:   "admin",
	})
}
