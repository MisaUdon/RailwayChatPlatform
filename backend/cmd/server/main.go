package main

import (
	"log/slog"
	"os"

	"railwaychatplat/backend/internal/app"
	"railwaychatplat/backend/internal/config"
)

func main() {
	// 使用结构化日志，便于后续给模型调用、文件处理等模块增加字段。
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("load configuration", "error", err)
		os.Exit(1)
	}

	application, err := app.New(cfg, logger)
	if err != nil {
		logger.Error("initialize application", "error", err)
		os.Exit(1)
	}

	logger.Info("server started", "address", cfg.Address(), "environment", cfg.AppEnv)
	if err := application.Router.Run(cfg.Address()); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
