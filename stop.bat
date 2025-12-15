@echo off
chcp 65001 >nul
:: 分布式任务调度系统 - Windows停止脚本

echo ====================================
echo  停止分布式任务调度系统...
echo ====================================
echo.

:: 停止后端服务（通过端口找进程）
echo 🛑 停止后端服务...
for /f "tokens=5" %%a in ('netstat -aon ^| findstr :8080 ^| findstr LISTENING') do (
    taskkill /F /PID %%a >nul 2>&1
)

:: 停止前端服务（通过端口找进程）
echo 🛑 停止前端服务...
for /f "tokens=5" %%a in ('netstat -aon ^| findstr :3000 ^| findstr LISTENING') do (
    taskkill /F /PID %%a >nul 2>&1
)

:: 停止Node进程
taskkill /F /IM node.exe >nul 2>&1

:: 停止Docker服务
echo 🛑 停止基础设施服务...
docker-compose down

echo.
echo ✅ 系统已停止
pause

