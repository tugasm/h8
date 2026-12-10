package cmd

import (
	"ms-day-4/config"
	"ms-day-4/config/logger"
	"ms-day-4/internal/handlers"
	"ms-day-4/internal/repo"
	"ms-day-4/internal/usecase"
	"ms-day-4/transport"
)

type App struct {
	*transport.HTTP
	Config *config.Config
}

func InitApp() *App {
	cfg := config.ProvideConfig()
	log := logger.ProvideLogger(cfg)

	policyRepo := repo.NewPolicyRepo() //kosong karna belum konek ke database asli
	policyUsecase := usecase.NewPolicyUsecase(policyRepo)
	policyHandler := handlers.NewPolicyHandler(policyUsecase)

	return &App{
		HTTP:   transport.ProvideHttp(cfg, log, policyHandler),
		Config: cfg,
	}
}
