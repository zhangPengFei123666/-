# 项目文件结构说明

## 📁 完整目录树

```
woshiToday/
├── README.md                      # 项目主文档
├── ARCHITECTURE.md                # 技术架构文档（新增）
├── DEPLOYMENT.md                  # 部署指南（新增）
├── INTERVIEW.md                   # 面试准备指南（新增）
├── PROJECT_SUMMARY.md             # 项目升级总结（新增）
├── QUICK_REFERENCE.md             # 快速参考卡片（新增）
├── FILE_STRUCTURE.md              # 文件结构说明（本文件）
├── .gitignore                     # Git忽略文件
├── docker-compose.yml             # Docker编排文件（新增）
├── Makefile                       # Make命令集合（新增）
├── start.sh                       # 快速启动脚本（新增）
│
├── server/                        # 后端服务
│   ├── cmd/                       # 应用入口
│   │   └── admin/
│   │       └── main.go           # 主程序入口（已更新）
│   │
│   ├── internal/                  # 内部包
│   │   ├── common/               # 公共组件
│   │   │   ├── lock/            # 分布式锁
│   │   │   ├── response/        # 统一响应
│   │   │   └── utils/           # 工具函数
│   │   │
│   │   ├── config/              # 配置
│   │   │   └── config.go        # 配置结构（已更新）
│   │   │
│   │   ├── handler/             # HTTP处理器
│   │   │   ├── executor_handler.go
│   │   │   ├── group_handler.go
│   │   │   ├── instance_handler.go
│   │   │   ├── task_handler.go
│   │   │   └── user_handler.go
│   │   │
│   │   ├── middleware/          # 中间件
│   │   │   ├── cors.go
│   │   │   ├── jwt.go
│   │   │   ├── logger.go
│   │   │   ├── ratelimit.go
│   │   │   ├── recovery.go
│   │   │   └── prometheus.go    # Prometheus中间件（新增）
│   │   │
│   │   ├── model/               # 数据模型
│   │   │   ├── alarm.go
│   │   │   ├── config.go
│   │   │   ├── executor.go
│   │   │   ├── instance.go
│   │   │   ├── task.go
│   │   │   └── user.go
│   │   │
│   │   ├── repository/          # 数据仓库
│   │   │   ├── executor_repo.go
│   │   │   ├── instance_repo.go
│   │   │   ├── task_repo.go
│   │   │   └── user_repo.go
│   │   │
│   │   ├── router/              # 路由
│   │   │   └── router.go        # 路由配置（已更新）
│   │   │
│   │   ├── scheduler/           # 调度器
│   │   │   ├── timewheel/      # 时间轮
│   │   │   │   └── timewheel.go
│   │   │   ├── router/          # 路由策略
│   │   │   │   └── router.go
│   │   │   └── dag/             # DAG调度
│   │   │       └── dag.go
│   │   │
│   │   ├── executor/            # 执行器
│   │   │   └── pool/           # Goroutine池
│   │   │       └── pool.go
│   │   │
│   │   └── service/            # 业务逻辑
│   │       ├── executor_service.go
│   │       ├── instance_service.go
│   │       ├── task_service.go
│   │       ├── user_service.go
│   │       └── archive_service.go  # 归档服务（新增）
│   │
│   ├── pkg/                     # 公共包
│   │   ├── logger/             # 日志
│   │   │   ├── logger.go
│   │   │   └── fields.go       # 日志字段（新增）
│   │   ├── mysql/              # MySQL
│   │   │   └── mysql.go
│   │   ├── redis/              # Redis
│   │   │   └── redis.go
│   │   ├── metrics/            # Prometheus指标（新增）
│   │   │   └── metrics.go
│   │   ├── tracing/            # OpenTelemetry追踪（新增）
│   │   │   └── tracing.go
│   │   ├── kafka/              # Kafka封装（新增）
│   │   │   └── kafka.go
│   │   └── clickhouse/         # ClickHouse封装（新增）
│   │       └── clickhouse.go
│   │
│   ├── config.yaml             # 配置文件（已更新）
│   ├── config.yaml.example     # 配置模板（新增）
│   ├── go.mod                  # Go依赖（已更新）
│   ├── go.sum                  # Go依赖校验
│   ├── Makefile                # Make命令
│   └── bin/                    # 编译输出目录
│
├── web/                        # 前端服务
│   ├── src/
│   │   ├── api/               # API接口
│   │   │   ├── executor.ts
│   │   │   ├── group.ts
│   │   │   ├── instance.ts
│   │   │   ├── task.ts
│   │   │   ├── types.ts
│   │   │   └── user.ts
│   │   ├── components/        # 组件
│   │   │   ├── HelloWorld.vue
│   │   │   └── layout/
│   │   │       └── index.vue
│   │   ├── router/           # 路由
│   │   │   └── index.ts
│   │   ├── store/            # 状态管理
│   │   │   └── user.ts
│   │   ├── styles/           # 样式
│   │   │   └── index.css
│   │   ├── utils/            # 工具函数
│   │   │   └── request.ts
│   │   ├── views/            # 页面
│   │   │   ├── dashboard/
│   │   │   ├── executor/
│   │   │   ├── group/
│   │   │   ├── instance/
│   │   │   ├── login/
│   │   │   └── task/
│   │   ├── App.vue
│   │   ├── main.ts
│   │   └── style.css
│   ├── public/
│   │   └── vite.svg
│   ├── index.html
│   ├── package.json
│   ├── vite.config.ts
│   └── tsconfig.json
│
├── sql/                       # SQL脚本
│   ├── init.sql              # MySQL初始化脚本
│   └── init_5_7.sql          # MySQL 5.7兼容脚本
│
├── deployments/              # 部署配置（新增）
│   ├── prometheus/          # Prometheus配置
│   │   └── prometheus.yml
│   ├── grafana/             # Grafana配置
│   │   ├── provisioning/
│   │   │   ├── datasources/
│   │   │   │   └── datasources.yml
│   │   │   └── dashboards/
│   │   │       └── dashboard.yml
│   │   └── dashboards/
│   │       └── scheduler-overview.json
│   ├── fluent-bit/          # FluentBit配置
│   │   └── fluent-bit.conf
│   └── clickhouse/          # ClickHouse配置
│       └── init.sql
│
└── .idea/                   # IDE配置
    └── ...
```

