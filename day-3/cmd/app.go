package cmd

import (
	"day-3/config"
	"day-3/config/logger"
	"day-3/internal/handlers"
	"day-3/internal/repo"
	"day-3/internal/usecase"
	"day-3/transport"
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
