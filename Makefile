# ClankerTrap Makefile

.PHONY: build test lint clean run dev deps tidy

# Build the application
build:
	go build -o bin/clankertrap ./backend/cmd/clankertrap

# Run tests
test:
	go test -v ./...

# Run tests with coverage
test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Lint the code
lint:
	golangci-lint run ./...

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

# Run the application
run: build
	./bin/clankertrap

# Run in development mode
dev:
	go run ./backend/cmd/clankertrap

# Install dependencies
deps:
	go mod download
	go mod verify

# Tidy up dependencies
tidy:
	go mod tidy

# Format code
fmt:
	go fmt ./...
	goimports -w .

# Install dev tools
install-tools:
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install golang.org/x/tools/cmd/goimports@latest

# Database migrations
migrate-up:
	go run ./backend/cmd/clankertrap migrate up

migrate-down:
	go run ./backend/cmd/clankertrap migrate down

# Docker build
docker-build:
	docker build -t clankertrap:latest .

# Docker Compose (production)
docker-up:
	docker compose up -d

docker-down:
	docker compose down

# Docker Compose (development with hot reload)
dev-up-docker:
	docker compose -f docker-compose.dev.yml up --build

dev-down-docker:
	docker compose -f docker-compose.dev.yml down

dev-logs:
	docker compose -f docker-compose.dev.yml logs -f | cat

# Help
help:
	@echo "Available targets:"
	@echo "  build         - Build the application"
	@echo "  test          - Run tests"
	@echo "  test-coverage - Run tests with coverage report"
	@echo "  lint          - Lint the code"
	@echo "  clean         - Clean build artifacts"
	@echo "  run           - Build and run the application"
	@echo "  dev           - Run in development mode"
	@echo "  deps          - Download dependencies"
	@echo "  tidy          - Tidy up dependencies"
	@echo "  fmt           - Format code"
	@echo "  install-tools - Install development tools"
	@echo "  migrate-up    - Run database migrations up"
	@echo "  migrate-down  - Run database migrations down"
	@echo "  docker-build  - Build Docker image"
	@echo "  docker-up     - Run production container"
	@echo "  docker-down   - Stop production container"
	@echo "  dev-up-docker - Run dev (api+frontend) with hot reload"
	@echo "  dev-down-docker - Stop dev stack"
	@echo "  dev-logs      - Tail dev stack logs"
	@echo "  help          - Show this help"
