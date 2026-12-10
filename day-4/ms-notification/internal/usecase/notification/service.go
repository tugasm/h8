package notification

import (
	"context"
	"fmt"
	"time"

	"ms-day-4/internal/domain"
	"ms-day-4/internal/dto"
	"ms-day-4/internal/entity"

	"log/slog"
)

type Service struct {
	repo   domain.NotificationRepository
	sender domain.Sender
}

func NewService(repo domain.NotificationRepository, sender domain.Sender) *Service {
	return &Service{repo: repo, sender: sender}
}

// SendLoanConfirmation idempotent : event yang sama datang dua kali hanya menghasilkan satu konfirmasi.
func (s *Service) SendLoanConfirmation(ctx context.Context, ev dto.LoanCreatedV1) error {
	done, err := s.repo.AlreadyProcessed(ctx, ev.EventID)
	if err != nil {
		return fmt.Errorf("notification usecase: cek event: %w", err)
	}
	if done {
		slog.Info("event sudah diproses, dilewati", "event_id", ev.EventID)
		return nil
	}

	msg := confirmationMessage(ev)
	if err := s.sender.Send(ctx, ev.HolderName, msg); err != nil {
		return fmt.Errorf("notification usecase: kirim konfirmasi: %w", err)
	}
	return s.repo.Save(ctx, entity.Notification{
		EventID: ev.EventID, LoanID: ev.LoanID, PolicyNo: ev.PolicyNo, HolderName: ev.HolderName,
		Channel: s.sender.Channel(), Message: msg, SentAt: time.Now(),
	})
}

// confirmationMessage : semua isi berasal dari payload event, tanpa memanggil Loan/Policy.
func confirmationMessage(ev dto.LoanCreatedV1) string {
	first := ev.Installments[0]
	return fmt.Sprintf("Yth. %s, pinjaman polis %s sebesar Rp%d (%d bulan) disetujui. "+
		"Angsuran ke-%d Rp%d jatuh tempo %s.",
		ev.HolderName, ev.PolicyNo, ev.Principal, ev.TenorMonths,
		first.InstallmentNo, first.Total, first.DueDate)
}

func (s *Service) List(ctx context.Context) ([]dto.NotificationResponse, error) {
	items, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("notification usecase: list: %w", err)
	}
	out := make([]dto.NotificationResponse, 0, len(items))
	for _, n := range items {
		out = append(out, dto.NotificationResponse{
			EventID: n.EventID, LoanID: n.LoanID, PolicyNo: n.PolicyNo, HolderName: n.HolderName,
			Channel: n.Channel, Message: n.Message, SentAt: n.SentAt.Format(time.RFC3339),
		})
	}
	return out, nil
}
