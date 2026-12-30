.PHONY: help dev build test test-coverage lint fmt docker-up docker-down docker-logs migrate-up migrate-down

APP_NAME := uptrix
BIN_DIR := bin

ifneq (,$(wildcard .env))
	include .env
	export
endif

DATABASE_URL ?= postgres://$(DATABASE_USER):$(DATABASE_PASSWORD)@localhost:$(DATABASE_PORT)/$(DATABASE_NAME)?sslmode=$(DATABASE_SSLMODE)

help: ## Show available commands
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

dev: ## Run the API server locally
	DATABASE_HOST=$${DATABASE_HOST:-localhost} REDIS_HOST=$${REDIS_HOST:-localhost} go run ./cmd/api

build: ## Build all service binaries
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/api ./cmd/api
	go build -o $(BIN_DIR)/scheduler ./cmd/scheduler
	go build -o $(BIN_DIR)/worker ./cmd/worker

test: ## Run unit tests
	go test -race -v ./...

test-coverage: ## Run tests and generate coverage report
	go test -race -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

lint: ## Run static analysis (go vet)
	go vet ./...

fmt: ## Format Go source files
	gofmt -s -w .

docker-up: ## Start PostgreSQL, Redis, and Uptrix API with Docker Compose
	docker compose up -d --build

docker-down: ## Stop Docker Compose services
	docker compose down

docker-logs: ## Tail Docker Compose logs
	docker compose logs -f

migrate-up: ## Apply database migrations using golang-migrate
	migrate -path db/migrations -database "$(DATABASE_URL)" up

migrate-down: ## Rollback the last database migration
	migrate -path db/migrations -database "$(DATABASE_URL)" down 1
