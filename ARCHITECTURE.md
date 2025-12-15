# 分布式任务调度系统 - 技术架构文档

## 📐 系统架构

### 整体架构图

```
┌─────────────────────────────────────────────────────────────────┐
│                          前端层 (Vue3)                           │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐       │
│  │ 任务管理 │  │ 监控大屏 │  │ 日志查询 │  │ 数据分析 │       │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘       │
└─────────────────────────────────────────────────────────────────┘
                              ↓ HTTP/WebSocket
┌─────────────────────────────────────────────────────────────────┐
│                       API网关层 (Gin)                            │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐       │
│  │  JWT认证 │  │  限流器  │  │  CORS   │  │ Prometheus│       │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘       │
└─────────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────────┐
│                        业务逻辑层                                │
│  ┌──────────────────┐  ┌──────────────────┐                    │
│  │   任务调度器     │  │    执行器管理    │                    │
│  │  ┌───────────┐   │  │  ┌───────────┐   │                    │
│  │  │  时间轮   │   │  │  │ 路由策略  │   │                    │
│  │  │  DAG调度  │   │  │  │ 负载均衡  │   │                    │
│  │  │  分布式锁 │   │  │  │ 故障转移  │   │                    │
│  │  └───────────┘   │  │  └───────────┘   │                    │
│  └──────────────────┘  └──────────────────┘                    │
└─────────────────────────────────────────────────────────────────┘
                  ↓                           ↓
┌─────────────────────────────────────────────────────────────────┐
│                       消息队列层 (Kafka)                         │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐       │
│  │任务触发  │  │执行结果  │  │ 任务日志 │  │ 任务告警 │       │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘       │
└─────────────────────────────────────────────────────────────────┘
                              ↓
┌─────────────────────────────────────────────────────────────────┐
│                         存储层                                   │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐                      │
│  │  MySQL   │  │  Redis   │  │ClickHouse│                      │
│  │  (热数据)│  │  (缓存)  │  │ (冷数据) │                      │
│  └──────────┘  └──────────┘  └──────────┘                      │
└─────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────┐
│                      可观测性平台                                │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐       │
│  │Prometheus│  │  Grafana │  │  Jaeger  │  │FluentBit │       │
│  │  (指标)  │  │  (可视化)│  │  (追踪)  │  │  (日志)  │       │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘       │
└─────────────────────────────────────────────────────────────────┘
```

## 🎯 核心技术组件

### 1. 监控系统 (Prometheus + Grafana)

**指标类型：**

- **Counter（计数器）**
  - 任务执行总次数
  - HTTP请求总数
  - Kafka消息生产/消费总数
  - 分布式锁操作次数

- **Gauge（仪表盘）**
  - 当前任务总数
  - 执行器在线数量
  - 时间轮任务数
  - Goroutine池状态

- **Histogram（直方图）**
  - 任务执行耗时
  - HTTP请求延迟
  - 数据库查询延迟
  - Redis命令延迟

**Dashboard看板：**
- 任务执行总览
- 系统性能监控
- 资源使用情况
- 告警统计

### 2. 链路追踪 (OpenTelemetry + Jaeger)

**追踪范围：**

```
用户请求 
  → API网关
    → 任务服务
      → 数据库查询
      → Redis操作
        → 任务调度
          → Kafka发送
            → 执行器调用
              → 结果回调
```

**Span属性：**
- `task.id` - 任务ID
- `task.name` - 任务名称
- `executor.id` - 执行器ID
- `shard.index` - 分片索引
- `trigger.type` - 触发类型

### 3. 消息队列 (Kafka)

**主题设计：**

| 主题 | 作用 | 生产者 | 消费者 |
|------|------|--------|--------|
| `task.trigger` | 任务触发事件 | 调度器 | 执行器 |
| `task.result` | 执行结果上报 | 执行器 | 调度器 |
| `task.log` | 任务日志流 | 执行器/FluentBit | 日志服务 |
| `task.alarm` | 任务告警 | 调度器 | 告警服务 |
| `task.instance.archive` | 实例归档 | 调度器 | 归档服务 |

**消息格式：**

```json
{
  "task_id": 123,
  "instance_id": 456,
  "trigger_time": "2025-12-15T10:00:00Z",
  "executor_param": "...",
  "trace_id": "abc123",
  "span_id": "def456"
}
```

### 4. 数据仓库 (ClickHouse)

**表设计：**

1. **task_instance_history** - 任务实例历史
   - 分区：按月分区
   - 排序：`(task_id, trigger_time)`
   - TTL：90天自动删除

2. **task_execution_stats** - 执行统计（物化视图）
   - 聚合：成功率、平均耗时、最大/最小耗时
   - 分区：按月分区

3. **task_logs** - 任务日志
   - 分区：按月分区
   - TTL：30天自动删除

4. **task_slow_queries** - 慢任务分析
   - 排序：按耗时降序
   - 用途：性能优化

**数据流转：**

```
MySQL (最近7天热数据)
   ↓ 定时归档
ClickHouse (全量历史数据)
   ↓ 数据分析
Grafana Dashboard
```

### 5. 日志采集 (FluentBit)

**采集链路：**

```
应用日志文件 (*.log)
  → FluentBit (tail + parse)
    → Kafka (task.log)
      → ClickHouse (task_logs表)
        → Grafana (日志查询)
```

**日志格式：**
```json
{
  "time": "2025-12-15T10:00:00.123Z",
  "level": "info",
  "service": "distributed-scheduler",
  "task_id": 123,
  "instance_id": 456,
  "message": "任务执行成功",
  "trace_id": "abc123"
}
```

## 🔥 核心算法

### 1. 时间轮调度算法

**时间复杂度：** O(1)

