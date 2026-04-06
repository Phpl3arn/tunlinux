.PHONY: help build run test clean migrate dev docker-up docker-down

help:
	@echo "Tun Linux Backend - Available Commands:"
	@echo "  make build           - Build the application"
	@echo "  make run             - Run the application"
	@echo "  make test            - Run tests"
	@echo "  make clean           - Clean build artifacts"
	@echo "  make dev             - Run in development mode"
	@echo "  make docker-up       - Start Docker containers"
	@echo "  make docker-down     - Stop Docker containers"
	@echo "  make docker-rebuild  - Rebuild and restart containers"

build:
	@echo "Building Tun Linux API server..."
	CGO_ENABLED=0 go build -o bin/tun-server ./cmd/server/

run: build
	@echo "Running Tun Linux API server..."
	./bin/tun-server

dev:
	@echo "Running in development mode..."
	DATABASE_URL="postgres://tun:tun@localhost:5432/tunlinux?sslmode=disable" \
	JWT_SECRET="dev-secret-key" \
	ENVIRONMENT="development" \
	go run ./cmd/server/main.go

test:
	@echo "Running tests..."
	go test -v ./...

clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/

docker-up:
	@echo "Starting Docker containers..."
	docker-compose up -d

docker-down:
	@echo "Stopping Docker containers..."
	docker-compose down

docker-rebuild:
	@echo "Rebuilding and restarting containers..."
	docker-compose down
	docker-compose up -d --build

docker-logs:
	@echo "Showing container logs..."
	docker-compose logs -f web

db-migrate:
	@echo "Running database migrations..."
	docker-compose exec db psql -U tun -d tunlinux -f /docker-entrypoint-initdb.d/001_create_tools.sql
