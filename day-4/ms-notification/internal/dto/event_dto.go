package dto

import "time"

const (
	LoanCreatedVersion = 1
)

// LoanCreatedV1 : SALINAN kontrak event milik Loan (pemilik kontrak).
// Sumber kebenaran : ../docs/events/loan-created.v1.md. Notification tidak meng-import kode loanapp.
type LoanCreatedV1 struct {
	EventID      string             `json:"eventId"`
	EventVersion int                `json:"eventVersion"`
	OccurredAt   time.Time          `json:"occurredAt"`
	LoanID       string             `json:"loanId"`
	PolicyNo     string             `json:"policyNo"`
	HolderName   string             `json:"holderName"`
	Principal    int64              `json:"principal"`
	TenorMonths  int                `json:"tenorMonths"`
	Installments []EventInstallment `json:"installments"`
}

type EventInstallment struct {
	InstallmentNo int    `json:"installmentNo"`
	DueDate       string `json:"dueDate"`
	Total         int64  `json:"total"`
}

// Valid : field minimum agar konfirmasi bisa dikirim tanpa memanggil service lain.
// Versi lain ditolak : consumer hanya memproses versi yang ia pahami.
func (e LoanCreatedV1) Valid() bool {
	return e.EventID != "" && e.EventVersion == LoanCreatedVersion &&
		e.LoanID != "" && e.HolderName != "" && len(e.Installments) > 0
}

type NotificationResponse struct {
	EventID    string `json:"eventId"`
	LoanID     string `json:"loanId"`
	PolicyNo   string `json:"policyNo"`
	HolderName string `json:"holderName"`
	Channel    string `json:"channel"`
	Message    string `json:"message"`
	SentAt     string `json:"sentAt"`
}
