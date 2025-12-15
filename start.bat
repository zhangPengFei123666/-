@echo off
chcp 65001 >nul
:: 分布式任务调度系统 - Windows启动脚本

echo ====================================
echo  分布式任务调度系统启动中...
echo ====================================
echo.

:: 检查Docker是否安装
docker --version >nul 2>&1
if %errorlevel% neq 0 (
    echo ❌ Docker未安装，请先安装Docker Desktop
    pause
    exit /b 1
)

docker-compose --version >nul 2>&1
if %errorlevel% neq 0 (
    echo ❌ Docker Compose未安装，请先安装Docker Compose
    pause
    exit /b 1
)

:: 创建必要的目录
echo 📁 创建必要的目录...
if not exist "server\logs" mkdir server\logs
if not exist "server\bin" mkdir server\bin

:: 启动基础设施服务
echo 🚀 启动基础设施服务 (MySQL, Redis, Kafka, ClickHouse, Jaeger, Prometheus, Grafana)...
docker-compose up -d

:: 等待服务启动
echo ⏳ 等待服务启动 (约30秒)...
timeout /t 30 /nobreak >nul

:: 检查服务健康状态
echo 🏥 检查服务健康状态...
docker-compose ps

:: 编译Go后端
echo 🔨 编译Go后端...
cd server
go mod tidy
go build -o bin\scheduler.exe cmd\admin\main.go
cd ..

:: 启动后端服务
echo 🚀 启动后端服务...
start /b cmd /c "cd server && bin\scheduler.exe > logs\app.log 2>&1"

:: 等待后端启动
echo ⏳ 等待后端服务启动...
timeout /t 5 /nobreak >nul

:: 安装并启动前端
echo 🚀 启动前端服务...
cd web
if not exist "node_modules" (
    echo 📦 安装前端依赖...
    call npm install
)
start /b cmd /c "npm run dev > ..\server\logs\web.log 2>&1"
cd ..

echo.
echo ====================================
echo ✅ 系统启动完成！
echo ====================================
echo.
echo 📊 访问地址：
echo   前端界面:    http://localhost:3000
echo   后端API:     http://localhost:8080
echo   Grafana:     http://localhost:3001 (admin/admin)
echo   Jaeger:      http://localhost:16686
echo   Prometheus:  http://localhost:9090
echo.
echo 📝 默认账号：
echo   用户名: admin
echo   密码:   admin123
echo.
echo 🛑 停止系统：
echo   stop.bat
echo.
echo 📖 查看日志：
echo   type server\logs\app.log
echo   type server\logs\web.log
echo.
pause

