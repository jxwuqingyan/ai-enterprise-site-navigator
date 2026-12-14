# 企业站点导航服务 - Makefile

# 变量定义
BINARY_NAME=navigator
MAIN_PATH=cmd/server/main.go
BUILD_DIR=build
DATA_DIR=data
WEB_DIR=internal/static/web
FRONTEND_DIR=frontend
# 构建缓存上限：default builder（docker compose build）与多架构 builder 分开控制
BUILD_CACHE_LIMIT=8GB
BUILDKIT_CACHE_LIMIT=5GB

# 默认目标
.PHONY: help
help: ## 显示帮助信息
	@echo "企业站点导航服务 - 可用命令:"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

# 容器相关
.PHONY: deploy
deploy: ## 构建镜像并重启服务（自动清理旧镜像，并限制构建缓存上限）
	docker compose up -d --build
	@echo "清理被顶掉的旧镜像..."
	@docker image prune -f --filter "label=org.opencontainers.image.title=enterprise-site-navigator" > /dev/null
	@echo "收敛构建缓存至 $(BUILD_CACHE_LIMIT)..."
	@docker builder prune -f --max-used-space $(BUILD_CACHE_LIMIT) > /dev/null 2>&1 || true
	@docker compose ps --format "table {{.Name}}\t{{.Image}}\t{{.Status}}"

.PHONY: image-prune
image-prune: ## 清理本项目悬空镜像（每次重建 tag 都会产生一个）
	docker image prune -f --filter "label=org.opencontainers.image.title=enterprise-site-navigator"

.PHONY: cache-prune
cache-prune: ## 把构建缓存收敛到上限（默认 8GB，保留最近使用的层）
	docker builder prune -f --max-used-space $(BUILD_CACHE_LIMIT)
	@docker buildx prune -f --builder multiarch-builder --max-used-space $(BUILDKIT_CACHE_LIMIT) 2>/dev/null || true
	@docker system df

.PHONY: docker-spaces
docker-spaces: ## 查看 Docker 磁盘占用
	docker system df

# 前端相关命令
.PHONY: web-install
web-install: ## 安装前端依赖
	@echo "安装前端依赖..."
	@cd $(FRONTEND_DIR) && npm install

.PHONY: web-dev
web-dev: ## 启动前端开发服务器 (需同时运行 make dev)
	@echo "启动前端开发服务器..."
	@cd $(FRONTEND_DIR) && npm run dev

.PHONY: web-build
web-build: ## 构建前端并输出到 Go 嵌入目录
	@echo "构建前端..."
	@cd $(FRONTEND_DIR) && npm run build
	@echo "前端构建完成: $(WEB_DIR)"

# 开发相关命令
.PHONY: dev
dev: ## 启动开发服务器 (使用已构建的前端资源)
	@echo "启动开发服务器..."
	@go run $(MAIN_PATH)

.PHONY: build
build: web-build ## 构建前端并编译应用程序
	@echo "编译应用程序..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)
	@echo "编译完成: $(BUILD_DIR)/$(BINARY_NAME)"

.PHONY: build-linux
build-linux: ## 编译Linux版本
	@echo "编译Linux版本..."
	@mkdir -p $(BUILD_DIR)
	@GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-linux $(MAIN_PATH)
	@echo "编译完成: $(BUILD_DIR)/$(BINARY_NAME)-linux"

.PHONY: build-windows
build-windows: ## 编译Windows版本
	@echo "编译Windows版本..."
	@mkdir -p $(BUILD_DIR)
	@GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME).exe $(MAIN_PATH)
	@echo "编译完成: $(BUILD_DIR)/$(BINARY_NAME).exe"

.PHONY: build-all
build-all: build build-linux build-windows ## 编译所有平台版本

# 生产环境命令

# 代码质量
.PHONY: fmt
fmt: ## 格式化代码
	@echo "格式化代码..."
	@go fmt ./...

.PHONY: vet
vet: ## 代码静态检查
	@echo "运行代码静态检查..."
	@go vet ./...

.PHONY: lint
lint: ## 运行linter (需要安装golangci-lint)
	@echo "运行linter..."
	@golangci-lint run

# 依赖管理
.PHONY: deps
deps: ## 下载依赖
	@echo "下载依赖..."
	@go mod download

.PHONY: deps-update
deps-update: ## 更新依赖
	@echo "更新依赖..."
	@go mod tidy

# 清理
.PHONY: clean
clean: ## 清理构建文件
	@echo "清理构建文件..."
	@rm -rf $(BUILD_DIR)
	@echo "清理完成"

.PHONY: clean-data
clean-data: ## 清理数据库文件 (谨慎使用!)
	@echo "警告: 这将删除所有数据库文件!"
	@read -p "确定要继续吗? [y/N] " -n 1 -r; \
	if [[ $$REPLY =~ ^[Yy]$$ ]]; then \
		echo ""; \
		rm -rf $(DATA_DIR); \
		echo "数据库文件已删除"; \
	else \
		echo ""; \
		echo "操作已取消"; \
	fi

