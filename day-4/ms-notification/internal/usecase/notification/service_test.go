package notification_test

import (
	"context"
	"errors"
	"testing"

	"ms-day-4/internal/dto"
	"ms-day-4/internal/repo/memory"
	"ms-day-4/internal/usecase/notification"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeSender struct {
	sent []string
	err  error
}

func (f *fakeSender) Channel() string { return "fake" }

func (f *fakeSender) Send(_ context.Context, _, message string) error {
	if f.err != nil {
		return f.err
	}
	f.sent = append(f.sent, message)
	return nil
}

var ev = dto.LoanCreatedV1{
	EventID: "e1", EventVersion: 1, LoanID: "L1", PolicyNo: "POL-000001", HolderName: "Dewi Lestari",
	Principal: 5_000_000, TenorMonths: 12,
	Installments: []dto.EventInstallment{{InstallmentNo: 1, DueDate: "2027-01-09", Total: 466_666}},
}

func TestSendLoanConfirmation(t *testing.T) {
	tests := []struct {
		name      string
		deliver   int // berapa kali event yang sama datang
		senderErr error
		wantSent  int
		wantErr   bool
	}{
		{name: "event pertama : terkirim", deliver: 1, wantSent: 1},
		{name: "event duplikat : tetap satu konfirmasi", deliver: 3, wantSent: 1},
		{name: "gateway gagal : error, tidak dicatat", deliver: 1, senderErr: errors.New("timeout"), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sender := &fakeSender{err: tt.senderErr}
			svc := notification.NewService(memory.NewNotificationRepository(), sender)

			var err error
			for range tt.deliver {
				err = svc.SendLoanConfirmation(context.Background(), ev)
			}
			list, listErr := svc.List(context.Background())
			require.NoError(t, listErr)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Empty(t, list)
				return
			}
			require.NoError(t, err)
			assert.Len(t, sender.sent, tt.wantSent)
			assert.Len(t, list, tt.wantSent)
			assert.Contains(t, sender.sent[0], "Dewi Lestari")
		})
	}
}
