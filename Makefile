.PHONY: run build test clean deps dev dev-tools gqlgen docker-build docker-run

# Variables
APP_NAME=api-gateway
PORT=3000

# Run the application
run:
	go run main.go

# Build the application
build:
	go build -o bin/$(APP_NAME) main.go

# Run tests
test:
	go test -v ./...

gqlgen:
	go run github.com/99designs/gqlgen generate

# Clean build artifacts
clean:
	rm -rf bin/
	go clean

# Development with auto-reload (requires air)
dev:
	$(shell go env GOPATH)/bin/air -c .air.toml || $(MAKE) dev-tools

# Run air directly through go run, using it as a module dependency
dev-tools:
	go run -mod=mod github.com/air-verse/air@latest -c .air.toml


# Download dependencies
deps:
	go mod tidy

# Format code
fmt:
	golangci-lint fmt

# Lint code (requires golangci-lint)
lint:
	golangci-lint run --fix

# Docker build
docker-build:
	docker build -t $(APP_NAME) .

# Docker run
docker-run:
	docker run -p $(PORT):$(PORT) $(APP_NAME)

# Show help
help: