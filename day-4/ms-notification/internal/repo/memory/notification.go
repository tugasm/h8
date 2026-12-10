package memory

import (
	"context"
	"sync"

	"ms-day-4/internal/domain"
	"ms-day-4/internal/entity"
)

// notificationRepository : mu melindungi items dan processed.
type notificationRepository struct {
	mu        sync.RWMutex
	items     []entity.Notification
	processed map[string]struct{} // eventId yang sudah dikirim (idempotent consumer)
}

func NewNotificationRepository() domain.NotificationRepository {
	return &notificationRepository{processed: map[string]struct{}{}}
}

func (r *notificationRepository) AlreadyProcessed(_ context.Context, eventID string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.processed[eventID]
	return ok, nil
}

func (r *notificationRepository) Save(_ context.Context, n entity.Notification) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items = append(r.items, n)
	r.processed[n.EventID] = struct{}{}
	return nil
}

func (r *notificationRepository) FindAll(_ context.Context) ([]entity.Notification, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]entity.Notification(nil), r.items...), nil
}
