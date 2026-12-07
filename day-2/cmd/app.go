package cmd

import (
	"day-2/config"
	"day-2/config/logger"
	"day-2/internal/handlers"
	"day-2/internal/repo"
	"day-2/internal/usecase"
	"day-2/transport"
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
