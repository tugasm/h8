package models

import "context"

// Policy : hanya field polis yang dibutuhkan loan; sumber datanya ms-policy.
type Policy struct {
	PolicyNo   string
	HolderName string
}

// PolicyClient diimplementasikan di external/policy (HTTP ke ms-policy).
// Error yang dikembalikan: ErrPolicyNotFound, ErrPolicyServiceUnavailable, atau error lain yang sudah dibungkus.
type PolicyClient interface {
	GetByPolicyNo(ctx context.Context, policyNo string) (Policy, error)
}
