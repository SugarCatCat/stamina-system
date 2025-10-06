# Makefile for Stamina System

.PHONY: build run test clean docker-build docker-run deps lint

# 变量定义
APP_NAME := stamina-system
VERSION := $(shell git describe --tags --always --dirty)
BUILD_TIME := $(shell date +%Y-%m-%d\ %H:%M:%S)
GO_VERSION := $(shell go version | awk '{print $$3}')

# 构建标志
LDFLAGS := -ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME) -X main.GoVersion=$(GO_VERSION)"

# 默认目标
all: build

# 安装依赖
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# 代码检查
lint:
	@echo "Running linter..."
	golangci-lint run

# 运行测试
test:
	@echo "Running tests..."
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# 构建应用
build: deps
	@echo "Building $(APP_NAME)..."
	go build $(LDFLAGS) -o bin/$(APP_NAME) cmd/server/main.go

# 运行应用
run: build
	@echo "Running $(APP_NAME)..."
	./bin/$(APP_NAME) -config config/config.yaml

# 开发模式运行
dev:
	@echo "Running in development mode..."
	go run cmd/server/main.go -config config/config.yaml

# 清理构建文件
clean:
	@echo "Cleaning up..."
	rm -rf bin/
	rm -f coverage.out coverage.html

# Docker 构建
docker-build:
	@echo "Building Docker image..."
	docker build -t $(APP_NAME):$(VERSION) .
	docker tag $(APP_NAME):$(VERSION) $(APP_NAME):latest

# Docker 运行
docker-run:
	@echo "Running Docker container..."
	docker run -p 8080:8080 -p 9090:9090 $(APP_NAME):latest

# 生成 API 文档
docs:
	@echo "Generating API documentation..."
	swag init -g cmd/server/main.go

# 格式化代码
fmt:
	@echo "Formatting code..."
	go fmt ./...

# 检查代码质量
check: fmt lint test

# 发布版本
release: check build
	@echo "Creating release $(VERSION)..."
	mkdir -p release
	tar -czf release/$(APP_NAME)-$(VERSION).tar.gz bin/$(APP_NAME) config/

# 帮助信息
help:
	@echo "Available targets:"
	@echo "  deps        - Install dependencies"
	@echo "  build       - Build the application"
	@echo "  run         - Build and run the application"
	@echo "  dev         - Run in development mode"
	@echo "  test        - Run tests with coverage"
	@echo "  lint        - Run code linter"
	@echo "  fmt         - Format code"
	@echo "  clean       - Clean build artifacts"
	@echo "  docker-build - Build Docker image"
	@echo "  docker-run  - Run Docker container"
	@echo "  docs        - Generate API documentation"
	@echo "  check       - Run all checks (fmt, lint, test)"
	@echo "  release     - Create release package"
	@echo "  help        - Show this help message"