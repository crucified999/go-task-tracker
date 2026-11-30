package config

import (
	"fmt"
	"task-tracker/internal/lib"
)

type Config struct {
	Logger *loggerConfig

	// TODO
	// DB DBConfig
}

type DBConfig struct {
	// TODO: Описать поля для конфигурации базы данных
}

func NewConfig(fileName string) (*Config, error) {
	mappedConfig, err := lib.LoadEnv(fileName)
	if err != nil {
		return nil, fmt.Errorf("Не удалось загрузить конфиг из файла: %s \nОшибка: %s", fileName, err)
	}

	lc, err := newLoggerConfig(mappedConfig)
	if err != nil {
		return nil, fmt.Errorf("Ошибка при создании конфига логгера: %s", err)
	}

	return &Config{
		Logger: lc,
	}, nil
}
