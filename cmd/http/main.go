package main

import (
	"log/slog"

	"github.com/yehezkiel1086/go-sqlc-pgx-atlas/internal/adapter/config"
)

func handleError(msg string, err error) {
	if err != nil {
		slog.Error(msg, "error", err)
		return
	}
}

func main() {
	// init .env configs
	conf, err := config.New()
	handleError("unable to load .env configs", err)
	slog.Info(".env configs loaded successfully", "app", conf.App.Name, "env", conf.App.Env)
}
