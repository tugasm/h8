package models

import "errors"

var (
	ErrInvalidPolicy  = errors.New("policyNo & holderName wajib diisi, cashValue harus > 0")
	ErrPolicyNotFound = errors.New("policy Not Found")
)
