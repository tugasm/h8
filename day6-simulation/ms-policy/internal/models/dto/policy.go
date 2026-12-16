package dto

type CreatePolicyRequest struct {
	PolicyNo    string `json:"policyNo" validate:"required,max=30"`
	HolderName  string `json:"holderName" validate:"required,max=100"`
	ProductName string `json:"productName" validate:"required,max=60"`
	CashValue   int64  `json:"cashValue" validate:"required,gt=0"`
}

type UpdatePolicyRequest struct {
	HolderName  string `json:"holderName" validate:"required,max=100"`
	ProductName string `json:"productName" validate:"required,max=60"`
	CashValue   int64  `json:"cashValue" validate:"required,gt=0"`
}
