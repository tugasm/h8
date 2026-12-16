package entity

import "time"

// Notification : riwayat pengiriman konfirmasi, satu baris per event (eventId unik).
type Notification struct {
	EventID    string
	LoanID     string
	PolicyNo   string
	HolderName string
	Channel    string
	Message    string
	SentAt     time.Time
}
