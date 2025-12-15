# 分布式任务跑批系统 (Distributed Task Scheduler)

一个功能完善的分布式任务调度系统，支持任务管理、定时调度、分布式执行等核心功能。

## 🚀 技术栈

### 后端核心
- **Go 1.21+** - 高性能编程语言
- **Gin** - 轻量级HTTP Web框架
- **GORM** - ORM框架
- **MySQL 8.0** - 关系型数据库（热数据）
- **Redis 7.0** - 缓存和分布式锁
- **JWT** - 身份认证
- **Zap** - 高性能日志库

### 前端
- **Vue 3** - 渐进式JavaScript框架
- **TypeScript** - 类型安全
- **Vite** - 下一代前端构建工具
- **Element Plus** - Vue 3组件库
- **Pinia** - 状态管理
- **Vue Router** - 路由管理
- **ECharts** - 图表库
- **Axios** - HTTP客户端

### 可观测性 (Observability)
- **Prometheus** - 指标采集与监控
- **Grafana** - 数据可视化与告警
- **OpenTelemetry** - 分布式链路追踪（CNCF标准）
- **Jaeger** - 链路追踪后端与UI
- **FluentBit** - 轻量级日志采集

### 消息与存储
- **Kafka** - 高吞吐量消息队列
- **ClickHouse** - OLAP数据仓库（冷数据）
- **Zookeeper** - Kafka协调服务

## ✨ 核心特性

### 任务调度
- 🕐 **时间轮调度** - 高效的定时任务触发算法，O(1)时间复杂度
- 🔄 **多种路由策略** - 轮询、随机、一致性哈希、最少使用、故障转移
- 📊 **DAG工作流** - 支持任务依赖，按拓扑顺序执行
- 🚀 **任务分片** - 大任务自动拆分，并行执行
- 🔒 **分布式锁** - Redis实现，防止任务重复调度
- ⚡ **Goroutine池** - 高效的并发任务执行
- 🔔 **告警通知** - 任务失败自动告警

### 可观测性
- 📈 **Prometheus监控** - 完整的指标体系（任务、执行器、系统资源）
- 🔍 **链路追踪** - OpenTelemetry + Jaeger，全链路可视化
- 📊 **Grafana大屏** - 实时监控Dashboard，多维度数据展示
- 📝 **集中式日志** - FluentBit采集，Kafka缓冲，ClickHouse存储

### 架构能力
- 💬 **消息驱动** - Kafka实现任务异步分发和结果上报
- 🗄️ **冷热分离** - MySQL存储热数据，ClickHouse存储历史数据
- 📉 **数据分析** - 基于ClickHouse的OLAP分析，支持亿级数据查询
- 🔄 **数据归档** - 自动归档历史数据，优化查询性能

## 📁 项目结构

```
.
├── server/                 # Go后端
│   ├── cmd/               # 应用入口
│   │   └── admin/         # 管理服务
│   ├── internal/          # 内部包
│   │   ├── config/        # 配置
│   │   ├── handler/       # HTTP处理器
│   │   ├── middleware/    # 中间件
│   │   ├── model/         # 数据模型
│   │   ├── repository/    # 数据仓库
│   │   ├── router/        # 路由
│   │   ├── service/       # 业务逻辑
│   │   ├── scheduler/     # 调度器
│   │   │   ├── timewheel/ # 时间轮
│   │   │   ├── router/    # 路由策略
│   │   │   └── dag/       # DAG调度
│   │   └── executor/      # 执行器
│   │       └── pool/      # Goroutine池
│   └── pkg/               # 公共包
│       ├── logger/        # 日志
│       ├── mysql/         # MySQL
│       └── redis/         # Redis
├── web/                   # Vue3前端
│   ├── src/
│   │   ├── api/           # API接口
│   │   ├── components/    # 组件
│   │   ├── router/        # 路由
│   │   ├── store/         # 状态管理
│   │   ├── styles/        # 样式
│   │   ├── utils/         # 工具函数
│   │   └── views/         # 页面
│   └── package.json
└── sql/                   # SQL脚本
    └── init.sql           # 数据库初始化
```

