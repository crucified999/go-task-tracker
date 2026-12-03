package config

import (
	"fmt"
	"task-tracker/internal/lib"
	. "task-tracker/internal/lib/logger"
)

type loggerConfig struct {
	LogLevel LogLevel
	LogType  LogType
}

func newLoggerConfig(cfg map[string]string) (*loggerConfig, error) {
	if err := validate(cfg); err != nil {
		return nil, fmt.Errorf("Невалидый конфиг логгера: %s", err)
	}

	return &loggerConfig{
		LogLevel: LogLevel(cfg[LOG_LEVEL]),
		LogType: LogType(cfg[LOG_TYPE]),
	}, nil
}

func validate(cfg map[string]string) (error) {
	for k, v := range cfg {
		switch (k) {
		case LOG_LEVEL:
			return lib.ValidateEnv(k, v, lib.OneOf(LogLevels...))
		case LOG_TYPE:
			return lib.ValidateEnv(k, v, lib.OneOf(LogTypes...))
		default:
			return nil
		}
	}

	return nil
}