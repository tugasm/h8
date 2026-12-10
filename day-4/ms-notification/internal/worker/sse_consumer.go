package worker

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"ms-day-4/config"
	"ms-day-4/internal/domain"
	"ms-day-4/internal/dto"
)

const (
	mimeEventStream = "text/event-stream"
	dataPrefix      = "data: "
	maxEventSize    = 1 << 20 // 1 MiB per baris data
)

var errStreamClosed = errors.New("stream ditutup server")

// SSEConsumer : berlangganan GET /api/v1/events/loans milik loanapp, lalu membaca
// response-nya baris per baris selama koneksi terbuka.
// Versi sederhana : event yang terbit saat koneksi putus tidak dikirim ulang.
type SSEConsumer struct {
	cfg     config.LoanEvents
	client  *http.Client
	usecase domain.NotificationUsecase
}

func NewSSEConsumer(cfg config.LoanEvents, usecase domain.NotificationUsecase) *SSEConsumer {
	// Tanpa http.Client.Timeout : koneksi stream memang dibiarkan terbuka lama.
	return &SSEConsumer{cfg: cfg, client: &http.Client{}, usecase: usecase}
}

// Run berjalan sampai ctx dibatalkan (Ctrl+C). Bila koneksi putus, tunggu sebentar lalu sambung lagi.
func (c *SSEConsumer) Run(ctx context.Context) {
	for {
		err := c.consume(ctx)
		if ctx.Err() != nil {
			return
		}
		slog.Warn("stream loan events terputus, mencoba lagi", "err", err, "retry_in", c.cfg.ReconnectDelay.String())
		select {
		case <-ctx.Done():
			return
		case <-time.After(c.cfg.ReconnectDelay):
		}
	}
}

func (c *SSEConsumer) consume(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.cfg.URL, nil)
	if err != nil {
		return fmt.Errorf("sse consumer: buat request: %w", err)
	}
	req.Header.Set("Accept", mimeEventStream)

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("sse consumer: connect: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("sse consumer: status %d", resp.StatusCode)
	}
	slog.Info("tersambung ke stream loan events", "url", c.cfg.URL)

	return c.read(ctx, resp.Body)
}

// read : setiap baris "data: {...}" adalah satu event. Baris lain (termasuk baris kosong) dilewati.
func (c *SSEConsumer) read(ctx context.Context, body io.Reader) error {
	sc := bufio.NewScanner(body)
	sc.Buffer(make([]byte, 0, 64*1024), maxEventSize)

	for sc.Scan() {
		if data, ok := strings.CutPrefix(sc.Text(), dataPrefix); ok {
			c.handle(ctx, data)
		}
	}
	if err := sc.Err(); err != nil {
		return fmt.Errorf("sse consumer: baca stream: %w", err)
	}
	return errStreamClosed
}

func (c *SSEConsumer) handle(ctx context.Context, data string) {
	var ev dto.LoanCreatedV1
	if err := json.Unmarshal([]byte(data), &ev); err != nil || !ev.Valid() {
		slog.Error("payload LoanCreated tidak valid, dilewati", "err", err, "data", data)
		return
	}
	if err := c.usecase.SendLoanConfirmation(ctx, ev); err != nil {
		slog.Error("kirim konfirmasi gagal", "err", err, "loan_id", ev.LoanID)
	}
}
