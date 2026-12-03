package main

import (
	"task-tracker/internal/config"
	"task-tracker/internal/lib/logger"
)

func main() {
	cfg, err := config.NewConfig(".env")
	if err != nil {
		panic(err)
	}

	appLogger := logger.NewAppLogger(cfg.Logger.LogLevel, cfg.Logger.LogType)

	appLogger.Info("Уровень логирования: " + string(cfg.Logger.LogLevel))
	appLogger.Info("Тип логирования: " + string(cfg.Logger.LogType))
}
