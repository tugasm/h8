package domain

import (
	"context"

	"ms-day-4/internal/dto"
	"ms-day-4/internal/entity"
)

type NotificationRepository interface {
	AlreadyProcessed(ctx context.Context, eventID string) (bool, error)
	Save(ctx context.Context, n entity.Notification) error
	FindAll(ctx context.Context) ([]entity.Notification, error)
}

// Sender : gateway pengiriman (WhatsApp/SMS). Implementasi lab : simulasi yang mencetak log.
type Sender interface {
	Channel() string
	Send(ctx context.Context, to, message string) error
}

type NotificationUsecase interface {
	SendLoanConfirmation(ctx context.Context, ev dto.LoanCreatedV1) error
	List(ctx context.Context) ([]dto.NotificationResponse, error)
}
