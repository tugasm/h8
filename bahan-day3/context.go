package shared

import (
	"context"
	"log/slog"
)

// ctxKey bertipe privat agar key context tidak bentrok dengan package lain.
type ctxKey int

const (
	ctxRequestID ctxKey = iota
	ctxLogger
)

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxRequestID, id)
}

// GetRequestID dipakai sesi 7 untuk meneruskan ID ke service lain.
func GetRequestID(ctx context.Context) string {
	v, _ := ctx.Value(ctxRequestID).(string)
	return v
}

func WithLogger(ctx context.Context, l *slog.Logger) context.Context {
	return context.WithValue(ctx, ctxLogger, l)
}

// Log : logger ber-request_id dari context; aman bila tidak ada (pakai slog.Default).
func Log(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(ctxLogger).(*slog.Logger); ok {
		return l
	}
	return slog.Default()
}
