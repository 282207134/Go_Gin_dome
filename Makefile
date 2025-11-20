.PHONY: help install run build clean test

# 变量定义
APP_NAME=gin-app
MAIN_FILE=main.go
PORT=8080

# 帮助信息
help:
	@echo "=========================================="
	@echo "Gin 框架学习项目 - 项目命令"
	@echo "=========================================="
	@echo ""
	@echo "可用命令:"
	@echo ""
	@echo "  make install      - 安装依赖"
	@echo "  make run          - 运行应用（开发模式）"
	@echo "  make build        - 编译应用"
	@echo "  make clean        - 清理生成的文件"
	@echo "  make test         - 运行 API 测试"
	@echo "  make fmt          - 格式化代码"
	@echo "  make help         - 显示本帮助信息"
	@echo ""
	@echo "环境变量:"
	@echo ""
	@echo "  PORT=3000 make run     - 使用端口 3000 运行"
	@echo "  ENV=prod make run      - 生产模式运行"
	@echo "  DB_PATH=./data/app.db make run - 指定数据库路径"
	@echo ""

# 安装依赖
install:
	@echo "正在下载依赖..."
	go mod download
	@echo "依赖安装完成！"

# 运行应用
run:
	@echo "启动应用在端口 $(PORT)..."
	go run $(MAIN_FILE)

# 构建应用
build:
	@echo "编译应用..."
	go build -o $(APP_NAME) $(MAIN_FILE)
	@echo "编译完成！可执行文件: ./$(APP_NAME)"

# 构建 Linux 版本
build-linux:
	@echo "编译 Linux 版本..."
	GOOS=linux GOARCH=amd64 go build -o $(APP_NAME)-linux $(MAIN_FILE)
	@echo "编译完成！可执行文件: ./$(APP_NAME)-linux"

# 构建 Windows 版本
build-windows:
	@echo "编译 Windows 版本..."
	GOOS=windows GOARCH=amd64 go build -o $(APP_NAME).exe $(MAIN_FILE)
	@echo "编译完成！可执行文件: ./$(APP_NAME).exe"

# 构建 macOS 版本
build-darwin:
	@echo "编译 macOS 版本..."
	GOOS=darwin GOARCH=amd64 go build -o $(APP_NAME)-mac $(MAIN_FILE)
	@echo "编译完成！可执行文件: ./$(APP_NAME)-mac"

# 清理
clean:
	@echo "清理项目..."
	rm -f $(APP_NAME) $(APP_NAME)-linux $(APP_NAME).exe $(APP_NAME)-mac
	rm -f app.db
	rm -f example.db
	@echo "清理完成！"

# 代码格式化
fmt:
	@echo "格式化代码..."
	go fmt ./...
	@echo "格式化完成！"

# 运行 API 测试
test:
	@echo "运行 API 测试..."
	@if [ ! -f test_api.sh ]; then \
		echo "test_api.sh 文件不存在！"; \
		exit 1; \
	fi
	bash test_api.sh

# 查看项目结构
tree:
	@tree -I 'vendor|.git' -L 2

# 显示项目信息
info:
	@echo "=========================================="
	@echo "项目信息"
	@echo "=========================================="
	@echo "项目名称: Gin 框架学习项目"
	@echo "主文件: $(MAIN_FILE)"
	@echo "应用名: $(APP_NAME)"
	@echo "默认端口: $(PORT)"
	@echo ""
	@echo "快速开始:"
	@echo "  1. make install     - 安装依赖"
	@echo "  2. make run         - 运行应用"
	@echo "  3. 在另一个终端运行 make test - 测试 API"
	@echo ""
	@echo "文档:"
	@echo "  - README.md          - 项目总体说明"
	@echo "  - QUICK_START.md     - 快速开始指南"
	@echo "  - API_DOCS.md        - API 文档"
	@echo "  - LEARNING_GUIDE.md  - 学习指南"
	@echo "  - PROJECT_STRUCTURE.md - 项目结构详解"
	@echo ""

# 安装 Go 工具（可选）
install-tools:
	@echo "安装 golangci-lint..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "安装完成！"

# Lint 代码
lint:
	@echo "检查代码..."
	golangci-lint run ./...

# 开发模式（带 hot reload）
dev:
	@echo "检查 nodemon 是否安装..."
	@which nodemon > /dev/null || npm install -g nodemon
	nodemon --exec go run $(MAIN_FILE) --signal SIGTERM

# Docker 构建
docker-build:
	@echo "构建 Docker 镜像..."
	docker build -t $(APP_NAME):latest .
	@echo "Docker 镜像构建完成！"

# Docker 运行
docker-run:
	@echo "运行 Docker 容器..."
	docker run -p 8080:8080 $(APP_NAME):latest

# 显示最后的提示
.DEFAULT_GOAL := help

.SILENT: help info