## 📝 核心文件说明

### 文档文件（根目录）

| 文件 | 说明 | 受众 |
|------|------|------|
| `README.md` | 项目主文档 | 所有人 |
| `ARCHITECTURE.md` | 技术架构详解 | 技术面试官 |
| `DEPLOYMENT.md` | 生产部署指南 | 运维工程师 |
| `INTERVIEW.md` | 面试准备指南 | 求职者 |
| `PROJECT_SUMMARY.md` | 项目升级总结 | 项目维护者 |
| `QUICK_REFERENCE.md` | 快速参考卡片 | 求职者 |
| `FILE_STRUCTURE.md` | 文件结构说明 | 新人 |

### 部署文件（根目录）

| 文件 | 说明 |
|------|------|
| `docker-compose.yml` | Docker编排文件，定义9个基础设施服务 |
| `Makefile` | Make命令集合，30+常用命令 |
| `start.sh` | 一键启动脚本，自动化部署流程 |

### 后端核心文件

#### 新增的监控和追踪

| 文件 | 功能 |
|------|------|
| `pkg/metrics/metrics.go` | 定义40+Prometheus指标 |
| `pkg/tracing/tracing.go` | OpenTelemetry初始化和工具函数 |
| `middleware/prometheus.go` | HTTP请求监控中间件 |

#### 新增的消息和存储

| 文件 | 功能 |
|------|------|
| `pkg/kafka/kafka.go` | Kafka生产者和消费者封装 |
| `pkg/clickhouse/clickhouse.go` | ClickHouse连接和操作封装 |
| `service/archive_service.go` | 数据归档服务 |

#### 更新的配置文件

| 文件 | 更新内容 |
|------|---------|
| `internal/config/config.go` | 添加Tracing、Kafka、ClickHouse配置结构 |
| `cmd/admin/main.go` | 初始化新组件、添加Prometheus端点 |
| `internal/router/router.go` | 添加监控和追踪中间件 |
| `config.yaml` | 添加新组件配置 |
| `go.mod` | 添加新依赖包 |

### 部署配置文件

#### Prometheus

```
deployments/prometheus/
└── prometheus.yml          # 抓取配置，监控目标定义
```

#### Grafana

```
deployments/grafana/
├── provisioning/
│   ├── datasources/       # 数据源自动配置
│   └── dashboards/        # Dashboard自动配置
└── dashboards/
    └── scheduler-overview.json  # 系统总览Dashboard
```

#### FluentBit

```
deployments/fluent-bit/
└── fluent-bit.conf        # 日志采集配置
```

#### ClickHouse

```
deployments/clickhouse/
└── init.sql               # 建表脚本，4张表定义
```

## 🔥 关键代码位置

### 时间轮调度

```
server/internal/scheduler/timewheel/timewheel.go
- NewTimeWheel()    # 创建时间轮
- AddTask()         # 添加任务
- tick()            # 时间推进
```

### 路由策略

```
server/internal/scheduler/router/router.go
- RoundRobin       # 轮询
- Random           # 随机
- ConsistentHash   # 一致性哈希
- LeastUsed        # 最少使用
- Failover         # 故障转移
```

### DAG调度

```
server/internal/scheduler/dag/dag.go
- TopologicalSort()  # 拓扑排序
- BuildGraph()       # 构建依赖图
```

