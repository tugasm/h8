package dto

type CreatePolicyRequest struct {
	PolicyNo    string `json:"policyNo"`
	HolderName  string `json:"holderName"`
	ProductName string `json:"productName"`
	CashValue   int    `json:"cashValue"`
}
