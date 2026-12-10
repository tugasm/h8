package repo

import (
	"context"
	"errors"
	"ms-day-4/internal/models"
	"sort"
	"sync"
	"time"
)

//mutex

type PolicyRepo struct {
	mu     sync.RWMutex
	nextID int64
	items  map[int64]models.Policy
}

func NewPolicyRepo() *PolicyRepo {
	return &PolicyRepo{
		items: map[int64]models.Policy{
			1: {ID: 1, PolicyNo: "POL-001", HolderName: "HOLDER-NAME", ProductName: "PRODUCT-NAME", CashValue: 25000000, LoanLimit: 20000000, CreatedAt: time.Now()},
			2: {ID: 1, PolicyNo: "POL-002", HolderName: "HOLDER-NAME", ProductName: "PRODUCT-NAME", CashValue: 25000000, LoanLimit: 20000000, CreatedAt: time.Now()},
		},
	}
}

func (r *PolicyRepo) Add(_ context.Context, policy models.Policy) (models.Policy, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, i := range r.items {
		if i.PolicyNo == policy.PolicyNo {
			return models.Policy{}, errors.New("policy already exists")
		}
	}
	policy.ID = r.nextID
	r.items[policy.ID] = policy
	r.nextID++
	return policy, nil
}

func (r *PolicyRepo) List(_ context.Context) ([]models.Policy, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	resp := make([]models.Policy, 0, len(r.items))
	for _, i := range r.items {
		resp = append(resp, i)
	}
	sort.Slice(resp, func(i, j int) bool {
		return resp[i].ID < resp[j].ID
	})
	return resp, nil
}