### Goroutine池

```
server/internal/executor/pool/pool.go
- NewPool()    # 创建池
- Submit()     # 提交任务
- worker()     # 工作协程
```

### 分布式锁

```
server/internal/common/lock/redis_lock.go
- Lock()       # 获取锁
- Unlock()     # 释放锁
```

## 📊 监控指标位置

所有指标定义在：`server/pkg/metrics/metrics.go`

| 指标类型 | 数量 | 用途 |
|---------|------|------|
| Counter | 15+ | 累计值（请求总数、错误总数） |
| Gauge | 10+ | 瞬时值（在线数、队列长度） |
| Histogram | 15+ | 分布统计（延迟、耗时） |

## 🔍 链路追踪位置

追踪工具函数在：`server/pkg/tracing/tracing.go`

```go
StartSpan()          // 开始Span
AddSpanAttributes()  // 添加属性
RecordError()        // 记录错误
```

## 💬 Kafka主题定义

主题配置在：`server/internal/config/config.go`

```go
type Topics struct {
    TaskTrigger     string  // 任务触发
    TaskResult      string  // 执行结果
    TaskLog         string  // 任务日志
    TaskAlarm       string  // 任务告警
    InstanceArchive string  // 实例归档
}
```

## 🗄️ ClickHouse表定义

建表脚本在：`deployments/clickhouse/init.sql`

- `task_instance_history` - 任务实例历史
- `task_execution_stats` - 执行统计
- `task_logs` - 任务日志
- `task_slow_queries` - 慢任务分析

## 🛠️ 工具脚本位置

| 脚本 | 位置 | 用途 |
|------|------|------|
| 启动脚本 | `./start.sh` | 一键启动所有服务 |
| Make命令 | `./Makefile` | 常用命令集合 |
| 后端Make | `server/Makefile` | 后端编译和运行 |

## 📦 依赖管理

### Go依赖

文件：`server/go.mod`

**新增依赖：**
- `github.com/prometheus/client_golang` - Prometheus客户端
- `go.opentelemetry.io/otel` - OpenTelemetry核心
- `go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin` - Gin追踪
- `github.com/IBM/sarama` - Kafka客户端
- `github.com/ClickHouse/clickhouse-go/v2` - ClickHouse驱动

### 前端依赖

文件：`web/package.json`

主要依赖：
- `vue@3.x` - Vue框架
- `typescript` - 类型支持
- `element-plus` - UI组件库
- `echarts` - 图表库
- `axios` - HTTP客户端

## 🎯 快速定位

### 想看监控？

1. 指标定义：`server/pkg/metrics/metrics.go`
2. 采集规则：`deployments/prometheus/prometheus.yml`
3. Dashboard：`deployments/grafana/dashboards/scheduler-overview.json`

### 想看追踪？

1. 初始化：`server/pkg/tracing/tracing.go`
2. 中间件：`server/internal/router/router.go`（otelgin）
3. UI访问：http://localhost:16686

### 想看日志？

1. 日志库：`server/pkg/logger/logger.go`
2. 采集配置：`deployments/fluent-bit/fluent-bit.conf`
3. 存储表：`deployments/clickhouse/init.sql`（task_logs）

### 想看消息？

1. Kafka封装：`server/pkg/kafka/kafka.go`
2. 主题配置：`server/internal/config/config.go`
3. 归档服务：`server/internal/service/archive_service.go`

### 想看数据分析？

1. ClickHouse封装：`server/pkg/clickhouse/clickhouse.go`
2. 建表脚本：`deployments/clickhouse/init.sql`
3. 查询示例：`README.md`（数据分析章节）

## 📚 学习路径建议

### 第1步：理解整体架构

阅读：`ARCHITECTURE.md`

### 第2步：部署运行

执行：`./start.sh` 或 `make quick-start`

### 第3步：查看监控

访问：Grafana (http://localhost:3001)

### 第4步：追踪请求

访问：Jaeger (http://localhost:16686)

### 第5步：分析代码

从 `server/cmd/admin/main.go` 开始

### 第6步：准备面试

阅读：`INTERVIEW.md` 和 `QUICK_REFERENCE.md`

## 🎁 提示

- 所有配置都可以通过 `config.yaml` 修改
- 所有服务都可以通过 `docker-compose` 管理
- 所有命令都可以通过 `make help` 查看
- 所有指标都可以在 Prometheus 查询
- 所有链路都可以在 Jaeger 查看

## 🔗 相关文档链接

- 项目介绍：`README.md`
- 技术架构：`ARCHITECTURE.md`
- 部署指南：`DEPLOYMENT.md`
- 面试准备：`INTERVIEW.md`
- 快速参考：`QUICK_REFERENCE.md`
- 项目总结：`PROJECT_SUMMARY.md`

---

**祝你使用愉快！有问题随时查阅相关文档。** 📖

