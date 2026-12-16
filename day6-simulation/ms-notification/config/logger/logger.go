package logger

import (
	"log/slog"
	"os"

	"ms-day-4/config"
)

func ProvideLogger(cfg *config.Config) *slog.Logger {
	var level slog.Level
	if err := level.UnmarshalText([]byte(cfg.AppEnvMode.LogLevel)); err != nil {
		level = slog.LevelInfo
	}
	l := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})).
		With("service", cfg.AppEnvMode.ServiceName)
	slog.SetDefault(l)
	return l
}
