package app

import (
	"embed"
	"fmt"
	"log/slog"

	"github.com/gin-gonic/gin"

	"railwaychatplat/backend/internal/config"
	"railwaychatplat/backend/internal/database"
	"railwaychatplat/backend/internal/handler"
	"railwaychatplat/backend/internal/router"
	"railwaychatplat/backend/internal/service"
)

//go:embed web/*
var frontend embed.FS

type Application struct {
	Router *gin.Engine
}

func New(cfg config.Config, logger *slog.Logger) (*Application, error) {
	db, err := database.Open(cfg.DatabasePath, cfg.AppEnv == "development")
	if err != nil {
		return nil, fmt.Errorf("initialize database: %w", err)
	}

	chatService := service.NewChatService(db, cfg)

	chatHandler := handler.NewChatHandler(chatService, cfg.MaxUploadBytes)

	logger.Info("database ready", "path", cfg.DatabasePath)
	return &Application{
		Router: router.New(chatHandler, frontend, cfg.AppEnv == "development"),
	}, nil
}
