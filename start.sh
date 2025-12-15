#!/bin/bash

# 分布式任务调度系统 - 一键启动脚本
# 适用于Linux/MacOS

set -e

echo "===================================="
echo " 分布式任务调度系统启动中..."
echo "===================================="

# 检查Docker是否安装
if ! command -v docker &> /dev/null; then
    echo "❌ Docker未安装，请先安装Docker"
    exit 1
fi

if ! command -v docker-compose &> /dev/null && ! command -v docker &> /dev/null; then
    echo "❌ Docker Compose未安装，请先安装Docker Compose"
    exit 1
fi

# 检查端口占用
check_port() {
    local port=$1
    local service=$2
    if lsof -Pi :$port -sTCP:LISTEN -t >/dev/null 2>&1 ; then
        echo "⚠️  警告: 端口 $port ($service) 已被占用"
        read -p "是否继续启动？(y/n) " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            exit 1
        fi
    fi
}

echo "📋 检查端口占用..."
check_port 3000 "前端"
check_port 8080 "后端"
check_port 3306 "MySQL"
check_port 6379 "Redis"
check_port 9092 "Kafka"
check_port 8123 "ClickHouse"
check_port 16686 "Jaeger"
check_port 9090 "Prometheus"
check_port 3001 "Grafana"

# 创建必要的目录
echo "📁 创建必要的目录..."
mkdir -p server/logs
mkdir -p server/bin

# 启动基础设施服务
echo "🚀 启动基础设施服务 (MySQL, Redis, Kafka, ClickHouse, Jaeger, Prometheus, Grafana)..."
docker-compose up -d

# 等待服务启动
echo "⏳ 等待服务启动 (约30秒)..."
sleep 30

# 检查服务健康状态
echo "🏥 检查服务健康状态..."
docker-compose ps

# 编译Go后端
echo "🔨 编译Go后端..."
cd server
go mod tidy
go build -o bin/scheduler cmd/admin/main.go
cd ..

# 启动后端服务
echo "🚀 启动后端服务..."
cd server
nohup ./bin/scheduler > logs/app.log 2>&1 &
BACKEND_PID=$!
echo "后端服务已启动，PID: $BACKEND_PID"
cd ..

# 等待后端启动
echo "⏳ 等待后端服务启动..."
sleep 5

# 安装并启动前端
echo "🚀 启动前端服务..."
cd web
if [ ! -d "node_modules" ]; then
    echo "📦 安装前端依赖..."
    npm install
fi
nohup npm run dev > ../server/logs/web.log 2>&1 &
WEB_PID=$!
echo "前端服务已启动，PID: $WEB_PID"
cd ..

# 保存PID到文件
echo $BACKEND_PID > server/backend.pid
echo $WEB_PID > server/web.pid

echo ""
echo "===================================="
echo "✅ 系统启动完成！"
echo "===================================="
echo ""
echo "📊 访问地址："
echo "  前端界面:    http://localhost:3000"
echo "  后端API:     http://localhost:8080"
echo "  Grafana:     http://localhost:3001 (admin/admin)"
echo "  Jaeger:      http://localhost:16686"
echo "  Prometheus:  http://localhost:9090"
echo ""
echo "📝 默认账号："
echo "  用户名: admin"
echo "  密码:   admin123"
echo ""
echo "🛑 停止系统："
echo "  ./stop.sh"
echo ""
echo "📖 查看日志："
echo "  后端日志: tail -f server/logs/app.log"
echo "  前端日志: tail -f server/logs/web.log"
echo ""
