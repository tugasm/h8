package dto

import "time"

const DueDateLayout = "2006-01-02"

type CreateLoanRequest struct {
	PolicyNo           string `json:"policyNo" validate:"required"`
	Principal          int64  `json:"principal" validate:"required,gte=1000000"`
	TenorMonths        int    `json:"tenorMonths" validate:"required,gte=3,lte=36"`
	DisbursementMethod string `json:"disbursementMethod" validate:"required,oneof=TRANSFER CASH"`
}

type InstallmentResponse struct {
	InstallmentNo int    `json:"installmentNo"`
	DueDate       string `json:"dueDate"`
	Principal     int64  `json:"principal"`
}

type LoanResponse struct {
	ID           string                `json:"id"`
	PolicyNumber string                `json:"policyNo"`
	HolderName   string                `json:"holderName"`
	Principal    int64                 `json:"principal"`
	TenorMonths  int                   `json:"tenorMonths"`
	Status       string                `json:"status"`
	Installments []InstallmentResponse `json:"installments"`
	CreatedAt    string                `json:"createdAt"`
}

type LoanCreated struct {
	EventID      string    `json:"eventId"`
	EventVersion int       `json:"eventVersion"`
	OccurredAt   time.Time `json:"occurredAt"`
	LoanID       string    `json:"loanId"`
	PolicyNo     string    `json:"policyNo"`
	HolderName   string    `json:"holderName"`
	Principal    int64     `json:"principal"`
	TenorMonths  int       `json:"tenorMonths"`
}
