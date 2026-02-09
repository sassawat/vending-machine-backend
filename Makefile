.PHONY: build run test clean docker-build docker-up docker-down

# Build the application
build:
	go build -o bin/vending-machine cmd/api/main.go

# Run the application locally
run:
	go run cmd/api/main.go

# Run tests
test:
	go test ./...

# Run tests with coverage
test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

# Build Docker image
docker-build:
	docker build -t vending-machine-backend .

# Start services with Docker Compose
docker-up:
	docker-compose up --build

# Stop services
docker-down:
	docker-compose down

# View logs
logs:
	docker-compose logs -f

# Migrate database
migrate:
	go run cmd/api/main.go

# Development setup
dev-setup:
	cp .env.example .env
	go mod download
	go mod tidy
