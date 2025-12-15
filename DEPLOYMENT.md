# 部署指南

## 📦 Docker Compose 部署（推荐）

### 1. 前置准备

```bash
# 克隆项目
git clone <your-repo>
cd woshiToday

# 确保已安装 Docker 和 Docker Compose
docker --version
docker-compose --version
```

### 2. 启动基础设施

```bash
# 启动所有服务
docker-compose up -d

# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f
```

### 3. 初始化数据库

```bash
# MySQL初始化
docker exec -i scheduler-mysql mysql -uroot -p123456root distributed_scheduler < sql/init.sql

# ClickHouse已通过init.sql自动初始化
```

### 4. 启动应用

```bash
# 后端
cd server
go mod tidy
make run

# 前端
cd web
npm install
npm run dev
```

### 5. 验证部署

访问以下地址确认服务正常：

- ✅ MySQL: `mysql -h127.0.0.1 -uroot -p123456root`
- ✅ Redis: `redis-cli ping`
- ✅ Kafka: `docker exec scheduler-kafka kafka-topics --list --bootstrap-server localhost:9092`
- ✅ ClickHouse: `curl http://localhost:8123/ping`
- ✅ Prometheus: http://localhost:9090/-/healthy
- ✅ Grafana: http://localhost:3001
- ✅ Jaeger: http://localhost:16686

### 6. 停止服务

```bash
# 停止所有服务
docker-compose down

# 停止并删除数据卷（⚠️ 会删除所有数据）
docker-compose down -v
```

## 🚀 生产环境部署

### 架构图

```
             ┌─────────────┐
             │   Nginx     │
             │ (负载均衡)   │
             └──────┬──────┘
                    │
        ┌───────────┼───────────┐
        ↓           ↓           ↓
   ┌────────┐  ┌────────┐  ┌────────┐
   │ 调度器1 │  │ 调度器2 │  │ 调度器3 │
   └────┬───┘  └────┬───┘  └────┬───┘
        │           │           │
        └───────────┼───────────┘
                    ↓
           ┌────────────────┐
           │ Kafka Cluster  │
           │   (3 brokers)  │
           └────────┬───────┘
                    │
        ┌───────────┼───────────┐
        ↓           ↓           ↓
   ┌────────┐  ┌────────┐  ┌────────┐
   │ 执行器1 │  │ 执行器2 │  │ 执行器N │
   └────────┘  └────────┘  └────────┘
```

### 1. 服务器规划

**最小配置（单机部署）：**
- CPU: 4核
- 内存: 8GB
- 磁盘: 100GB SSD

**推荐配置（集群部署）：**

| 服务 | 数量 | CPU | 内存 | 磁盘 |
|-----|------|-----|------|------|
| 调度器 | 3 | 4核 | 8GB | 50GB |
| 执行器 | N | 2核 | 4GB | 20GB |
| MySQL | 1 | 4核 | 16GB | 500GB SSD |
| Redis | 1 | 2核 | 4GB | 20GB |
| Kafka | 3 | 4核 | 8GB | 200GB |
| ClickHouse | 1 | 8核 | 32GB | 1TB SSD |
| Prometheus | 1 | 2核 | 8GB | 100GB |
| Grafana | 1 | 2核 | 4GB | 20GB |

### 2. 配置优化

**config.yaml 生产环境配置：**

```yaml
server:
  mode: release  # 生产模式
  port: 8080

mysql:
  host: mysql.prod.internal
  max_idle_conns: 20
  max_open_conns: 200

redis:
  host: redis.prod.internal
  pool_size: 200

kafka:
  enable: true
  brokers:
    - kafka1.prod.internal:9092
    - kafka2.prod.internal:9092
    - kafka3.prod.internal:9092

clickhouse:
  enable: true
  host: clickhouse.prod.internal

tracing:
  enable: true
  endpoint: jaeger.prod.internal:4317
  environment: production

log:
  level: info
  format: json
  output: file
  file_path: /var/log/scheduler/app.log
```

### 3. Nginx配置

```nginx
upstream scheduler_backend {
    least_conn;
    server 10.0.1.10:8080 weight=1 max_fails=3 fail_timeout=30s;
    server 10.0.1.11:8080 weight=1 max_fails=3 fail_timeout=30s;
    server 10.0.1.12:8080 weight=1 max_fails=3 fail_timeout=30s;
}

server {
    listen 80;
    server_name scheduler.example.com;

    location / {
        proxy_pass http://scheduler_backend;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        
        # WebSocket支持
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        
        # 超时设置
        proxy_connect_timeout 30s;
        proxy_read_timeout 300s;
        proxy_send_timeout 300s;
    }

    location /metrics {
        deny all;  # 生产环境禁止外部访问
    }
}
```

### 4. Systemd服务

**创建服务文件：** `/etc/systemd/system/scheduler.service`

```ini
[Unit]
Description=Distributed Scheduler Service
After=network.target mysql.service redis.service

[Service]
Type=simple
User=scheduler
Group=scheduler
WorkingDirectory=/opt/scheduler
ExecStart=/opt/scheduler/bin/admin -config /opt/scheduler/config.yaml
Restart=on-failure
RestartSec=10s
LimitNOFILE=65536

# 日志
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
```

**启动服务：**

```bash
# 重载配置
sudo systemctl daemon-reload

# 启动服务
sudo systemctl start scheduler

# 设置开机自启
sudo systemctl enable scheduler

# 查看状态
sudo systemctl status scheduler

# 查看日志
sudo journalctl -u scheduler -f
```

