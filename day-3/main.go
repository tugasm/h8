package main

import (
	"day-3/cmd"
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

// Step2 initiate swagger
// -> go install github.com/swaggo/swag/cmd/swag@latest
// -> go get -u github.com/swaggo/echo-swagger
// -> go get -u github.com/swaggo/files

// generate swagger / update swag documents
//  -> swag init
