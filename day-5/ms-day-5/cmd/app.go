package cmd

import (
	"context"
	"log/slog"
	"ms-day-5/config"
	"ms-day-5/config/infra"
	"ms-day-5/config/logger"
	"ms-day-5/internal/handlers"
	"ms-day-5/internal/repo"
	"ms-day-5/internal/repo/broker"
	"ms-day-5/internal/usecase"
	"ms-day-5/transport"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	*transport.HTTP
	Config *config.Config
	DB     *pgxpool.Pool
}

func InitApp(ctx context.Context) *App {
	cfg := config.ProvideConfig()
	log := logger.ProvideLogger(cfg)
	db, err := infra.ProvideDB(ctx, cfg.Database)
	if err != nil {
		slog.Error("database not ready", "err", err)
		os.Exit(1)
	}

	policyRepo := repo.NewPolicyRepo(db) //kosong karna belum konek ke database asli
	policyUsecase := usecase.NewPolicyUsecase(policyRepo)
	policyHandler := handlers.NewPolicyHandler(policyUsecase)

	sse := broker.NewSSEBroker()
	loanRepo := repo.NewLoanRepository() //kosong karna belum konek ke database asli
	loanUsecase := usecase.NewService(loanRepo, sse)
	loanHandler := handlers.NewLoanHandler(loanUsecase)
	eventHandler := handlers.NewEventHandler(sse)

	return &App{
		HTTP:   transport.ProvideHttp(cfg, log, policyHandler, loanHandler, eventHandler),
		Config: cfg,
		DB:     db,
	}
}
