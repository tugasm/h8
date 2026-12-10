package dto

type CreatePolicyRequest struct {
	PolicyNo    string `json:"policyNo" validate:"required"`
	HolderName  string `json:"holderName" validate:"required"`
	ProductName string `json:"productName" validate:"required,max=60"`
	CashValue   int    `json:"cashValue" validate:"required,gt=0"`
}
