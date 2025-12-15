#!/bin/bash

# 分布式任务调度系统 - 停止脚本
# 适用于Linux/MacOS

echo "===================================="
echo " 停止分布式任务调度系统..."
echo "===================================="

# 停止后端服务
if [ -f "server/backend.pid" ]; then
    BACKEND_PID=$(cat server/backend.pid)
    if ps -p $BACKEND_PID > /dev/null 2>&1; then
        echo "🛑 停止后端服务 (PID: $BACKEND_PID)..."
        kill $BACKEND_PID
        rm server/backend.pid
    fi
fi

# 停止前端服务
if [ -f "server/web.pid" ]; then
    WEB_PID=$(cat server/web.pid)
    if ps -p $WEB_PID > /dev/null 2>&1; then
        echo "🛑 停止前端服务 (PID: $WEB_PID)..."
        kill $WEB_PID
        rm server/web.pid
    fi
fi

# 停止Docker服务
echo "🛑 停止基础设施服务..."
docker-compose down

echo ""
echo "✅ 系统已停止"