```go
// 3600个槽位，每个槽位1秒，支持1小时内的任务调度
TimeWheel {
    slots: [3600]List<Task>
    currentPos: 0
    interval: 1s
}

// 添加任务
func AddTask(delay Duration) {
    pos = (currentPos + delay/interval) % slotNum
    circle = delay / (slotNum * interval)
    slots[pos].Add(Task{circle: circle})
}

// 时间推进
func Tick() {
    slot := slots[currentPos]
    for task in slot {
        if task.circle == 0 {
            task.Execute()
        } else {
            task.circle--
        }
    }
    currentPos = (currentPos + 1) % slotNum
}
```

### 2. 一致性哈希路由

**优点：** 最小化节点变化影响

```go
// 虚拟节点：每个物理节点映射150个虚拟节点
func GetExecutor(taskID uint64) Executor {
    hash := Hash(taskID)
    for _, vnode := range sortedVNodes {
        if hash <= vnode.hash {
            return vnode.executor
        }
    }
    return sortedVNodes[0].executor
}
```

### 3. DAG拓扑排序

**用途：** 任务依赖调度

```go
func TopologicalSort(tasks []Task) []Task {
    inDegree := make(map[uint64]int)
    graph := buildGraph(tasks)
    
    queue := []Task{}
    for _, task := range tasks {
        if inDegree[task.ID] == 0 {
            queue = append(queue, task)
        }
    }
    
    result := []Task{}
    for len(queue) > 0 {
        task := queue[0]
        queue = queue[1:]
        result = append(result, task)
        
        for _, dep := range graph[task.ID] {
            inDegree[dep.ID]--
            if inDegree[dep.ID] == 0 {
                queue = append(queue, dep)
            }
        }
    }
    
    return result
}
```

## 📊 性能优化

### 1. Goroutine池

**问题：** 无限制创建Goroutine导致资源耗尽

**方案：** 使用固定大小的Goroutine池

```go
type Pool struct {
    workers   int
    taskQueue chan Task
    wg        sync.WaitGroup
}

func (p *Pool) Submit(task Task) {
    p.taskQueue <- task
}
```

### 2. 分布式锁

**场景：** 防止任务重复调度

**实现：** Redis + Lua脚本

```lua
-- 获取锁
if redis.call('exists', KEYS[1]) == 0 then
    return redis.call('setex', KEYS[1], ARGV[1], ARGV[2])
else
    return 0
end
```

### 3. 数据库连接池

**配置：**
- `max_idle_conns`: 10
- `max_open_conns`: 100
- `conn_max_lifetime`: 1小时

### 4. 限流中间件

**算法：** 令牌桶

**配置：**
- 每秒生成100个令牌
- 桶容量200

## 🚀 部署架构

### 开发环境

```bash
# 一键启动所有基础设施
docker-compose up -d

# 启动后端
cd server && make run

# 启动前端
cd web && npm run dev
```

### 生产环境

**高可用部署：**

```
┌─────────────────────────────────────┐
│         Nginx (负载均衡)             │
└─────────────────────────────────────┘
        ↓           ↓           ↓
┌──────────┐ ┌──────────┐ ┌──────────┐
│ 调度器1  │ │ 调度器2  │ │ 调度器3  │
└──────────┘ └──────────┘ └──────────┘
        ↓           ↓           ↓
┌─────────────────────────────────────┐
│         Kafka Cluster (3节点)        │
└─────────────────────────────────────┘
        ↓           ↓           ↓
┌──────────┐ ┌──────────┐ ┌──────────┐
│ 执行器1  │ │ 执行器2  │ │ 执行器N  │
└──────────┘ └──────────┘ └──────────┘
```

## 📈 监控告警

### 关键指标

1. **可用性指标**
   - 任务执行成功率 > 99%
   - 执行器在线率 > 95%

2. **性能指标**
   - P95任务执行耗时 < 5s
   - P99任务执行耗时 < 10s
   - API响应时间 < 200ms

3. **资源指标**
   - CPU使用率 < 80%
   - 内存使用率 < 85%
   - Goroutine数量 < 10000

### 告警规则

```yaml
groups:
  - name: scheduler_alerts
    rules:
      - alert: HighTaskFailureRate
        expr: rate(scheduler_task_execution_total{status="failed"}[5m]) > 0.1
        annotations:
          summary: "任务失败率过高"
          
      - alert: ExecutorOffline
        expr: scheduler_executor_total{status="online"} < 2
        annotations:
          summary: "执行器数量不足"
```

## 🔐 安全设计

1. **认证：** JWT Token
2. **授权：** RBAC权限模型
3. **加密：** BCrypt密码加密
4. **限流：** 令牌桶算法
5. **SQL注入防护：** ORM参数化查询

## 📚 技术选型理由

| 技术 | 理由 |
|------|------|
| Prometheus | 云原生标准，强大的查询语言PromQL |
| OpenTelemetry | CNCF标准，统一可观测性协议 |
| Kafka | 高吞吐量，持久化，支持回放 |
| ClickHouse | OLAP场景性能优异，列式存储 |
| FluentBit | 轻量级，性能优于Logstash |
| Jaeger | OpenTelemetry原生支持，UI友好 |
| Grafana | 丰富的数据源支持，强大的可视化 |

## 🎓 面试亮点

1. **完整的可观测性体系** - Metrics + Traces + Logs
2. **云原生技术栈** - OpenTelemetry、Prometheus
3. **消息驱动架构** - 解耦、异步、削峰填谷
4. **冷热数据分离** - MySQL + ClickHouse
5. **高性能算法** - 时间轮O(1)、一致性哈希
6. **分布式系统** - 分布式锁、负载均衡、故障转移

