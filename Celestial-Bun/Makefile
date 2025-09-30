# 赛博算命系统 Makefile
.PHONY: help build run-ego run-cobra test clean docker-build docker-run

# 变量定义
APP_NAME := celestial-bun
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "v1.0.0")
BUILD_TIME := $(shell date '+%Y-%m-%d %H:%M:%S')
GIT_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Go构建参数
LDFLAGS := -X main.Version=$(VERSION) -X 'main.BuildTime=$(BUILD_TIME)' -X main.GitCommit=$(GIT_COMMIT)
GOFLAGS := -ldflags "$(LDFLAGS)"

# 默认目标
help: ## 显示帮助信息
	@echo "赛博算命系统 - Makefile 帮助"
	@echo ""
	@echo "可用命令:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# 构建相关
build: ## 构建所有版本
	@echo "🔨 构建 Cobra CLI 版本..."
	go build $(GOFLAGS) -o bin/$(APP_NAME)-cli cmd/celestial-bun/*.go
	
	@echo "🔨 构建 Ego 服务版本..."
	go build $(GOFLAGS) -o bin/$(APP_NAME)-ego cmd/ego-server/*.go
	
	@echo "✅ 构建完成"

build-cli: ## 构建 Cobra CLI 版本
	@echo "🔨 构建 Cobra CLI 版本..."
	go build $(GOFLAGS) -o bin/$(APP_NAME)-cli cmd/celestial-bun/*.go
	@echo "✅ CLI 版本构建完成"

build-ego: ## 构建 Ego 服务版本  
	@echo "🔨 构建 Ego 服务版本..."
	go build $(GOFLAGS) -o bin/$(APP_NAME)-ego cmd/ego-server/*.go
	@echo "✅ Ego 版本构建完成"

# 运行相关
run-ego: build-ego ## 运行 Ego 服务版本
	@echo "🚀 启动 Ego 服务版本..."
	EGO_CONFIG_PATH=config/config.toml ./bin/$(APP_NAME)-ego

run-cobra: build-cli ## 运行 Cobra CLI 版本服务器
	@echo "🚀 启动 Cobra CLI 服务器..."
	./bin/$(APP_NAME)-cli server --api-key "${OPENAI_API_KEY}"

# 开发相关
dev-ego: ## 开发模式运行 Ego 版本
	@echo "🔧 开发模式启动 Ego 版本..."
	EGO_CONFIG_PATH=config/config.toml go run cmd/ego-server/*.go

dev-cobra: ## 开发模式运行 Cobra 版本
	@echo "🔧 开发模式启动 Cobra 版本..."
	go run cmd/celestial-bun/*.go server --debug

# 测试相关
test: ## 运行测试
	@echo "🧪 运行测试..."
	go test -v ./...

test-coverage: ## 运行测试并生成覆盖率报告
	@echo "📊 生成覆盖率报告..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "覆盖率报告已生成: coverage.html"

# 工具相关
fmt: ## 格式化代码
	@echo "🎨 格式化代码..."
	go fmt ./...

vet: ## 代码检查
	@echo "🔍 代码检查..."
	go vet ./...

mod-tidy: ## 整理依赖
	@echo "📦 整理依赖..."
	go mod tidy

# 清理相关
clean: ## 清理构建文件
	@echo "🧹 清理构建文件..."
	rm -rf bin/
	rm -rf build/
	rm -f coverage.out coverage.html
	rm -f *.db
	@echo "✅ 清理完成"

# Docker相关
docker-build: ## 构建Docker镜像
	@echo "🐳 构建Docker镜像..."
	docker build -t $(APP_NAME):$(VERSION) .

docker-run: ## 运行Docker容器
	@echo "🐳 运行Docker容器..."
	docker run -p 8080:8080 -e OPENAI_API_KEY="${OPENAI_API_KEY}" $(APP_NAME):$(VERSION)

# 演示相关
demo-cli: build-cli ## 运行CLI演示
	@echo "🎭 CLI功能演示..."
	@./demo.sh || echo "请先构建CLI版本: make build-cli"

demo-calculate: build-cli ## 演示八字计算
	@echo "🎯 八字计算演示..."
	./bin/$(APP_NAME)-cli calculate "1990-05-15 14:30"

demo-server: ## 演示服务器启动
	@echo "🌐 服务器演示..."
	./bin/$(APP_NAME)-cli server --api-key "demo-key" --port 8081 &
	@sleep 2
	@echo "📡 测试健康检查..."
	curl -s http://localhost:8081/health | jq . || echo "服务器启动中..."
	@echo "停止演示服务器..."
	@pkill -f "$(APP_NAME)-cli" || true

# 部署相关
install: build ## 安装到系统
	@echo "📥 安装到系统..."
	sudo cp bin/$(APP_NAME)-cli /usr/local/bin/
	sudo cp bin/$(APP_NAME)-ego /usr/local/bin/
	@echo "✅ 安装完成"

# 开发工具
deps: ## 安装开发依赖
	@echo "📚 安装开发工具..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/air-verse/air@latest
	@echo "✅ 开发工具安装完成"

lint: ## 代码质量检查
	@echo "🔎 代码质量检查..."
	golangci-lint run

watch: ## 监听文件变化自动重启
	@echo "👀 监听文件变化..."
	air -c .air.toml

# 信息相关
info: ## 显示项目信息
	@echo "📋 项目信息:"
	@echo "  名称:      $(APP_NAME)"
	@echo "  版本:      $(VERSION)"
	@echo "  构建时间:  $(BUILD_TIME)"
	@echo "  Git提交:   $(GIT_COMMIT)"
	@echo "  Go版本:    $(shell go version)"

# 创建目录
bin:
	mkdir -p bin