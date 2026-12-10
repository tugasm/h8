package usecase

import (
	"context"
	"errors"
	"fmt"
	"ms-day-4/internal/models"
	"time"
)

const loanLimitPercent = 80

var (
	ErrInvalidPolicy  = errors.New("policyNo & holderName wajib diisi, cashValue harus > 0")
	ErrPolicyNotFound = errors.New("policy Not Found")
)

type PolicyRepository interface {
	List(ctx context.Context) ([]models.Policy, error)
	Add(ctx context.Context, policy models.Policy) (models.Policy, error)
}
type PolicyUsecase struct {
	repo PolicyRepository
}

func NewPolicyUsecase(repo PolicyRepository) *PolicyUsecase {
	return &PolicyUsecase{repo: repo}
}

func (uc *PolicyUsecase) List(ctx context.Context) ([]models.Policy, error) {
	policies, err := uc.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("policy usecase list: %v", err)
	}

	res := make([]models.Policy, 0, len(policies))
	for _, p := range policies {
		res = append(res, models.Policy{
			ID:          p.ID,
			PolicyNo:    p.PolicyNo,
			HolderName:  p.HolderName,
			ProductName: p.ProductName,
			CashValue:   p.CashValue,
		})
	}
	return res, nil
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
