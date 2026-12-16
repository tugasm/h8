package cmd

import (
	"context"
	"log/slog"
	"ms-policy/config"
	"ms-policy/config/infra"
	"ms-policy/config/logger"
	"ms-policy/internal/handlers"
	"ms-policy/internal/repo"
	"ms-policy/internal/usecase"
	"ms-policy/transport"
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

	policyRepo := repo.NewPolicyRepo(db)
	policyUsecase := usecase.NewPolicyUsecase(policyRepo)
	policyHandler := handlers.NewPolicyHandler(policyUsecase)

	return &App{
		HTTP:   transport.ProvideHttp(cfg, log, policyHandler),
		Config: cfg,
		DB:     db,
	}
}