### 5. 监控告警

**Prometheus告警规则：** `alerts.yml`

```yaml
groups:
  - name: scheduler_alerts
    interval: 30s
    rules:
      # 任务失败率告警
      - alert: HighTaskFailureRate
        expr: |
          rate(scheduler_task_execution_total{status="failed"}[5m]) 
          / 
          rate(scheduler_task_execution_total[5m]) 
          > 0.1
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "任务失败率超过10%"
          description: "过去5分钟任务失败率为 {{ $value | humanizePercentage }}"

      # 执行器离线告警
      - alert: ExecutorOffline
        expr: scheduler_executor_total{status="online"} < 2
        for: 2m
        labels:
          severity: critical
        annotations:
          summary: "执行器数量不足"
          description: "当前在线执行器数量: {{ $value }}"

      # API响应时间告警
      - alert: HighAPILatency
        expr: |
          histogram_quantile(0.95, 
            rate(scheduler_http_request_duration_seconds_bucket[5m])
          ) > 1
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "API响应时间过高"
          description: "P95响应时间: {{ $value }}s"

      # 数据库连接池告警
      - alert: HighDBConnectionUsage
        expr: mysql_connections_active / mysql_connections_limit > 0.8
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "数据库连接池使用率过高"
```

### 6. 备份策略

**MySQL备份脚本：** `backup_mysql.sh`

```bash
#!/bin/bash
DATE=$(date +%Y%m%d_%H%M%S)
BACKUP_DIR="/data/backup/mysql"
DB_NAME="distributed_scheduler"

# 全量备份
mysqldump -h localhost -u backup_user -p'password' \
  --single-transaction \
  --routines \
  --triggers \
  --events \
  $DB_NAME | gzip > $BACKUP_DIR/scheduler_$DATE.sql.gz

# 清理7天前的备份
find $BACKUP_DIR -name "scheduler_*.sql.gz" -mtime +7 -delete

# 上传到对象存储（可选）
# aws s3 cp $BACKUP_DIR/scheduler_$DATE.sql.gz s3://backup-bucket/
```

**定时任务：**

```bash
# 添加到crontab
0 2 * * * /opt/scheduler/scripts/backup_mysql.sh
```

### 7. 日志轮转

**Logrotate配置：** `/etc/logrotate.d/scheduler`

```
/var/log/scheduler/*.log {
    daily
    rotate 30
    compress
    delaycompress
    notifempty
    create 0640 scheduler scheduler
    sharedscripts
    postrotate
        systemctl reload scheduler
    endscript
}
```

### 8. 安全加固

1. **数据库安全：**
   - 使用独立账号，最小权限原则
   - 禁用root远程登录
   - 启用SSL连接

2. **网络安全：**
   - 使用防火墙限制端口访问
   - Kafka、Redis仅内网访问
   - 启用TLS加密传输

3. **应用安全：**
   - 定期更新依赖包
   - 使用强密码策略
   - 启用RBAC权限控制

### 9. 性能调优

**Go程序优化：**

```bash
# 启动时设置环境变量
export GOGC=100                  # GC触发阈值
export GOMAXPROCS=8              # 最大CPU核数
export GOMEMLIMIT=6GiB           # 内存限制
```

**MySQL优化：**

```ini
[mysqld]
max_connections = 500
innodb_buffer_pool_size = 8G
innodb_log_file_size = 512M
innodb_flush_log_at_trx_commit = 2
sync_binlog = 0
```

**Redis优化：**

```conf
maxmemory 4gb
maxmemory-policy allkeys-lru
timeout 300
tcp-keepalive 60
```

### 10. 健康检查

**健康检查脚本：** `health_check.sh`

```bash
#!/bin/bash

# 检查HTTP健康
curl -sf http://localhost:8080/health || exit 1

# 检查MySQL连接
mysql -h localhost -u checker -p'password' -e "SELECT 1" || exit 1

# 检查Redis连接
redis-cli ping || exit 1

echo "Health check passed"
```

## 🐛 故障排查

### 常见问题

**1. 服务无法启动**

```bash
# 查看日志
journalctl -u scheduler -n 100 --no-pager

# 检查端口占用
netstat -tlnp | grep 8080

# 检查配置文件
./admin -config config.yaml --check-config
```

**2. 数据库连接失败**

```bash
# 测试连接
mysql -h <host> -u <user> -p

# 检查最大连接数
mysql> SHOW VARIABLES LIKE 'max_connections';
mysql> SHOW STATUS LIKE 'Threads_connected';
```

**3. Kafka连接失败**

```bash
# 检查Kafka状态
kafka-topics --bootstrap-server localhost:9092 --list

# 检查Topic
kafka-topics --bootstrap-server localhost:9092 --describe --topic task.trigger
```

**4. 任务不执行**

```bash
# 检查调度器状态
curl http://localhost:8080/health

# 检查时间轮任务数
curl http://localhost:8080/metrics | grep timewheel

# 检查执行器在线状态
curl http://localhost:8080/metrics | grep executor_total
```

## 📞 技术支持

遇到问题请参考：
- 📖 [技术架构文档](ARCHITECTURE.md)
- 📝 [API文档](README.md#📋-api接口)
- 🐛 [Issue跟踪](https://github.com/your-repo/issues)

