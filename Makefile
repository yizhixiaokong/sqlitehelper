# SQLiteHelper Makefile

BINARY_NAME=sqlitehelper
BUILD_DIR=bin

ARM64_CC ?= aarch64-linux-gnu-gcc

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Build flags
GO_ENV := CGO_ENABLED=1 GOOS=linux GOPROXY="https://goproxy.cn,direct"
# GO_ENV := CGO_ENABLED=1 GOOS=linux CC="zig cc" CXX="zig cc"  GOPROXY="https://goproxy.cn,direct"
# GO_ENV := CGO_ENABLED=1 GOOS=linux CC="zig cc -target x86_64-linux-gnu.2.17" CXX="zig c++ -target x86_64-linux-gnu.2.17"  GOPROXY="https://goproxy.cn,direct"
LDFLAGS=-ldflags "-s -w"

.PHONY: all build clean test deps main help dev-cli run-server run-client-example dev-server arm64 install

# Default target
all: clean deps test build

# Build all binaries
build: main
	@echo "二进制文件构建成功！"

# Create bin directory
$(BUILD_DIR):
	mkdir -p $(BUILD_DIR)

# Build main entry point
main: $(BUILD_DIR)
	@echo "正在构建 sqlitehelper..."
	$(GO_ENV) $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) .

# Run tests
test:
	@echo "正在运行测试..."
	$(GOTEST) -v ./...

# Clean build artifacts
clean:
	@echo "正在清理..."
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)

# Download dependencies
deps:
	@echo "正在下载依赖..."
	$(GOMOD) download
	$(GOMOD) tidy

# Run server in development mode
run-server:
	@echo "正在运行服务器..."
	$(GOCMD) run . server --port 8080

# Run client example
run-client-example:
	@echo "正在运行客户端示例..."
	$(GOCMD) run ./examples/client_example.go

# Development mode - run server directly
dev-server:
	$(GOCMD) run . server --port 8080

# Development mode - run client directly  
dev-cli:
	$(GOCMD) run . cli --server http://localhost:8080 --db ./test.db --sql "SELECT 1"

# ARM64 build
arm64:
	export GOARCH=arm64 CC=$(ARM64_CC) && $(MAKE) build

# Install binaries to GOPATH/bin
install: build
	@echo "正在安装二进制文件..."
	cp $(BUILD_DIR)/$(BINARY_NAME) $(GOPATH)/bin/

# Show help
help:
	@echo "SQLiteHelper 构建系统"
	@echo "===================="
	@echo ""
	@echo "可用目标:"
	@echo "  all              - 清理、下载依赖、测试并构建所有内容"
	@echo "  build            - 构建 sqlitehelper 二进制文件"
	@echo "  main             - 构建主二进制文件"
	@echo "  test             - 运行所有测试"
	@echo "  clean            - 删除构建产物"
	@echo "  deps             - 下载和整理依赖"
	@echo "  run-server       - 在开发模式下运行服务器"
	@echo "  run-client-example - 运行客户端示例"
	@echo "  dev-server       - 直接使用 go run 运行服务器"
	@echo "  dev-cli          - 直接使用 go run 运行 CLI"
	@echo "  arm64            - 为 ARM64 架构构建"
	@echo "  install          - 将二进制文件安装到 GOPATH/bin"
	@echo "  help             - 显示此帮助信息"
	@echo ""
	@echo "使用示例:"
	@echo "  make build                    # 构建二进制文件"
	@echo "  make run-server              # 在开发模式下运行服务器"
	@echo "  ./bin/sqlitehelper server --port 8080    # 运行构建的服务器"
	@echo "  ./bin/sqlitehelper cli --db test.db --sql \"SELECT * FROM users\""
