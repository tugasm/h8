package sender

import (
	"context"
	"log/slog"
	"time"

	"ms-day-4/internal/domain"
)

const channelWhatsApp = "whatsapp-simulator"

// whatsAppSimulator : pura-pura memanggil gateway WhatsApp yang lambat (delay dari env).
// Karena Notification menerima event secara asynchronous, kelambatan ini tidak
// membuat petugas di loanapp ikut menunggu.
type whatsAppSimulator struct {
	delay time.Duration
}

func NewWhatsAppSimulator(delay time.Duration) domain.Sender {
	return whatsAppSimulator{delay: delay}
}

func (whatsAppSimulator) Channel() string { return channelWhatsApp }

func (s whatsAppSimulator) Send(ctx context.Context, to, message string) error {
	select {
	case <-time.After(s.delay):
	case <-ctx.Done():
		return ctx.Err()
	}
	slog.Info("konfirmasi terkirim", "channel", channelWhatsApp, "to", to, "message", message)
	return nil
}
