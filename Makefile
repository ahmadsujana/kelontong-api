.PHONY: build run swagger clean

# Build the application
build:
	go build -o bin/main cmd/main.go

# Run the application
run:
	go run cmd/main.go

# Generate Swagger documentation
swagger:
	swag init -g cmd/main.go -o docs

# Install dependencies
deps:
	go mod tidy
	go mod download

# Clean build artifacts
clean:
	rm -rf bin/
	rm -rf docs/

# Setup database (PostgreSQL)
db-setup:
	cd database && ./setup.sh

# Create database only
db-create:
	createdb kelontong_db

# Run schema only
db-schema:
	psql -d kelontong_db -f database/schema.sql

# Run seed data only
db-seed:
	psql -d kelontong_db -f database/seed.sql

# Run with hot reload (requires air)
dev:
	air

# Format code
fmt:
	go fmt ./...

# Run tests
test:
	go test ./...

# Install development tools
install-tools:
	go install github.com/swaggo/swag/cmd/swag@latest
	go install github.com/cosmtrek/air@latest