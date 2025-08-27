# Makefile для сборки SmallTalk

# Переменные
BINARY_NAME=smalltalk
VERSION?=1.0.0
BUILD_TIME=$(shell date +%Y-%m-%d_%H:%M:%S)
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Go параметры
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Флаги сборки
LDFLAGS=-ldflags "-s -w -X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME) -X main.GitCommit=$(GIT_COMMIT)"

# Цели
.PHONY: all build clean test deps help run

all: clean deps build

# Сборка приложения
build:
	@echo "Building $(BINARY_NAME) v$(VERSION)..."
	mkdir -p bin/
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o bin/$(BINARY_NAME)-linux-amd64 .
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o bin/$(BINARY_NAME)-darwin-amd64 .
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -o bin/$(BINARY_NAME)-darwin-arm64 .
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o bin/$(BINARY_NAME)-windows-amd64.exe .
	@echo "Build complete!"

# Статическая сборка для релизов
static-build:
	@echo "Building static $(BINARY_NAME) v$(VERSION)..."
	mkdir -p bin/
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -a -installsuffix cgo -o bin/$(BINARY_NAME)-linux-amd64 .
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -a -installsuffix cgo -o bin/$(BINARY_NAME)-darwin-amd64 .
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 $(GOBUILD) $(LDFLAGS) -a -installsuffix cgo -o bin/$(BINARY_NAME)-darwin-arm64 .
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -a -installsuffix cgo -o bin/$(BINARY_NAME)-windows-amd64.exe .
	@echo "Static build complete!"

# Алиас для статической сборки (для совместимости с workflow)
static-build-all: static-build

# Сборка для текущей платформы
build-local:
	@echo "Building $(BINARY_NAME) for local platform..."
	$(GOBUILD) $(LDFLAGS) -o bin/$(BINARY_NAME) .
	@echo "Local build complete!"

# Запуск приложения
run:
	@echo "Starting $(BINARY_NAME)..."
	$(GOCMD) run .

# Очистка
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -rf bin/
	@echo "Clean complete!"

# Установка зависимостей
deps:
	@echo "Installing dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy
	@echo "Dependencies installed!"

# Тестирование
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

# Создание директории для бинарников
prepare:
	mkdir -p bin/

# Сборка Docker образа
docker-build:
	@echo "Building Docker image..."
	docker build -t $(BINARY_NAME):$(VERSION) .
	docker tag $(BINARY_NAME):$(VERSION) $(BINARY_NAME):latest

# Помощь
help:
	@echo "Available commands:"
	@echo "  build         - Build binaries for all platforms"
	@echo "  static-build  - Build static binaries for all platforms (for releases)"
	@echo "  build-local   - Build binary for current platform"
	@echo "  run           - Run the application"
	@echo "  clean         - Clean build artifacts"
	@echo "  deps          - Install dependencies"
	@echo "  test          - Run tests"
	@echo "  docker-build  - Build Docker image"
	@echo "  help          - Show this help"
