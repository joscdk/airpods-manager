# AirPods Manager Makefile

# Variables
APP_NAME := airpods-manager
BINARY_NAME := airpods-manager
BUILD_DIR := build
DIST_DIR := dist
CMD_DIR := cmd/$(APP_NAME)
VERSION := 1.0.0
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_TIME := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

# Go build flags
LDFLAGS := -ldflags "-X main.Version=$(VERSION) -X main.Commit=$(COMMIT) -X main.BuildTime=$(BUILD_TIME) -w -s"
CGO_ENABLED := 1

# Detect OS and architecture
GOOS := $(shell go env GOOS)
GOARCH := $(shell go env GOARCH)

# Default target
.PHONY: all
all: clean build

# Build the application
.PHONY: build
build:
	@echo "Building $(APP_NAME) for $(GOOS)/$(GOARCH)..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=$(CGO_ENABLED) go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) ./$(CMD_DIR)
	@echo "Build complete: $(BUILD_DIR)/$(BINARY_NAME)"

# Build for development (with debug info)
.PHONY: build-dev
build-dev:
	@echo "Building $(APP_NAME) for development..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=$(CGO_ENABLED) go build -race -o $(BUILD_DIR)/$(BINARY_NAME)-dev ./$(CMD_DIR)
	@echo "Development build complete: $(BUILD_DIR)/$(BINARY_NAME)-dev"

# Build for Linux (various architectures)
.PHONY: build-linux
build-linux: build-linux-amd64 build-linux-arm64

.PHONY: build-linux-amd64
build-linux-amd64:
	@echo "Building for Linux AMD64..."
	@mkdir -p $(DIST_DIR)/linux-amd64
	CGO_ENABLED=$(CGO_ENABLED) GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(DIST_DIR)/linux-amd64/$(BINARY_NAME) ./$(CMD_DIR)

.PHONY: build-linux-arm64
build-linux-arm64:
	@echo "Building for Linux ARM64..."
	@mkdir -p $(DIST_DIR)/linux-arm64
	CGO_ENABLED=$(CGO_ENABLED) GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o $(DIST_DIR)/linux-arm64/$(BINARY_NAME) ./$(CMD_DIR)

# Install dependencies
.PHONY: deps
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Install system dependencies (Linux)
.PHONY: install-deps-linux
install-deps-linux:
	@echo "Installing system dependencies for Linux..."
	@if command -v apt-get >/dev/null 2>&1; then \
		echo "Installing via apt-get..."; \
		sudo apt-get update; \
		sudo apt-get install -y gcc pkg-config libgl1-mesa-dev xorg-dev libnotify-bin; \
	elif command -v dnf >/dev/null 2>&1; then \
		echo "Installing via dnf..."; \
		sudo dnf install -y gcc pkg-config mesa-libGL-devel libXcursor-devel libXrandr-devel libXinerama-devel libXi-devel libnotify; \
	elif command -v pacman >/dev/null 2>&1; then \
		echo "Installing via pacman..."; \
		sudo pacman -S --needed gcc pkg-config mesa libxcursor libxrandr libxinerama libxi libnotify; \
	else \
		echo "Unknown package manager. Please install: gcc, pkg-config, OpenGL dev libraries, X11 dev libraries, libnotify"; \
	fi

# Run the application
.PHONY: run
run: build
	@echo "Running $(APP_NAME)..."
	./$(BUILD_DIR)/$(BINARY_NAME)

# Run in development mode
.PHONY: run-dev
run-dev: build-dev
	@echo "Running $(APP_NAME) in development mode..."
	./$(BUILD_DIR)/$(BINARY_NAME)-dev -debug

# Test the application
.PHONY: test
test:
	@echo "Running tests..."
	go test -v ./...

# Test with coverage
.PHONY: test-coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Format code
.PHONY: fmt
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Lint code
.PHONY: lint
lint:
	@echo "Linting code..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed. Installing..."; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
		golangci-lint run; \
	fi

# Vet code
.PHONY: vet
vet:
	@echo "Vetting code..."
	go vet ./...

# Generate mod
.PHONY: mod
mod:
	@echo "Updating go.mod..."
	go mod tidy

# Clean build artifacts
.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	rm -rf $(BUILD_DIR)
	rm -rf $(DIST_DIR)
	rm -f coverage.out coverage.html

# Install the application to /usr/local/bin
.PHONY: install
install: build
	@echo "Installing $(APP_NAME) to /usr/local/bin..."
	sudo cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/
	sudo chmod +x /usr/local/bin/$(BINARY_NAME)
	@echo "Installation complete. Run with: $(BINARY_NAME)"

# Create desktop entry (Linux)
.PHONY: install-desktop
install-desktop:
	@echo "Creating desktop entry..."
	@mkdir -p ~/.local/share/applications
	@echo '[Desktop Entry]' > ~/.local/share/applications/$(APP_NAME).desktop
	@echo 'Name=AirPods Manager' >> ~/.local/share/applications/$(APP_NAME).desktop
	@echo 'Comment=Manage Apple AirPods on Linux' >> ~/.local/share/applications/$(APP_NAME).desktop
	@echo 'Exec=$(BINARY_NAME)' >> ~/.local/share/applications/$(APP_NAME).desktop
	@echo 'Icon=audio-headphones' >> ~/.local/share/applications/$(APP_NAME).desktop
	@echo 'Type=Application' >> ~/.local/share/applications/$(APP_NAME).desktop
	@echo 'Categories=Audio;Settings;' >> ~/.local/share/applications/$(APP_NAME).desktop
	@echo 'StartupNotify=true' >> ~/.local/share/applications/$(APP_NAME).desktop
	@echo "Desktop entry created: ~/.local/share/applications/$(APP_NAME).desktop"

# Uninstall the application
.PHONY: uninstall
uninstall:
	@echo "Uninstalling $(APP_NAME)..."
	sudo rm -f /usr/local/bin/$(BINARY_NAME)
	rm -f ~/.local/share/applications/$(APP_NAME).desktop
	@echo "Uninstallation complete"

# Create release packages
.PHONY: package
package: clean build-linux
	@echo "Creating release packages..."
	@mkdir -p $(DIST_DIR)
	
	# Linux AMD64
	@cd $(DIST_DIR)/linux-amd64 && tar -czf ../$(APP_NAME)-$(VERSION)-linux-amd64.tar.gz $(BINARY_NAME)
	
	# Linux ARM64
	@cd $(DIST_DIR)/linux-arm64 && tar -czf ../$(APP_NAME)-$(VERSION)-linux-arm64.tar.gz $(BINARY_NAME)
	
	@echo "Release packages created in $(DIST_DIR)/"
	@ls -la $(DIST_DIR)/*.tar.gz

# Development setup
.PHONY: setup
setup: install-deps-linux deps
	@echo "Development environment setup complete"

# Help
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  build           - Build the application"
	@echo "  build-dev       - Build with debug info"
	@echo "  build-linux     - Build for Linux (all architectures)"
	@echo "  run             - Build and run the application"
	@echo "  run-dev         - Build and run in development mode"
	@echo "  test            - Run tests"
	@echo "  test-coverage   - Run tests with coverage"
	@echo "  fmt             - Format code"
	@echo "  lint            - Lint code"
	@echo "  vet             - Vet code"
	@echo "  mod             - Update go.mod"
	@echo "  clean           - Clean build artifacts"
	@echo "  install         - Install to /usr/local/bin"
	@echo "  install-desktop - Create desktop entry"
	@echo "  uninstall       - Uninstall application"
	@echo "  package         - Create release packages"
	@echo "  setup           - Set up development environment"
	@echo "  help            - Show this help"