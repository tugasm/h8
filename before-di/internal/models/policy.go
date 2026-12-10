package models

import "time"

type Policy struct {
	ID          int64     `json:"id"`
	PolicyNo    string    `json:"policyNo"`
	HolderName  string    `json:"HolderName"`
	ProductName string    `json:"productName"`
	CashValue   int64     `json:"cashValue"`
	LoanLimit   int64     `json:"loanLimit"`
	CreatedAt   time.Time `json:"createdAt"`
	CreatedBy   string    `json:"createdBy"`
	UpdatedAt   time.Time `json:"updatedAt"`
	UpdatedBy   string    `json:"updatedBy"`
}
