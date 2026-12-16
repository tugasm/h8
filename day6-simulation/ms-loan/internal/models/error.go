package models

import "errors"

var (
	ErrPolicyNotFound           = errors.New("polis tidak ditemukan")
	ErrPolicyServiceUnavailable = errors.New("layanan polis sedang tidak tersedia")
	ErrLoanNotFound             = errors.New("pengajuan tidak ditemukan")
	ErrDuplicateIdempotencyKey  = errors.New("idempotency key sudah dipakai")
	ErrDBTimeout                = errors.New("database tidak merespons tepat waktu")
)
