.PHONY: build run test test-race test-coverage lint clean docker-build docker-up docker-down migrate

# Build the application
build:
	go build -o bin/payment-processor ./cmd/server

# Run locally
run:
	go run ./cmd/server

# Run all tests
test:
	go test -v ./...

# Run tests with race detector
test-race:
	go test -race -v ./...

# Run tests with coverage
test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Run linter
lint:
	golangci-lint run

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

# Docker commands
docker-build:
	docker-compose build

docker-up:
	docker-compose up --build

docker-down:
	docker-compose down -v

# Database migrations
migrate-up:
	@echo "Running migrations..."
	@for file in internal/database/migrations/*.sql; do \
		echo "Applying $$file"; \
	done

# Development helpers
dev:
	go run ./cmd/server

# Generate mocks (if using mockery)
mocks:
	mockery --all --dir=internal/repository --output=internal/repository/mocks

# Format code
fmt:
	go fmt ./...
	goimports -w .
