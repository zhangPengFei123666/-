# 快速参考卡片（面试速查）

## 🎯 30秒电梯演讲

> 这是一个企业级分布式任务调度系统。核心亮点：
> 1. **完整可观测性**：Prometheus监控 + OpenTelemetry追踪 + FluentBit日志
> 2. **消息驱动**：Kafka解耦，异步化，吞吐量提升2倍
> 3. **冷热分离**：MySQL+ClickHouse，查询性能提升30倍
> 4. **O(1)时间轮**：高效调度，支持日均100万+任务

## 📊 关键数据（量化）

| 指标 | 数值 |
|------|------|
| 日处理任务 | 100万+ |
| 系统QPS | 5000+ |
| P95延迟 | <5秒 |
| P99延迟 | <10秒 |
| 历史数据 | 10亿+ |
| 监控指标 | 40+ |
| 可用性 | 99.9%+ |

## 🚀 技术栈速览

```
核心：Go + Gin + MySQL + Redis
监控：Prometheus + Grafana
追踪：OpenTelemetry + Jaeger
消息：Kafka
分析：ClickHouse
日志：FluentBit
部署：Docker Compose
```

## 💡 核心算法（背诵版）

### 时间轮 O(1)
```
3600槽位，1秒/槽，支持1小时调度
pos = (current + delay/interval) % slots
circle = delay / (slots * interval)
```

### 一致性哈希
```
150个虚拟节点/物理节点
最小化节点变化影响
```

### DAG拓扑排序
```
Kahn算法，支持任务依赖
入度为0的节点先执行
```

## 🎨 架构三句话

1. **三层架构**：API网关 → 业务逻辑 → 存储层
2. **消息驱动**：调度器 → Kafka → 执行器
3. **可观测性**：Metrics + Traces + Logs

## 🔥 技术亮点（4个）

### 1️⃣ 可观测性体系
- Prometheus：40+指标
- OpenTelemetry：全链路追踪
- Grafana：实时大屏
- FluentBit：日志聚合

### 2️⃣ 消息驱动架构
- Kafka：5个业务主题
- 异步化：提升吞吐量
- 解耦：独立扩展
- 持久化：支持回放

### 3️⃣ 冷热数据分离
- MySQL：7天热数据
- ClickHouse：全量冷数据
- 自动归档：定时任务
- 性能提升：30倍

### 4️⃣ 高性能设计
- 时间轮：O(1)调度
- Goroutine池：并发控制
- 连接池：资源复用
- 分布式锁：防重复

## 📋 5个Kafka主题

| 主题 | 用途 |
|------|------|
| task.trigger | 任务触发 |
| task.result | 执行结果 |
| task.log | 任务日志 |
| task.alarm | 任务告警 |
| task.instance.archive | 实例归档 |

## 🗄️ ClickHouse 4张表

| 表名 | 用途 | TTL |
|------|------|-----|
| task_instance_history | 实例历史 | 90天 |
| task_execution_stats | 执行统计 | - |
| task_logs | 任务日志 | 30天 |
| task_slow_queries | 慢任务 | 30天 |

## 📈 Prometheus 指标分类

### 业务指标
- `scheduler_task_execution_total` - 执行次数
- `scheduler_task_execution_duration` - 执行耗时
- `scheduler_executor_total` - 执行器数量

### 系统指标
- `scheduler_http_request_*` - HTTP请求
- `scheduler_goroutine_pool_*` - Goroutine池
- `scheduler_timewheel_*` - 时间轮

### 中间件指标
- `scheduler_db_query_*` - 数据库
- `scheduler_redis_command_*` - Redis
- `scheduler_kafka_*` - Kafka

## 🔄 数据流转

```
1. 任务调度流
   用户创建任务 → MySQL存储 → 时间轮加载 
   → 到期触发 → Kafka发送 → 执行器消费 
   → 执行任务 → 结果上报 → 更新状态

2. 监控链路
   应用 → Prometheus采集 → Grafana展示
   应用 → OTLP导出 → Jaeger展示

3. 日志链路
   应用 → 文件 → FluentBit → Kafka 
   → ClickHouse → Grafana查询

4. 归档链路
   MySQL(7天) → 定时任务 → ClickHouse(全量)
```

## 🎤 高频问题快答

### Q1: 为什么用Kafka？
**A**: 高吞吐、持久化、解耦、削峰填谷

### Q2: 为什么用ClickHouse？
**A**: 列式存储、查询快（亿级秒级）、自动TTL

### Q3: 如何防止任务重复？
**A**: Redis分布式锁 + Lua脚本

### Q4: 如何保证高可用？
**A**: 心跳检测 + 故障转移 + 自动重试

### Q5: 如何负载均衡？
**A**: 5种策略（轮询、随机、一致性哈希、最少使用、故障转移）

### Q6: 性能如何优化？
**A**: Goroutine池 + 连接池 + 索引优化 + 批量操作

## 🎯 STAR模型回答模板

### 情境（Situation）
> 在实现分布式任务调度系统时，需要监控系统运行状态

### 任务（Task）
> 构建完整的可观测性体系，实时监控系统健康状况

### 行动（Action）
> 1. 集成Prometheus采集40+核心指标
> 2. 使用OpenTelemetry实现全链路追踪
> 3. FluentBit聚合日志到ClickHouse
> 4. Grafana构建实时监控大屏

### 结果（Result）
> 故障定位时间从1小时降到5分钟，系统可用性达到99.9%+

## 📱 访问地址（背诵）

```
前端：localhost:3000
后端：localhost:8080
Grafana：localhost:3001 (admin/admin)
Jaeger：localhost:16686
Prometheus：localhost:9090
```

## 🎬 演示顺序（5分钟）

1. **系统首页** (30秒) - 任务总览
2. **Grafana** (90秒) - 监控大屏 ⭐重点
3. **Jaeger** (60秒) - 链路追踪 ⭐重点
4. **ClickHouse** (30秒) - 数据分析
5. **代码** (90秒) - 架构和核心代码

## 💪 技术优势总结

| 维度 | 能力 |
|------|------|
| 广度 | 9种技术栈 |
| 深度 | 核心算法 + 性能优化 |
| 架构 | 分布式 + 微服务 |
| 运维 | Docker + 监控 |
| 文档 | 5篇专业文档 |

## 🚨 注意事项

1. ✅ 准备好演示环境（Docker运行）
2. ✅ 熟悉所有技术的原理
3. ✅ 准备2-3个技术难题案例
4. ✅ 量化数据要准确
5. ✅ 诚实回答不懂的问题

## 🎁 加分项

- ✅ 能现场演示
- ✅ 有性能测试数据
- ✅ 代码质量高
- ✅ 文档完善
- ✅ 了解生产部署

---

**最后提醒：自信、放松、真诚！Good Luck! 🍀**

