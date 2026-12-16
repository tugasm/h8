package cmd

import (
	"context"
	"log/slog"
	"ms-loan/config"
	"ms-loan/config/infra"
	"ms-loan/config/logger"
	"ms-loan/external/policy"
	"ms-loan/internal/handlers"
	"ms-loan/internal/repo"
	"ms-loan/internal/repo/broker"
	"ms-loan/internal/usecase"
	"ms-loan/transport"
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
		slog.Error("database tidak terjangkau", "err", err)
		os.Exit(1)
	}

	sse := broker.NewSSEBroker()
	policyClient := policy.NewClient(cfg.PolicyService.BaseURL, cfg.PolicyService.Timeout)
	loanRepo := repo.NewLoanRepo(db)
	loanUsecase := usecase.NewService(loanRepo, policyClient, sse)
	loanHandler := handlers.NewLoanHandler(loanUsecase)
	eventHandler := handlers.NewEventHandler(sse)

	return &App{
		HTTP:   transport.ProvideHttp(cfg, log, loanHandler, eventHandler),
		Config: cfg,
		DB:     db,
	}
}
