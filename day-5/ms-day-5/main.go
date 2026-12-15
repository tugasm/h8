package main

import (
	"context"
	"log/slog"
	"ms-day-5/cmd"
	"os/signal"
	"syscall"
	"time"
)

const shutdownTimeout = 10 * time.Second

func main() {

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	app := cmd.InitApp(ctx)
	defer app.DB.Close()

	addr := ":" + app.Config.AppEnvMode.Port // :8080
	go func() {
		slog.Info("http server started", "addr", addr)
		if err := app.Router.Start(addr); err != nil {
			slog.Error("http server failed", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	slog.Info("Shutting Down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := app.Router.Shutdown(shutdownCtx); err != nil {
		slog.Error("http server shutdown failed", "err", err)
	}
}

// Step2 initiate swagger
// -> go install github.com/swaggo/swag/cmd/swag@latest
// -> go get -u github.com/swaggo/echo-swagger
// -> go get -u github.com/swaggo/files

// generate swagger / update swag documents
//  -> swag init
