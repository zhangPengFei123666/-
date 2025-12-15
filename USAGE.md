# 使用文档

## 📦 快速开始

### 1. 环境要求

- **Go**: 1.21+
- **Node.js**: 18+
- **Docker**: 20.10+
- **Docker Compose**: 2.0+

### 2. 一键启动

#### Linux/MacOS

```bash
# 给脚本添加执行权限
chmod +x start.sh stop.sh

# 启动系统
./start.sh

# 停止系统
./stop.sh
```

#### Windows

```bash
# 启动系统
start.bat

# 停止系统
stop.bat
```

### 3. 访问系统

启动完成后，可以访问以下服务：

| 服务 | 地址 | 说明 |
|------|------|------|
| 前端界面 | http://localhost:3000 | 任务管理界面 |
| 后端API | http://localhost:8080 | RESTful API |
| Grafana | http://localhost:3001 | 监控大屏 (admin/admin) |
| Jaeger | http://localhost:16686 | 链路追踪 |
| Prometheus | http://localhost:9090 | 指标查询 |

**默认账号:**
- 用户名: `admin`
- 密码: `admin123`

## 🔧 配置说明

### 后端配置 (server/config.yaml)

```yaml
# 启用/禁用各个组件
tracing:
  enable: true                      # 链路追踪
  
kafka:
  enable: true                      # 消息队列
  
clickhouse:
  enable: true                      # 数据分析
```

**关键配置项：**

1. **MySQL配置**: 修改 `mysql.host` 和密码
2. **Redis配置**: 修改 `redis.host` 
3. **Kafka配置**: 修改 `kafka.brokers`
4. **ClickHouse配置**: 修改 `clickhouse.host`

### 环境变量覆盖

可以通过环境变量覆盖配置：

```bash
export MYSQL_HOST=10.0.0.1
export MYSQL_PORT=3306
export REDIS_HOST=10.0.0.2
```

## 📊 监控和追踪

### 1. Grafana仪表盘

访问 http://localhost:3001，使用 `admin/admin` 登录

已预配置的仪表盘：
- **Scheduler Overview**: 任务调度总览
- **Task Execution**: 任务执行详情
- **System Metrics**: 系统指标

### 2. Jaeger链路追踪

访问 http://localhost:16686

可以追踪的链路：
- HTTP请求链路
- 任务调度链路
- 数据库查询链路
- Redis操作链路
- Kafka消息链路

### 3. Prometheus指标

访问 http://localhost:9090

**核心指标：**

```promql
# 任务执行成功率
sum(rate(scheduler_task_execution_total{status="success"}[5m])) 
/ 
sum(rate(scheduler_task_execution_total[5m]))

# 任务执行耗时P95
histogram_quantile(0.95, rate(scheduler_task_execution_duration_seconds_bucket[5m]))

# 在线执行器数量
scheduler_executor_total{status="online"}
```

## 🗄️ 数据管理

### ClickHouse数据查询

```bash
# 进入ClickHouse容器
docker exec -it scheduler-clickhouse clickhouse-client

# 查询任务执行历史
SELECT 
    task_id,
    toDate(trigger_time) as date,
    count() as total,
    countIf(status = 3) as success,
    countIf(status = 4) as failed,
    avg(duration) as avg_duration
FROM task_instance_history
WHERE trigger_time >= today() - 7
GROUP BY task_id, date
ORDER BY date DESC, total DESC
LIMIT 20;

# 查询慢任务
SELECT 
    task_id,
    trigger_time,
    duration,
    executor_handler
FROM task_instance_history
WHERE trigger_time >= today() - 1
ORDER BY duration DESC
LIMIT 10;
```

### MySQL数据备份

```bash
# 备份数据库
docker exec scheduler-mysql mysqldump -u root -p123456root distributed_scheduler > backup.sql

# 恢复数据库
docker exec -i scheduler-mysql mysql -u root -p123456root distributed_scheduler < backup.sql
```

## 🚀 任务开发

### 1. 创建任务

在前端界面创建任务，或通过API：

```bash
curl -X POST http://localhost:8080/api/v1/task \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "name": "测试任务",
    "group_id": 1,
    "cron": "0 */5 * * * *",
    "executor_handler": "demoHandler",
    "executor_param": "test",
    "route_strategy": "ROUND_ROBIN",
    "status": 1
  }'
```

### 2. Cron表达式

支持秒级Cron表达式（6位）：

```
秒 分 时 日 月 周

示例：
0 0 * * * *     # 每小时执行
0 */5 * * * *   # 每5分钟执行
0 0 9 * * *     # 每天9点执行
0 0 0 * * 1     # 每周一0点执行
```

### 3. 执行器开发

执行器需要实现以下接口：

```go
type TaskHandler interface {
    Execute(ctx context.Context, param string) (string, error)
}
```

## 🔍 日志查看

### 应用日志

```bash
# 后端日志
tail -f server/logs/app.log

# 前端日志  
tail -f server/logs/web.log

# Docker服务日志
docker-compose logs -f
docker-compose logs -f mysql
docker-compose logs -f kafka
```

### 任务执行日志

在前端界面 "执行记录" 页面查看，或通过API：

```bash
curl http://localhost:8080/api/v1/instance/{id}/logs \
  -H "Authorization: Bearer <token>"
```

## 🐛 故障排查

### 1. Docker服务启动失败

```bash
# 查看服务状态
docker-compose ps

# 查看服务日志
docker-compose logs <service-name>

# 重启服务
docker-compose restart <service-name>

# 完全重建
docker-compose down
docker-compose up -d --force-recreate
```

### 2. 端口被占用

修改 `docker-compose.yml` 中的端口映射：

```yaml
ports:
  - "8081:8080"  # 将8080改为8081
```

### 3. Kafka连接失败

检查Kafka是否启动：

```bash
docker exec -it scheduler-kafka kafka-topics --list --bootstrap-server localhost:9092
```

### 4. ClickHouse无法写入

检查磁盘空间和权限：

```bash
docker exec -it scheduler-clickhouse clickhouse-client
SELECT * FROM system.errors;
```

### 5. 后端无法连接MySQL

检查MySQL是否在Docker网络中：

```bash
# 后端配置应使用容器名而非localhost
mysql:
  host: scheduler-mysql  # 不是 localhost
```

## 📈 性能优化

### 1. 数据库优化

```sql
-- 添加索引
CREATE INDEX idx_trigger_time ON task_instance(trigger_time);
CREATE INDEX idx_status ON task_instance(status);

-- 定期清理历史数据（已归档到ClickHouse）
DELETE FROM task_instance WHERE trigger_time < DATE_SUB(NOW(), INTERVAL 30 DAY);
```

### 2. Redis连接池

修改 `config.yaml`:

```yaml
redis:
  pool_size: 200  # 增加连接池大小
```

### 3. Goroutine池大小

```yaml
scheduler:
  trigger_pool_size: 500  # 增加线程池大小
```

### 4. Kafka分区

```bash
# 增加主题分区数
docker exec -it scheduler-kafka kafka-topics \
  --alter --topic task.trigger \
  --partitions 10 \
  --bootstrap-server localhost:9092
```

## 🔐 安全建议

1. **修改默认密码**: 修改MySQL、Redis、Grafana的默认密码
2. **启用JWT**: 确保JWT密钥是随机生成的强密码
3. **HTTPS**: 生产环境使用HTTPS和TLS加密
4. **防火墙**: 限制服务端口的访问
5. **日志审计**: 定期检查日志中的异常访问

## 📞 技术支持

如有问题，请查看：
- 项目README
- GitHub Issues
- 技术文档

---

**祝你使用愉快！🎉**

