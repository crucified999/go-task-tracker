package config

import (
	"bufio"
	"fmt"
	"os"
	"task-tracker/internal/lib"
)

type Config struct {
	LogLevel string

	// TOOD
	// DB DBConfig
}

type DBConfig struct {
	// TODO: Описать поля для конфигурации базы данных
}

func NewConfig(fileName string) (*Config, error) {
	err := loadEnv(fileName)
	if err != nil {
		return nil, fmt.Errorf("Не удалось загрузить конфиг из файла: %s \nОшибка: %s", fileName, err)
	}
	
	return &Config{
		LogLevel: os.Getenv(LOG_LEVEL),
	}, nil
}

func loadEnv(fileName string) error {
	file, err := os.Open(fileName)
	if err != nil {
		return fmt.Errorf("Не удалось открыть файл %s", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		key, value, err := lib.ParseEnvString(scanner.Text())
		if err != nil {
			return fmt.Errorf("%s", err)
		}

		err = lib.LookupEnv(key, value)
		if err != nil {
			return fmt.Errorf("%s", err)
		}
	}

	return scanner.Err()
}
