package dto

const (
	LoanCreatedVersion = 1
)

// LoanCreatedV1 : SALINAN kontrak event milik Loan (pemilik kontrak).
// Sumber kebenaran : ../docs/events/loan-created.v1.md. Notification tidak meng-import kode loanapp.
type LoanCreatedV1 struct {
	EventID      string `json:"eventId"`
	EventVersion int    `json:"eventVersion"`
	LoanID       string `json:"loanId"`
	PolicyNo     string `json:"policyNo"`
	HolderName   string `json:"holderName"`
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
