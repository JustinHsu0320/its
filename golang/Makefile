.PHONY: build run-api run-scheduler run-worker test lint sec docker-up docker-down docker-build migrate-up migrate-down tidy

# Build
build:
	go build -o bin/api ./cmd/api
	go build -o bin/scheduler ./cmd/scheduler
	go build -o bin/worker ./cmd/worker

build-api:
	go build -o bin/api ./cmd/api

build-scheduler:
	go build -o bin/scheduler ./cmd/scheduler

build-worker:
	go build -o bin/worker ./cmd/worker

# Run
run-api:
	go run ./cmd/api

run-scheduler:
	go run ./cmd/scheduler

run-worker:
	go run ./cmd/worker

# Test
test:
	go test -v -race -cover ./...

# Lint
lint:
	golangci-lint run ./...

# Security（AGENT_SKILL_BACKEND.md §4.1 / §12.1）
sec:
	gosec ./...
	govulncheck ./...

# Docker（dev 全套：PG18 primary+replica / KeyDB / RabbitMQ / api / scheduler / worker）
docker-up:
	docker compose --env-file .docker/.env.dev -f .docker/docker-compose.dev.yml up -d --build

docker-down:
	docker compose --env-file .docker/.env.dev -f .docker/docker-compose.dev.yml down -v

docker-build:
	docker build -f .docker/api/Dockerfile -t oss-api .
	docker build -f .docker/scheduler/Dockerfile -t oss-scheduler .
	docker build -f .docker/worker/Dockerfile -t oss-worker .

# Migrations（golang-migrate；亦可由 api 啟動時自動 up）
migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down 1

# Dependencies
tidy:
	go mod tidy
