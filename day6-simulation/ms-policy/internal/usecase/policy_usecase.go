package usecase

import (
	"context"
	"fmt"
	"ms-policy/internal/models"
	"ms-policy/internal/models/dto"
	"time"
)

const (
	loanLimitPercent = 80
	defaultActor     = "admin"
)

type PolicyUsecase struct {
	repo models.PolicyRepository
}

func NewPolicyUsecase(repo models.PolicyRepository) *PolicyUsecase {
	return &PolicyUsecase{repo: repo}
}

func (uc *PolicyUsecase) List(ctx context.Context) ([]models.Policy, error) {
	policies, err := uc.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("policy usecase: list: %w", err)
	}
	return policies, nil
}

func (uc *PolicyUsecase) Get(ctx context.Context, id int64) (models.Policy, error) {
	p, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return models.Policy{}, fmt.Errorf("policy usecase: get: %w", err)
	}
	return p, nil
}

func (uc *PolicyUsecase) GetByPolicyNo(ctx context.Context, policyNo string) (models.Policy, error) {
	p, err := uc.repo.GetByPolicyNo(ctx, policyNo)
	if err != nil {
		return models.Policy{}, fmt.Errorf("policy usecase: get by policy no: %w", err)
	}
	return p, nil
}

func (uc *PolicyUsecase) Create(ctx context.Context, req dto.CreatePolicyRequest) (models.Policy, error) {
	if req.PolicyNo == "" || req.HolderName == "" || req.CashValue <= 0 {
		return models.Policy{}, models.ErrInvalidPolicy
	}
	now := time.Now()
	p, err := uc.repo.Create(ctx, models.Policy{
		PolicyNo:    req.PolicyNo,
		HolderName:  req.HolderName,
		ProductName: req.ProductName,
		CashValue:   req.CashValue,
		LoanLimit:   loanLimit(req.CashValue),
		CreatedAt:   now,
		CreatedBy:   defaultActor,
		UpdatedAt:   now,
		UpdatedBy:   defaultActor,
	})
	if err != nil {
		return models.Policy{}, fmt.Errorf("policy usecase: create: %w", err)
	}
	return p, nil
}

func (uc *PolicyUsecase) Update(ctx context.Context, id int64, req dto.UpdatePolicyRequest) (models.Policy, error) {
	if req.HolderName == "" || req.CashValue <= 0 {
		return models.Policy{}, models.ErrInvalidPolicy
	}
	p, err := uc.repo.Update(ctx, models.Policy{
		ID:          id,
		HolderName:  req.HolderName,
		ProductName: req.ProductName,
		CashValue:   req.CashValue,
		LoanLimit:   loanLimit(req.CashValue),
		UpdatedAt:   time.Now(),
		UpdatedBy:   defaultActor,
	})
	if err != nil {
		return models.Policy{}, fmt.Errorf("policy usecase: update: %w", err)
	}
	return p, nil
}

func loanLimit(cashValue int64) int64 {
	return cashValue * loanLimitPercent / 100
}