# Docker相关
.PHONY: docker-build docker-run docker-dev docker-prod docker-monitoring docker-full docker-stop docker-clean docker-logs docker-backup
docker-build: ## 构建Docker镜像
	@echo "构建Docker镜像..."
	@docker build -t enterprise-site-navigator .

docker-run: ## 运行Docker容器
	@echo "运行Docker容器..."
	@docker run -p 8080:8080 -v $(PWD)/data:/app/data enterprise-site-navigator

docker-dev: ## 启动开发环境
	@echo "启动Docker开发环境..."
	@./scripts/deploy.sh dev

docker-prod: ## 启动生产环境
	@echo "启动Docker生产环境..."
	@./scripts/deploy.sh prod

docker-monitoring: ## 启动监控服务
	@echo "启动Docker监控服务..."
	@./scripts/deploy.sh monitoring

docker-full: ## 启动完整服务栈
	@echo "启动完整Docker服务栈..."
	@./scripts/deploy.sh full

docker-stop: ## 停止Docker服务
	@echo "停止Docker服务..."
	@./scripts/deploy.sh stop

docker-clean: ## 清理Docker资源
	@echo "清理Docker资源..."
	@./scripts/deploy.sh clean

docker-logs: ## 查看Docker日志
	@echo "查看Docker日志..."
	@./scripts/deploy.sh logs

docker-backup: ## 执行Docker备份
	@echo "执行Docker备份..."
	@./scripts/deploy.sh backup

# 部署相关
.PHONY: install
install: build ## 安装到系统
	@echo "安装应用程序..."
	@sudo cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/
	@echo "安装完成: /usr/local/bin/$(BINARY_NAME)"

.PHONY: uninstall
uninstall: ## 从系统卸载
	@echo "卸载应用程序..."
	@sudo rm -f /usr/local/bin/$(BINARY_NAME)
	@echo "卸载完成"

# 开发工具
.PHONY: setup-dev
setup-dev: ## 设置开发环境
	@echo "设置开发环境..."
	@go install github.com/cosmtrek/air@latest
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "开发环境设置完成"

.PHONY: dev-watch
dev-watch: ## 启动热重载开发服务器 (需要air)
	@echo "启动热重载开发服务器..."
	@air

# 数据库相关
.PHONY: db-migrate db-reset db-backup db-status db-stats db-rollback
db-migrate: ## 运行数据库迁移
	@echo "运行数据库迁移..."
	@go run cmd/dbmanager/main.go -action=migrate

db-reset: ## 重置数据库 (仅开发环境)
	@echo "重置数据库..."
	@go run cmd/dbmanager/main.go -action=reset

db-backup: ## 备份数据库
	@echo "备份数据库..."
	@go run cmd/dbmanager/main.go -action=backup

db-status: ## 查看迁移状态
	@echo "查看迁移状态..."
	@go run cmd/dbmanager/main.go -action=status

db-stats: ## 查看数据库统计信息
	@echo "查看数据库统计..."
	@go run cmd/dbmanager/main.go -action=stats

db-rollback: ## 回滚迁移 (需要指定版本: make db-rollback VERSION=xxx)
	@if [ -z "$(VERSION)" ]; then \
		echo "错误: 请指定版本号，例如: make db-rollback VERSION=002_add_indexes"; \
		exit 1; \
	fi
	@echo "回滚迁移版本: $(VERSION)"
	@go run cmd/dbmanager/main.go -action=rollback -version=$(VERSION)

# 传统数据库备份 (保持向后兼容)
.PHONY: db-backup-legacy
db-backup-legacy: ## 传统方式备份数据库
	@echo "备份数据库..."
	@mkdir -p backups
	@cp $(DATA_DIR)/navigator.db backups/navigator-$(shell date +%Y%m%d-%H%M%S).db
	@echo "数据库备份完成"

.PHONY: db-restore
db-restore: ## 恢复数据库 (需要指定备份文件)
	@echo "恢复数据库..."
	@if [ -z "$(BACKUP)" ]; then \
		echo "错误: 请指定备份文件, 例如: make db-restore BACKUP=backups/navigator-20240101-120000.db"; \
		exit 1; \
	fi
	@mkdir -p $(DATA_DIR)
	@cp $(BACKUP) $(DATA_DIR)/navigator.db
	@echo "数据库恢复完成"

# 版本信息
.PHONY: version
version: ## 显示版本信息
	@echo "企业站点导航服务"
	@echo "Go版本: $(shell go version)"
	@echo "构建时间: $(shell date)"

# 快速启动
.PHONY: quick-start
quick-start: deps build ## 快速启动 (下载依赖 + 编译 + 运行)
	@echo "快速启动应用程序..."
	@./$(BUILD_DIR)/$(BINARY_NAME)