package main

import (
	"fmt"
	"task-tracker/internal/config"
)

func main() {
	cfg, err := config.NewConfig(".env")
	if err != nil {
		panic(err)
	}

	fmt.Println("Уровень логирования: " + cfg.LogLevel)
}
