package main

import (
	"ms-day-4/config"
	"ms-day-4/config/logger"
	"ms-day-4/external/sender"
	"ms-day-4/internal/handlers"
	"ms-day-4/internal/repo/memory"
	ucNotification "ms-day-4/internal/usecase/notification"
	"ms-day-4/internal/worker"
	"ms-day-4/transport"
)

type App struct {
	*transport.HTTP
	Config   *config.Config
	Consumer *worker.SSEConsumer
}

// InitApp : composition root Notification. Tidak ada dependency ke kode loanapp :
// satu-satunya yang dibagi adalah kontrak event LoanCreated v1.
func InitApp() *App {
	cfg := config.ProvideConfig()
	logger.ProvideLogger(cfg)

	repo := memory.NewNotificationRepository() // riwayat pengiriman, satu-satunya data milik Notification
	uc := ucNotification.NewService(repo, sender.NewWhatsAppSimulator(cfg.Sender.Delay))
	consumer := worker.NewSSEConsumer(cfg.LoanEvents, uc)

	return &App{
		HTTP:     transport.ProvideHttp(handlers.NewNotificationHandler(uc)),
		Config:   cfg,
		Consumer: consumer,
	}
}
