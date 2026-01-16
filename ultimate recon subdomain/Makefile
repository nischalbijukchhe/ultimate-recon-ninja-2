.PHONY: build install clean test version

# Build variables
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS = -X github.com/ultimate-recon/usr/internal/version.Version=$(VERSION) \
          -X github.com/ultimate-recon/usr/internal/version.GitCommit=$(COMMIT) \
          -X github.com/ultimate-recon/usr/internal/version.BuildDate=$(BUILD_DATE)

# Build the binary
build:
	@echo "Building USR..."
	@go build -ldflags "$(LDFLAGS)" -o usr ./cmd/usr

# Install to $GOPATH/bin
install:
	@echo "Installing USR..."
	@go install -ldflags "$(LDFLAGS)" ./cmd/usr

# Build for Linux (Kali)
build-linux:
	@echo "Building USR for Linux..."
	@GOOS=linux GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o usr-linux ./cmd/usr

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -f usr usr.exe usr-linux
	@go clean

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Show version info
version:
	@go run -ldflags "$(LDFLAGS)" ./cmd/usr version

# Format code
fmt:
	@go fmt ./...

# Lint code
lint:
	@golangci-lint run

# Download dependencies
deps:
	@go mod download
	@go mod tidy
