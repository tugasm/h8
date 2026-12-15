package broker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"ms-day-4/internal/models/dto"
	"sync"
)

const subscriberBufSize = 16

type SSEBroker struct {
	mu   sync.Mutex // melindungi subs
	subs map[chan []byte]struct{}
}

func NewSSEBroker() *SSEBroker {
	return &SSEBroker{subs: map[chan []byte]struct{}{}}
}
func (b *SSEBroker) PublishLoanCreated(_ context.Context, ev dto.LoanCreated) error {
	data, err := json.Marshal(ev)
	if err != nil {
		return fmt.Errorf("broker: marshal LoanCreated: %w", err)
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	for ch := range b.subs {
		select {
		case ch <- data:
		default: // buffer subscriber penuh : event dilewati agar POST /loans tidak ikut menunggu
			slog.Warn("sse subscriber terlalu lambat, event dilewati", "event_id", ev.EventID)
		}
	}
	slog.Info("event diterbitkan", "event_id", ev.EventID, "subscribers", len(b.subs))
	return nil
}

// Subscribe mendaftarkan satu subscriber. Panggil cancel saat koneksi selesai.
func (b *SSEBroker) Subscribe() (<-chan []byte, func()) {
	ch := make(chan []byte, subscriberBufSize)

	b.mu.Lock()
	defer b.mu.Unlock()
	b.subs[ch] = struct{}{}

	cancel := func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		delete(b.subs, ch)
	}
	return ch, cancel
}