## 🛠️ 快速开始

### 方式一：一键启动脚本（最简单）⭐

**环境要求：**
- Docker 20.10+ & Docker Compose 2.0+
- Go 1.21+ & Node.js 18+

**Linux/MacOS:**
```bash
chmod +x start.sh stop.sh
./start.sh          # 启动所有服务
./stop.sh           # 停止所有服务
```

**Windows:**
```bash
start.bat           # 启动所有服务
stop.bat            # 停止所有服务
```

### 方式二：Docker Compose 手动部署

```bash
# 1. 启动基础设施（MySQL、Redis、Kafka、ClickHouse、Prometheus、Grafana、Jaeger）
docker-compose up -d

# 2. 等待服务启动（约30秒）
docker-compose ps

# 3. 初始化数据库（首次运行）
docker exec -i scheduler-mysql mysql -uroot -p123456root distributed_scheduler < sql/init.sql

# 4. 启动后端
cd server
cp config.yaml.example config.yaml  # 首次运行需复制配置
go mod tidy
go build -o bin/scheduler cmd/admin/main.go
./bin/scheduler

# 5. 启动前端
cd web
npm install
npm run dev
```

**访问系统：**
- 🌐 前端系统: http://localhost:3000
- 🔧 后端API: http://localhost:8080
- 📊 Grafana: http://localhost:3001 (admin/admin)
- 🔍 Jaeger追踪: http://localhost:16686
- 📈 Prometheus: http://localhost:9090
- 📊 Kafka UI: http://localhost:9092
- 🗄️ ClickHouse: http://localhost:8123
- 👤 默认账号: admin / admin123

### 方式二：手动部署

**环境要求：**
- Go 1.21+
- Node.js 18+
- MySQL 8.0+
- Redis 7.0+
- Kafka 3.6+
- ClickHouse 23.8+
- Prometheus 2.48+
- Grafana 10.2+
- Jaeger 1.52+

**1. 初始化数据库**

```bash
# MySQL
mysql -u root -p < sql/init.sql

# ClickHouse
clickhouse-client --query "$(cat deployments/clickhouse/init.sql)"
```

**2. 修改配置文件**

```bash
cd server
vim config.yaml
# 配置MySQL、Redis、Kafka、ClickHouse、OpenTelemetry等连接信息
```

**3. 启动后端**

```bash
cd server
go mod tidy
make run
```

**4. 启动前端**

```bash
cd web
npm install
npm run dev
```

**5. 配置Prometheus**

```bash
# 编辑 deployments/prometheus/prometheus.yml
# 添加目标：http://localhost:8080/metrics
```

**6. 导入Grafana Dashboard**

```bash
# 访问 Grafana
# 导入 deployments/grafana/dashboards/scheduler-overview.json
```

## 📋 API接口

### 认证
- `POST /api/v1/auth/login` - 用户登录
- `POST /api/v1/auth/logout` - 退出登录

### 任务组
- `GET /api/v1/group` - 任务组列表
- `POST /api/v1/group` - 创建任务组
- `PUT /api/v1/group/:id` - 更新任务组
- `DELETE /api/v1/group/:id` - 删除任务组

### 任务
- `GET /api/v1/task` - 任务列表
- `POST /api/v1/task` - 创建任务
- `PUT /api/v1/task/:id` - 更新任务
- `DELETE /api/v1/task/:id` - 删除任务
- `POST /api/v1/task/:id/start` - 启动任务
- `POST /api/v1/task/:id/stop` - 停止任务
- `POST /api/v1/task/:id/trigger` - 手动触发

### 执行记录
- `GET /api/v1/instance` - 实例列表
- `GET /api/v1/instance/:id` - 实例详情
- `POST /api/v1/instance/:id/cancel` - 取消任务
- `POST /api/v1/instance/:id/retry` - 重试任务
- `GET /api/v1/instance/:id/logs` - 执行日志

### 执行器
- `POST /api/v1/executor/register` - 注册执行器
- `POST /api/v1/executor/heartbeat` - 心跳上报
- `GET /api/v1/executor` - 执行器列表

