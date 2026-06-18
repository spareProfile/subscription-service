.DEFAULT_GOAL := help

BINARY := subscribe-service
CMD    := ./cmd/server
PKG    := ./...

.PHONY: help
help:
	@echo "make build              собрать бинарь"
	@echo "make test               юнит-тесты"
	@echo "make test-integration   интеграционные (нужен Docker)"
	@echo "swagger                 перегенерить docs для swagger"
	@echo "make up / down          поднять сервис + БД + миграции / остановить контейнеры (docker compose)"

.PHONY: build
build:
	go build -o bin/$(BINARY) $(CMD)

.PHONY: test
test:
	go test -race -count=1 $(PKG)

.PHONY: test-integration
test-integration:
	go test -tags=integration -count=1 $(PKG)

.PHONY: swagger
swagger:
	go tool swag init -g cmd/server/main.go -o docs

.PHONY: up
up:
	docker compose up --build -d

.PHONY: down
down:
	docker compose down

