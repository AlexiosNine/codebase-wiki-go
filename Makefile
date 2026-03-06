.PHONY: help build run test test-unit test-integration test-coverage clean fmt lint install-tools

# 默认目标
.DEFAULT_GOAL := help

# 项目变量
BINARY_NAME=deepwiki
BUILD_DIR=bin
MAIN_PATH=./cmd/server

# Go 相关变量
GOBASE=$(shell pwd)
GOBIN=$(GOBASE)/$(BUILD_DIR)
GOFILES=$(wildcard *.go)

# 颜色输出
GREEN  := $(shell tput -Txterm setaf 2)
YELLOW := $(shell tput -Txterm setaf 3)
WHITE  := $(shell tput -Txterm setaf 7)
CYAN   := $(shell tput -Txterm setaf 6)
RESET  := $(shell tput -Txterm sgr0)

## help: 显示帮助信息
help:
	@echo ''
	@echo '使用方法:'
	@echo '  ${YELLOW}make${RESET} ${GREEN}<target>${RESET}'
	@echo ''
	@echo '目标:'
	@awk 'BEGIN {FS = ":.*?## "} { \
		if (/^[a-zA-Z_-]+:.*?##.*$$/) {printf "    ${YELLOW}%-20s${GREEN}%s${RESET}\n", $$1, $$2} \
		else if (/^## .*$$/) {printf "  ${CYAN}%s${RESET}\n", substr($$1,4)} \
		}' $(MAKEFILE_LIST)

## 构建:

## build: 构建应用程序
build:
	@echo "  >  构建二进制文件..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(GOBIN)/$(BINARY_NAME) $(MAIN_PATH)
	@echo "  >  完成: $(GOBIN)/$(BINARY_NAME)"

## build-linux: 构建 Linux 版本
build-linux:
	@echo "  >  构建 Linux 二进制文件..."
	@mkdir -p $(BUILD_DIR)
	@GOOS=linux GOARCH=amd64 go build -o $(GOBIN)/$(BINARY_NAME)-linux-amd64 $(MAIN_PATH)
	@echo "  >  完成: $(GOBIN)/$(BINARY_NAME)-linux-amd64"

## build-mac: 构建 macOS 版本
build-mac:
	@echo "  >  构建 macOS 二进制文件..."
	@mkdir -p $(BUILD_DIR)
	@GOOS=darwin GOARCH=arm64 go build -o $(GOBIN)/$(BINARY_NAME)-darwin-arm64 $(MAIN_PATH)
	@GOOS=darwin GOARCH=amd64 go build -o $(GOBIN)/$(BINARY_NAME)-darwin-amd64 $(MAIN_PATH)
	@echo "  >  完成"

## build-all: 构建所有平台版本
build-all: build-linux build-mac
	@echo "  >  所有平台构建完成"

## 运行:

## run: 运行应用程序
run: build
	@echo "  >  启动服务器..."
	@$(GOBIN)/$(BINARY_NAME)

## dev: 开发模式运行（使用 air 热重载）
dev:
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "  >  air 未安装，使用 go run..."; \
		go run $(MAIN_PATH); \
	fi

## 测试:

## test: 运行所有测试
test:
	@echo "  >  运行所有测试..."
	@go test -v ./...

## test-unit: 运行单元测试
test-unit:
	@echo "  >  运行单元测试..."
	@go test -v -short ./...

## test-integration: 运行集成测试
test-integration:
	@echo "  >  运行集成测试..."
	@./scripts/test-embedder-integration.sh
	@./scripts/test-retriever-integration.sh

## test-coverage: 生成测试覆盖率报告
test-coverage:
	@echo "  >  生成覆盖率报告..."
	@go test -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "  >  覆盖率报告: coverage.html"

## test-bench: 运行性能基准测试
test-bench:
	@echo "  >  运行基准测试..."
	@go test -bench=. -benchmem ./internal/rag/retriever/

## 代码质量:

## fmt: 格式化代码
fmt:
	@echo "  >  格式化代码..."
	@go fmt ./...
	@echo "  >  完成"

## lint: 运行代码检查
lint:
	@echo "  >  运行 linter..."
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run; \
	else \
		echo "  >  golangci-lint 未安装，使用 go vet..."; \
		go vet ./...; \
	fi

## vet: 运行 go vet
vet:
	@echo "  >  运行 go vet..."
	@go vet ./...

## 依赖管理:

## deps: 下载依赖
deps:
	@echo "  >  下载依赖..."
	@go mod download
	@go mod tidy
	@echo "  >  完成"

## deps-update: 更新依赖
deps-update:
	@echo "  >  更新依赖..."
	@go get -u ./...
	@go mod tidy
	@echo "  >  完成"

## 工具安装:

## install-tools: 安装开发工具
install-tools:
	@echo "  >  安装开发工具..."
	@go install github.com/air-verse/air@latest
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "  >  完成"

## 清理:

## clean: 清理构建文件
clean:
	@echo "  >  清理构建文件..."
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html
	@echo "  >  完成"

## clean-cache: 清理 Go 缓存
clean-cache:
	@echo "  >  清理 Go 缓存..."
	@go clean -cache -testcache -modcache
	@echo "  >  完成"

## Docker:

## docker-build: 构建 Docker 镜像
docker-build:
	@echo "  >  构建 Docker 镜像..."
	@docker build -t $(BINARY_NAME):latest .
	@echo "  >  完成"

## docker-run: 运行 Docker 容器
docker-run:
	@echo "  >  运行 Docker 容器..."
	@docker run -p 8001:8001 --env-file .env $(BINARY_NAME):latest

## 其他:

## version: 显示版本信息
version:
	@echo "  >  Go 版本:"
	@go version
	@echo "  >  项目: $(BINARY_NAME)"

## info: 显示项目信息
info:
	@echo "  >  项目信息:"
	@echo "     名称: $(BINARY_NAME)"
	@echo "     路径: $(GOBASE)"
	@echo "     输出: $(GOBIN)"
	@echo "     Go 版本: $(shell go version)"

## test-handler: 运行 Handler 测试
test-handler:
	@echo "  >  运行 Handler 测试..."
	@go test -v ./internal/api/handler/...

## test-handler-coverage: Handler 测试覆盖率
test-handler-coverage:
	@echo "  >  生成 Handler 覆盖率报告..."
	@go test -coverprofile=handler-coverage.out ./internal/api/handler/...
	@go tool cover -func=handler-coverage.out | grep total
	@go tool cover -html=handler-coverage.out -o handler-coverage.html
	@echo "  >  覆盖率报告: handler-coverage.html"

## test-api-integration: 运行 API 集成测试
test-api-integration:
	@echo "  >  运行 API 集成测试..."
	@go test -v ./internal/api/integration_test.go

## E2E 测试:

## test-e2e: 运行端到端测试
test-e2e:
	@echo "  >  运行 E2E 测试..."
	@if [ -z "$$OPENAI_API_KEY" ]; then \
		echo "  >  错误: OPENAI_API_KEY 未设置"; \
		exit 1; \
	fi
	@RUN_E2E_TESTS=1 go test -tags=e2e -v -timeout 15m ./tests/e2e/...

## test-blackbox: 运行黑盒测试
test-blackbox:
	@echo "  >  运行黑盒测试..."
	@go test -v ./tests/blackbox/...

## test-whitebox: 运行白盒测试
test-whitebox:
	@echo "  >  运行白盒测试..."
	@go test -v ./tests/whitebox/...

## test-all: 运行所有测试（包括 E2E）
test-all:
	@echo "  >  运行所有测试（包括 E2E）..."
	@if [ -z "$$OPENAI_API_KEY" ]; then \
		echo "  >  警告: OPENAI_API_KEY 未设置，跳过 E2E 测试"; \
		go test -v ./...; \
	else \
		RUN_E2E_TESTS=1 go test -tags=e2e -v -timeout 15m ./...; \
	fi

## bench: 运行性能基准测试
bench:
	@echo "  >  运行性能基准测试..."
	@if [ -z "$$OPENAI_API_KEY" ]; then \
		echo "  >  错误: OPENAI_API_KEY 未设置"; \
		exit 1; \
	fi
	@RUN_E2E_TESTS=1 go test -tags=e2e -bench=. -benchtime=3s ./tests/e2e/performance_test.go

## test-coverage-all: 生成完整覆盖率报告（包括 E2E）
test-coverage-all:
	@echo "  >  生成完整覆盖率报告..."
	@if [ -z "$$OPENAI_API_KEY" ]; then \
		echo "  >  警告: OPENAI_API_KEY 未设置，跳过 E2E 测试"; \
		go test -coverprofile=coverage.out ./...; \
	else \
		RUN_E2E_TESTS=1 go test -tags=e2e -coverprofile=coverage.out -timeout 15m ./...; \
	fi
	@go tool cover -html=coverage.out -o coverage.html
	@go tool cover -func=coverage.out | grep total
	@echo "  >  覆盖率报告: coverage.html"

## test-quick: 快速测试（排除 E2E 和集成测试）
test-quick:
	@echo "  >  运行快速测试..."
	@go test -short -v ./internal/...

## test-verbose: 详细输出测试
test-verbose:
	@echo "  >  运行详细测试..."
	@go test -v -race ./...

## test-clean: 清理测试缓存
test-clean:
	@echo "  >  清理测试缓存..."
	@go clean -testcache
	@echo "  >  完成"
