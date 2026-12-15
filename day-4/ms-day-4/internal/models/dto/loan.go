package dto

import "time"

const (
	EventDueDateLayout = "2006-01-02"
)

type CreateLoanRequest struct {
	PolicyNo           string `json:"policyNo" validate:"required"`
	Principal          int64  `json:"principal" validate:"required"`
	TenorMonths        int    `json:"tenorMonts" validate:"required"`
	DisbursementMethod string `json:"disbursementMethod" validate:"required"`
}

type InstallmentResponse struct {
	InstallmentNo int    `json:"installmentNo"`
	DueDate       string `json:"dueDate"`
	Princial      int64  `json:"principal"`
	Interest      int64  `json:"interest"`
	Total         int64  `json:"total"`
}

type LoanResponse struct {
	ID           string                `json:"id"`
	PolicyNumber string                `json:"policyNo"`
	HolderName   string                `json:"holderName"`
	Status       string                `json:"status"`
	Installments []InstallmentResponse `json:"installments"`
	CreatedAt    string                `json:"createdAt"`
}

type LoanCreated struct {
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
