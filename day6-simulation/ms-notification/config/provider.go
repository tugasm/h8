package config

import (
	"log/slog"
	"os"
	"strings"

	"ms-day-4/utils"

	"github.com/spf13/viper"
)

// ProvideConfig : env/env.yml, lalu environment variable menimpanya
// (mis. LOANEVENTS_URL=http://loanapp:8080/api/v1/events/loans).
func ProvideConfig() *Config {
	v := viper.New()
	v.SetConfigFile(utils.EnvFile)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	if err := v.ReadInConfig(); err != nil {
		fatal("config: read env file", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		fatal("config: unmarshal", err)
	}
	if mode := os.Getenv("APP_MODE"); mode != "" {
		cfg.AppEnvMode.Mode = mode
	}
	return &cfg
}

func fatal(msg string, err error) {
	slog.Error(msg, "err", err)
	os.Exit(1)
}