### 监控
- `GET /metrics` - Prometheus指标
- `GET /health` - 健康检查

## 📊 监控指标

### 业务指标
- `scheduler_task_total` - 当前任务总数
- `scheduler_task_execution_total` - 任务执行总次数
- `scheduler_task_execution_duration_seconds` - 任务执行耗时
- `scheduler_executor_total` - 执行器数量
- `scheduler_executor_heartbeat_total` - 执行器心跳次数

### 系统指标
- `scheduler_http_request_total` - HTTP请求总数
- `scheduler_http_request_duration_seconds` - HTTP请求耗时
- `scheduler_goroutine_pool_size` - Goroutine池大小
- `scheduler_timewheel_task_count` - 时间轮任务数

### 中间件指标
- `scheduler_db_query_total` - 数据库查询次数
- `scheduler_db_query_duration_seconds` - 数据库查询耗时
- `scheduler_redis_command_total` - Redis命令次数
- `scheduler_kafka_producer_total` - Kafka消息生产次数

## 🔍 链路追踪

### 追踪示例

访问 Jaeger UI (http://localhost:16686) 查看完整链路：

```
POST /api/v1/task/123/trigger
  ├─ TaskService.Trigger (5.2ms)
  │   ├─ MySQL Query: SELECT task (1.1ms)
  │   ├─ MySQL Insert: INSERT instance (0.8ms)
  │   └─ Redis Lock: SETEX (0.3ms)
  ├─ Kafka Produce: task.trigger (2.5ms)
  └─ ExecutorService.Execute (150ms)
      ├─ HTTP Call: executor/run (145ms)
      └─ Kafka Produce: task.result (2.1ms)
```

## 📈 数据分析

### ClickHouse查询示例

**查询任务执行统计：**

```sql
SELECT
    toDate(trigger_time) as date,
    count() as total,
    countIf(status = 2) as success,
    avg(duration) as avg_duration
FROM task_instance_history
WHERE task_id = 123
  AND trigger_time >= today() - 30
GROUP BY date
ORDER BY date;
```

**慢任务Top 10：**

```sql
SELECT
    task_id,
    executor_handler,
    duration,
    trigger_time
FROM task_instance_history
WHERE trigger_time >= today() - 7
ORDER BY duration DESC
LIMIT 10;
```

## 🎯 技术亮点

### 核心算法
1. **时间轮算法** - 高效定时任务调度，O(1)时间复杂度
2. **一致性哈希** - 任务路由，最小化节点变化影响
3. **DAG拓扑排序** - 任务依赖调度
4. **令牌桶限流** - API请求限流

### 分布式能力
5. **分布式锁** - Redis + Lua脚本实现
6. **消息驱动架构** - Kafka解耦调度器与执行器
7. **负载均衡** - 多种路由策略（轮询、随机、一致性哈希）
8. **故障转移** - 自动检测执行器故障并重试

### 可观测性
9. **指标监控** - Prometheus采集40+核心指标
10. **链路追踪** - OpenTelemetry标准，Jaeger可视化
11. **日志聚合** - FluentBit → Kafka → ClickHouse
12. **实时大屏** - Grafana多维度监控Dashboard

### 数据架构
13. **冷热分离** - MySQL（7天热数据） + ClickHouse（历史数据）
14. **OLAP分析** - ClickHouse支持亿级数据秒级查询
15. **数据归档** - 自动归档优化存储和查询性能

### 性能优化
16. **Goroutine Pool** - 控制并发，避免资源泄露
17. **连接池** - 数据库、Redis连接复用
18. **批量操作** - 批量插入ClickHouse提升性能
19. **优雅停机** - Context + WaitGroup确保任务完成

### 工程能力
20. **Docker一键部署** - docker-compose编排所有服务
21. **配置化** - YAML配置文件，支持多环境
22. **中间件体系** - JWT、CORS、限流、日志、监控
23. **RBAC权限** - 基于角色的访问控制

## 📄 License

MIT License
