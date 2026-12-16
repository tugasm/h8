package worker_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"ms-day-4/config"
	"ms-day-4/internal/dto"
	"ms-day-4/internal/worker"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeUsecase struct {
	mu   sync.Mutex
	got  []dto.LoanCreatedV1
	done chan struct{}
}

func (f *fakeUsecase) SendLoanConfirmation(_ context.Context, ev dto.LoanCreatedV1) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.got = append(f.got, ev)
	if len(f.got) == 2 {
		close(f.done)
	}
	return nil
}

func (f *fakeUsecase) List(context.Context) ([]dto.NotificationResponse, error) { return nil, nil }

func loanCreated(eventID string) string {
	return fmt.Sprintf(`{"eventId":%q,"eventVersion":1,"loanId":"L-%s","holderName":"Dewi Lestari",`+
		`"installments":[{"installmentNo":1,"dueDate":"2027-01-09","total":466666}]}`, eventID, eventID)
}

// Server pertama mengirim e1 (plus payload rusak yang harus dilewati) lalu menutup stream;
// consumer harus tersambung lagi dan menerima e2.
func TestSSEConsumer_BacaEventDanReconnect(t *testing.T) {
	var mu sync.Mutex
	attempts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		attempts++
		attempt := attempts
		mu.Unlock()

		w.Header().Set("Content-Type", "text/event-stream")
		if attempt == 1 {
			fmt.Fprint(w, "data: bukan-json\n\n")
			fmt.Fprintf(w, "data: %s\n\n", loanCreated("e1"))
			return // server menutup stream
		}
		fmt.Fprintf(w, "data: %s\n\n", loanCreated("e2"))
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()

	uc := &fakeUsecase{done: make(chan struct{})}
	c := worker.NewSSEConsumer(config.LoanEvents{URL: srv.URL, ReconnectDelay: 10 * time.Millisecond}, uc)

	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() { c.Run(ctx); close(stopped) }()

	select {
	case <-uc.done:
	case <-time.After(3 * time.Second):
		t.Fatal("consumer tidak menerima dua event")
	}
	cancel()
	<-stopped

	require.Len(t, uc.got, 2)
	assert.Equal(t, "e1", uc.got[0].EventID)
	assert.Equal(t, "e2", uc.got[1].EventID)
}
