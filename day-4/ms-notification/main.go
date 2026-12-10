package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
	"time"
)

const shutdownTimeout = 5 * time.Second

// main menjalankan dua hal sekaligus : consumer SSE (goroutine) dan HTTP server kecil
// untuk health-check & riwayat pengiriman. Ctrl+C menghentikan keduanya dengan rapi.
func main() {
	app := InitApp()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	consumerDone := make(chan struct{})
	go func() {
		defer close(consumerDone)
		app.Consumer.Run(ctx) // kembali saat ctx dibatalkan
	}()

	go func() {
		addr := ":" + app.Config.AppEnvMode.Port
		slog.Info("http server started", "addr", addr)
		if err := app.Router.Start(addr); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("http server failed", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := app.Router.Shutdown(shutdownCtx); err != nil {
		slog.Error("http shutdown", "err", err)
	}
	<-consumerDone
	slog.Info("graceful shutdown complete")
}
