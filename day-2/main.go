package main

import (
	"day-2/cmd"
	"log/slog"
)

func main() {
	app := cmd.InitApp()

	addr := ":" + app.Config.AppEnvMode.Port // :8080
	slog.Info("http server started", "addr", addr)

	if err := app.Router.Start(addr); err != nil {
		slog.Error("http server failed", "err", err)
	}

}
