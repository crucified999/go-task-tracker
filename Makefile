PKG ?= ./...

.PHONY: test test-v test-cover test-dir

# Запус приложения
start-app:
	go run cmd/app/main.go

# Запуск тестов по всему проекту (или по указанному PKG)
test:
	go test $(PKG)

# Запуск с подробным выводом каждого кейса
test-v:
	go test -v $(PKG)

# Запуск с подсчётом покрытия кода
test-cover:
	go test -cover $(PKG)

# Явный запуск для конкретной директории (по умолчанию ./lib/...)
DIR ?= ./lib/...
test-dir:
	go test -v $(DIR)