.PHONY: build run test test-v cover lint fmt bench clean help db-reset docker-build docker-run docker-stop docker-logs docker-clean docker-restart

BINARY_NAME=build/bot
MAIN_PATH=cmd/bot/main.go

# Основні команди
build: ## Зібрати бінарний файл
	go build -o $(BINARY_NAME) ./cmd/bot/...

run: build ## Запустити бота
	./$(BINARY_NAME)

clean: ## Видалити бінарні файли та БД
	rm -f $(BINARY_NAME)
	rm -f lifeos.db

# Тестування
test: ## Запустити всі тести
	go test ./...

test-v: ## Запустити тести з детальним виводом
	go test -v ./...

bench: ## Запустити бенчмарки
	go test -bench=. -benchmem ./...

cover: ## Запустити тести з покриттям коду
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Покриття згенеровано у coverage.html"

# Якість коду
fmt: ## Форматувати код за стандартом Go
	go fmt ./...

lint: ## Запустити лінтер (вимагає golangci-lint)
	golangci-lint run ./...

# База даних
db-reset: ## Повністю скинути базу даних
	rm -f lifeos.db
	@echo "Базу даних видалено. Вона буде перестворена при наступному запуску."

# Docker
docker-build: ## Зібрати Docker образ
	docker compose build

docker-run: ## Запустити бота у Docker (фоновий режим)
	docker compose up -d

docker-stop: ## Зупинити Docker контейнер
	docker compose down

docker-logs: ## Показати логи Docker контейнера
	docker compose logs -f bot

docker-clean: ## Зупинити контейнер та видалити образи
	docker compose down --rmi local --volumes

docker-restart: docker-stop docker-run ## Перезапустити Docker контейнер

# Допомога
help: ## Показати цю довідку
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

.DEFAULT_GOAL := help
