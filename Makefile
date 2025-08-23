.PHONY: run build clean deps dev dev-tools gqlgen 

# Variables
APP_NAME=api-gateway_ms
PORT=3000

# Run the application
run:
	go run main.go

# Build the application
build:
	go build -o bin/$(APP_NAME) main.go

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


clean-dev:
	rm -rf air
	go clean -modcache

# Download dependencies
deps:
	go mod tidy

# Format code
fmt:
	golangci-lint fmt

# Lint code (requires golangci-lint)
lint:
	golangci-lint run --fix
