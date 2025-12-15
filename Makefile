.PHONY: help start stop restart logs status clean build test docker-up docker-down init

# 默认目标
.DEFAULT_GOAL := help

# 颜色定义
YELLOW := \033[1;33m
GREEN := \033[0;32m
RED := \033[0;31m
NC := \033[0m

# 帮助信息
help: ## 显示帮助信息
	@echo "$(GREEN)=========================================$(NC)"
	@echo "$(GREEN)  分布式任务调度系统 - Makefile$(NC)"
	@echo "$(GREEN)=========================================$(NC)"
	@echo ""
	@echo "$(YELLOW)可用命令：$(NC)"
	@awk 'BEGIN {FS = ":.*##"; printf ""} /^[a-zA-Z_-]+:.*?##/ { printf "  $(GREEN)%-15s$(NC) %s\n", $$1, $$2 } /^##@/ { printf "\n$(YELLOW)%s$(NC)\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ 快速启动

start: docker-up init ## 🚀 一键启动所有服务
	@echo "$(GREEN)✓ 系统启动完成！$(NC)"
	@echo "$(YELLOW)请手动启动：$(NC)"
	@echo "  - 后端：cd server && make run"
	@echo "  - 前端：cd web && npm run dev"

quick-start: ## 🎯 超快速启动（使用启动脚本）
	@chmod +x start.sh
	@./start.sh

##@ Docker管理

docker-up: ## 启动所有Docker服务
	@echo "$(YELLOW)>> 启动Docker服务...$(NC)"
	@docker-compose up -d
	@echo "$(GREEN)✓ Docker服务已启动$(NC)"

docker-down: ## 停止所有Docker服务
	@echo "$(YELLOW)>> 停止Docker服务...$(NC)"
	@docker-compose down
	@echo "$(GREEN)✓ Docker服务已停止$(NC)"

docker-restart: docker-down docker-up ## 重启所有Docker服务

docker-ps: ## 查看Docker服务状态
	@docker-compose ps

docker-logs: ## 查看Docker服务日志
	@docker-compose logs -f

##@ 数据库管理

init: ## 初始化数据库
	@echo "$(YELLOW)>> 等待MySQL就绪...$(NC)"
	@sleep 5
	@echo "$(YELLOW)>> 初始化MySQL数据库...$(NC)"
	@docker exec -i scheduler-mysql mysql -uroot -p123456root distributed_scheduler < sql/init.sql
	@echo "$(GREEN)✓ 数据库初始化完成$(NC)"

db-backup: ## 备份MySQL数据库
	@mkdir -p backups
	@docker exec scheduler-mysql mysqldump -uroot -p123456root distributed_scheduler | gzip > backups/backup_$(shell date +%Y%m%d_%H%M%S).sql.gz
	@echo "$(GREEN)✓ 数据库备份完成$(NC)"

db-restore: ## 恢复MySQL数据库 (使用: make db-restore FILE=backup.sql.gz)
	@if [ -z "$(FILE)" ]; then \
		echo "$(RED)❌ 请指定备份文件：make db-restore FILE=backup.sql.gz$(NC)"; \
		exit 1; \
	fi
	@gunzip < $(FILE) | docker exec -i scheduler-mysql mysql -uroot -p123456root distributed_scheduler
	@echo "$(GREEN)✓ 数据库恢复完成$(NC)"

##@ 开发相关

dev-backend: ## 启动后端开发模式
	@cd server && make run

dev-frontend: ## 启动前端开发模式
	@cd web && npm run dev

build-backend: ## 构建后端
	@echo "$(YELLOW)>> 构建后端...$(NC)"
	@cd server && go mod tidy && go build -o bin/admin cmd/admin/main.go
	@echo "$(GREEN)✓ 后端构建完成$(NC)"

build-frontend: ## 构建前端
	@echo "$(YELLOW)>> 构建前端...$(NC)"
	@cd web && npm run build
	@echo "$(GREEN)✓ 前端构建完成$(NC)"

build: build-backend build-frontend ## 构建前后端

test: ## 运行测试
	@cd server && go test -v ./...

lint: ## 代码检查
	@cd server && golangci-lint run

##@ 监控管理

metrics: ## 查看Prometheus指标
	@curl -s http://localhost:8080/metrics | head -n 20
	@echo "..."
	@echo "$(YELLOW)完整指标：http://localhost:8080/metrics$(NC)"

health: ## 健康检查
	@echo "$(YELLOW)>> 检查服务健康状态...$(NC)"
	@echo -n "后端API: "
	@curl -sf http://localhost:8080/health && echo "$(GREEN)✓ 正常$(NC)" || echo "$(RED)✗ 异常$(NC)"
	@echo -n "Prometheus: "
	@curl -sf http://localhost:9090/-/healthy && echo "$(GREEN)✓ 正常$(NC)" || echo "$(RED)✗ 异常$(NC)"
	@echo -n "Grafana: "
	@curl -sf http://localhost:3001/api/health && echo "$(GREEN)✓ 正常$(NC)" || echo "$(RED)✗ 异常$(NC)"

grafana-dashboard: ## 打开Grafana Dashboard
	@echo "$(YELLOW)打开Grafana: http://localhost:3001$(NC)"
	@echo "$(YELLOW)用户名: admin, 密码: admin$(NC)"
	@open http://localhost:3001 2>/dev/null || xdg-open http://localhost:3001 2>/dev/null || echo "请手动打开: http://localhost:3001"

jaeger-ui: ## 打开Jaeger UI
	@echo "$(YELLOW)打开Jaeger: http://localhost:16686$(NC)"
	@open http://localhost:16686 2>/dev/null || xdg-open http://localhost:16686 2>/dev/null || echo "请手动打开: http://localhost:16686"

##@ 日志管理

logs-backend: ## 查看后端日志
	@tail -f server/logs/app.log

logs-mysql: ## 查看MySQL日志
	@docker logs -f scheduler-mysql

logs-kafka: ## 查看Kafka日志
	@docker logs -f scheduler-kafka

logs-clickhouse: ## 查看ClickHouse日志
	@docker logs -f scheduler-clickhouse

##@ 清理

clean: ## 清理编译产物
	@echo "$(YELLOW)>> 清理编译产物...$(NC)"
	@rm -rf server/bin
	@rm -rf web/dist
	@echo "$(GREEN)✓ 清理完成$(NC)"

clean-docker: docker-down ## 清理Docker容器和网络
	@echo "$(YELLOW)>> 清理Docker资源...$(NC)"
	@docker-compose down -v
	@echo "$(GREEN)✓ Docker资源清理完成$(NC)"

clean-all: clean clean-docker ## 清理所有资源
	@echo "$(GREEN)✓ 所有资源清理完成$(NC)"

##@ 部署

deploy-dev: ## 部署到开发环境
	@echo "$(YELLOW)>> 部署到开发环境...$(NC)"
	@make build
	@echo "$(GREEN)✓ 开发环境部署完成$(NC)"

deploy-prod: ## 部署到生产环境
	@echo "$(RED)⚠ 生产环境部署请参考DEPLOYMENT.md$(NC)"

##@ 工具

kafka-topics: ## 列出Kafka主题
	@docker exec scheduler-kafka kafka-topics --list --bootstrap-server localhost:9092

kafka-create-topics: ## 创建Kafka主题
	@echo "$(YELLOW)>> 创建Kafka主题...$(NC)"
	@docker exec scheduler-kafka kafka-topics --create --if-not-exists --bootstrap-server localhost:9092 --topic task.trigger --partitions 3 --replication-factor 1
	@docker exec scheduler-kafka kafka-topics --create --if-not-exists --bootstrap-server localhost:9092 --topic task.result --partitions 3 --replication-factor 1
	@docker exec scheduler-kafka kafka-topics --create --if-not-exists --bootstrap-server localhost:9092 --topic task.log --partitions 3 --replication-factor 1
	@docker exec scheduler-kafka kafka-topics --create --if-not-exists --bootstrap-server localhost:9092 --topic task.alarm --partitions 3 --replication-factor 1
	@docker exec scheduler-kafka kafka-topics --create --if-not-exists --bootstrap-server localhost:9092 --topic task.instance.archive --partitions 3 --replication-factor 1
	@echo "$(GREEN)✓ Kafka主题创建完成$(NC)"

clickhouse-cli: ## 连接ClickHouse CLI
	@docker exec -it scheduler-clickhouse clickhouse-client

mysql-cli: ## 连接MySQL CLI
	@docker exec -it scheduler-mysql mysql -uroot -p123456root distributed_scheduler

redis-cli: ## 连接Redis CLI
	@docker exec -it scheduler-redis redis-cli

##@ 信息

info: ## 显示系统信息
	@echo "$(GREEN)=========================================$(NC)"
	@echo "$(GREEN)  系统信息$(NC)"
	@echo "$(GREEN)=========================================$(NC)"
	@echo ""
	@echo "$(YELLOW)访问地址：$(NC)"
	@echo "  - 前端系统：    http://localhost:3000"
	@echo "  - 后端API：     http://localhost:8080"
	@echo "  - Grafana：     http://localhost:3001"
	@echo "  - Jaeger：      http://localhost:16686"
	@echo "  - Prometheus：  http://localhost:9090"
	@echo ""
	@echo "$(YELLOW)Docker服务：$(NC)"
	@docker-compose ps --format "table {{.Name}}\t{{.Status}}\t{{.Ports}}" 2>/dev/null || echo "Docker服务未启动"
	@echo ""
	@echo "$(YELLOW)文档：$(NC)"
	@echo "  - 项目文档：README.md"
	@echo "  - 技术架构：ARCHITECTURE.md"
	@echo "  - 部署指南：DEPLOYMENT.md"

version: ## 显示版本信息
	@echo "分布式任务调度系统 v1.0.0"
	@echo "Go版本: $$(go version 2>/dev/null || echo '未安装')"
	@echo "Node版本: $$(node --version 2>/dev/null || echo '未安装')"
	@echo "Docker版本: $$(docker --version 2>/dev/null || echo '未安装')"

