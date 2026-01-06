# 项目学习路径 - 3个月跳槽准备计划

## 📅 学习时间规划（总计60-80小时）

```
第1-2周：基础技术补强（20h）
第3-4周：项目整体熟悉（15h）
第5-6周：核心模块深入（20h）
第7-8周：可观测性实战（15h）
第9-10周：面试准备强化（10h）
第11-12周：模拟面试+优化（10h）
```

---

## 🎯 第一阶段：基础技术补强（第1-2周，20小时）

### 目标：掌握项目中关键技术的核心用法

### 1. Go语言基础（6小时）

**必须掌握：**
- ✅ Goroutine和Channel（并发编程）
- ✅ Context（上下文传递和取消）
- ✅ defer、panic、recover（错误处理）
- ✅ Interface（接口设计）
- ✅ Struct和方法（面向对象）

**学习资源：**
```
1. 《Go语言圣经》- 第8章 Goroutines和Channels
2. 《Go语言并发之道》- 前3章
3. 官方Tour: https://go.dev/tour/
```

**验证标准：**
- [ ] 能写出一个简单的Goroutine池
- [ ] 理解Context的使用场景
- [ ] 能解释WaitGroup的作用

**实践任务：**
```go
// 写一个简单的并发任务执行器
func main() {
    pool := NewWorkerPool(5) // 5个worker
    for i := 0; i < 20; i++ {
        pool.Submit(func() {
            // 执行任务
        })
    }
    pool.Wait()
}
```

### 2. Gin框架（2小时）

**必须掌握：**
- ✅ 路由和分组（router.Group）
- ✅ 中间件机制（middleware）
- ✅ 请求绑定和验证（ShouldBindJSON）
- ✅ 响应处理（c.JSON）

**学习资源：**
```
1. Gin官方文档: https://gin-gonic.com/docs/
2. 重点看: Middleware、Grouping routes、Model binding
```

**验证标准：**
- [ ] 能写一个带JWT认证的RESTful API
- [ ] 理解中间件的执行顺序
- [ ] 知道如何统一处理错误

**实践任务：**
```go
// 实现一个简单的用户管理API
r := gin.Default()
r.Use(LoggerMiddleware())
api := r.Group("/api/v1")
api.Use(JWTMiddleware())
{
    api.GET("/users", ListUsers)
    api.POST("/users", CreateUser)
}
```

### 3. Redis基础（2小时）

**必须掌握：**
- ✅ 基本数据类型（String, Hash, Set, ZSet）
- ✅ 过期时间（EXPIRE）
- ✅ 分布式锁（SET NX EX）
- ✅ Lua脚本（原子性操作）

**学习资源：**
```
1. Redis官方文档: https://redis.io/docs/
2. 重点看: Data types, Distributed locks
```

**验证标准：**
- [ ] 能用Redis实现一个分布式锁
- [ ] 理解为什么要用Lua脚本
- [ ] 知道如何避免死锁

**实践任务：**
```go
// 实现一个Redis分布式锁
lock := redis.NewLock("task:123", 30*time.Second)
if lock.Acquire() {
    defer lock.Release()
    // 执行任务
}
```

### 4. MySQL和GORM（3小时）

**必须掌握：**
- ✅ GORM基本CRUD
- ✅ 关联查询（Preload, Joins）
- ✅ 事务处理（Begin, Commit, Rollback）
- ✅ 索引设计原则

**学习资源：**
```
1. GORM官方文档: https://gorm.io/docs/
2. 《高性能MySQL》- 第5章 创建高性能的索引
```

**验证标准：**
- [ ] 能设计一个合理的数据库表结构
- [ ] 理解N+1查询问题和解决方案
- [ ] 知道何时该加索引

**实践任务：**
```go
// 查询任务及其依赖任务（避免N+1）
db.Preload("Dependencies").Find(&tasks)
```

### 5. Docker基础（2小时）

**必须掌握：**
- ✅ Dockerfile编写
- ✅ docker-compose.yml编写
- ✅ 容器网络
- ✅ 数据卷挂载

**学习资源：**
```
1. Docker官方文档: https://docs.docker.com/
2. 重点看: Docker Compose、Networks
```

**验证标准：**
- [ ] 能写一个多服务的docker-compose.yml
- [ ] 理解容器之间如何通信
- [ ] 知道如何查看容器日志

### 6. 前端基础（选学，3小时）

**了解即可：**
- ✅ Vue 3基本语法
- ✅ 组件通信
- ✅ Pinia状态管理
- ✅ Axios请求封装

**学习资源：**
```
1. Vue 3官方文档: https://cn.vuejs.org/
2. 只需要能看懂代码即可，不需要深入
```

---

## 🔍 第二阶段：项目整体熟悉（第3-4周，15小时）

### 目标：建立项目的宏观视图，理解核心流程

### Day 1-2：架构总览（4小时）

**学习材料：**
1. 阅读 `ARCHITECTURE.md`（完整版）
2. 阅读 `ARCHITECTURE_SUMMARY.md`（精华版）
3. 阅读 `README.md`

**必须理解：**
- [ ] 系统分为几层？每层的职责是什么？
- [ ] 数据如何流转？（HTTP → Service → Repository → DB）
- [ ] 有哪些外部依赖？（MySQL, Redis, Kafka, ClickHouse）
- [ ] 各个组件的作用是什么？

**实践任务：**
```
任务1：画出系统架构图（手绘或用工具）
任务2：用一句话描述每个组件的作用
任务3：描述一个任务从创建到执行完成的完整流程
```

**自测题：**
```
Q1: 为什么要用Kafka？不用可以吗？
Q2: 为什么要用ClickHouse？MySQL不够吗？
Q3: 时间轮和Timer有什么区别？
Q4: Prometheus和Jaeger有什么区别？
```

### Day 3-4：启动项目（4小时）

**步骤：**
1. ✅ 运行 `start.bat` 启动所有服务
2. ✅ 检查所有服务是否正常（docker-compose ps）
3. ✅ 访问前端界面，创建一个测试任务
4. ✅ 观察任务执行过程
5. ✅ 查看Grafana监控大屏
6. ✅ 查看Jaeger链路追踪
7. ✅ 查看Prometheus指标

**实践任务：**
```
任务1：创建一个每分钟执行的测试任务
任务2：在Grafana中找到任务执行次数的图表
任务3：在Jaeger中找到任务执行的完整链路
任务4：在Prometheus中查询任务成功率
```

**记录：**
- 启动过程中遇到的问题及解决方案
- 每个组件的访问地址
- 默认的用户名密码

### Day 5-7：核心流程梳理（7小时）

**流程1：用户登录流程（1小时）**
```
前端 → POST /api/v1/auth/login
    → UserHandler.Login()
    → UserService.Login()
    → 验证密码（bcrypt）
    → 生成JWT Token
    → 返回Token
```

**需要理解：**
- [ ] JWT的组成（Header, Payload, Signature）
- [ ] JWT如何验证？
- [ ] 为什么不用Session？

**流程2：创建任务流程（1.5小时）**
```
前端 → POST /api/v1/task
    → JWT中间件验证
    → TaskHandler.Create()
    → TaskService.Create()
        → 验证Cron表达式
        → 检查任务组是否存在
        → 计算下次触发时间
        → 插入MySQL
    → 返回任务ID
```

**需要理解：**
- [ ] Cron表达式如何解析？
- [ ] 为什么要预先计算下次触发时间？
- [ ] 乐观锁是什么？

**流程3：任务调度流程（2小时）**
```
1. Scheduler启动
    → 加载所有启用的任务
    → 添加到时间轮
    
2. 时间轮滴答（每秒一次）
    → 获取当前槽位的任务
    → 遍历每个任务
        → 检查是否到期
        → 到期 → 触发任务
        
3. 触发任务
    → 创建TaskInstance
    → 路由策略选择执行器
    → 获取分布式锁
    → 发送消息到Kafka (task.trigger)
    → 记录Prometheus指标
    
4. 执行器消费Kafka消息
    → 从Goroutine池获取worker
    → 执行业务逻辑
    → 上报结果到Kafka (task.result)
    
5. Scheduler消费结果
    → 更新MySQL状态
    → 归档到ClickHouse
    → 计算下次触发时间
```

**需要理解：**
- [ ] 时间轮如何工作？
- [ ] 为什么需要分布式锁？
- [ ] 如何保证任务不重复执行？
- [ ] Kafka的作用是什么？

**流程4：DAG依赖任务流程（1小时）**
```
1. 解析任务依赖关系
2. 构建DAG图
3. Kahn拓扑排序
4. 按顺序执行（入度为0的先执行）
5. 更新依赖任务的入度
6. 继续执行入度为0的任务
```

**需要理解：**
- [ ] 什么是DAG？
- [ ] Kahn算法如何工作？
- [ ] 如何检测循环依赖？

**流程5：数据归档流程（1.5小时）**
```
1. 任务完成
    → 发送消息到Kafka (task.instance.archive)
    
2. ArchiveService消费消息
    → 查询实例详情
    → 转换数据格式
    → 插入ClickHouse
    
3. 定时任务（每小时）
    → 查询7天前的完成任务
    → 批量归档到ClickHouse
    → 删除MySQL历史数据（可选）
```

**需要理解：**
- [ ] 为什么要冷热分离？
- [ ] ClickHouse和MySQL的区别？
- [ ] TTL是什么？

---

## 💡 第三阶段：核心模块深入（第5-6周，20小时）

### 目标：掌握项目的核心技术亮点

### 模块1：时间轮调度器（6小时）

**理论学习（2小时）：**
- 什么是时间轮？
- 时间轮 vs Timer的优势
- 多层时间轮
- Netty的时间轮实现

**资源：**
```
1. 《Netty权威指南》- 时间轮章节
2. 博客：https://www.jianshu.com/p/f4122c868e1c
```

**代码阅读（3小时）：**
```
文件：server/internal/scheduler/timewheel/timewheel.go

关键点：
1. 数据结构设计（slots []list, currentPos）
2. AddTask方法（计算槽位和圈数）
3. Start方法（ticker定时触发）
4. 触发任务的逻辑
```

**实践任务（1小时）：**
```go
// 手写一个简化版时间轮
type TimeWheel struct {
    slots      []*list.List
    slotNum    int
    interval   time.Duration
    currentPos int
}

// 实现AddTask和Start方法
```

**面试问题准备：**
```
Q1: 时间轮的时间复杂度是多少？
A: 添加任务O(1)，执行任务O(1)，比堆实现的Timer O(logN)更快

Q2: 如果要支持超过1小时的任务怎么办？
A: 使用圈数（circle）记录，每次滴答减1，减到0才触发

Q3: 为什么不用系统的time.Timer？
A: Timer底层是最小堆，大量定时器时性能差，时间轮O(1)更高效

Q4: 如果任务执行时间超过间隔怎么办？
A: 使用Goroutine池异步执行，不阻塞时间轮滴答
```

### 模块2：一致性哈希（4小时）

**理论学习（1.5小时）：**
- 一致性哈希原理
- 虚拟节点的作用
- 负载均衡算法对比

**资源：**
```
1. 《分布式系统原理与范型》- 一致性哈希章节
2. 动画演示：https://www.toptal.com/big-data/consistent-hashing
```

**代码阅读（1.5小时）：**
```
文件：server/internal/scheduler/router/router.go

关键点：
1. 哈希环的构建（虚拟节点）
2. 查找节点算法（二分查找）
3. 节点上下线处理
```

**实践任务（1小时）：**
```go
// 手写一个简化版一致性哈希
type ConsistentHash struct {
    circle       map[uint32]string // 哈希环
    sortedKeys   []uint32          // 排序的哈希值
    virtualNodes int               // 虚拟节点数
}

// 实现Add、Remove、Get方法
```

**面试问题准备：**
```
Q1: 为什么要用一致性哈希？
A: 节点变化时，最小化数据迁移（只影响相邻节点）

Q2: 虚拟节点的作用？
A: 解决数据倾斜问题，让负载更均匀（物理节点越少越需要）

Q3: 如何快速查找节点？
A: 哈希环用有序数组存储，二分查找O(logN)

Q4: 和轮询、随机有什么区别？
A: 一致性哈希保证相同任务总是路由到相同节点，有状态场景更好
```

### 模块3：分布式锁（3小时）

**理论学习（1小时）：**
- 分布式锁的必要性
- Redis分布式锁实现
- Lua脚本原子性
- 锁的续期和自动释放

**资源：**
```
1. Redis官方文档：https://redis.io/docs/manual/patterns/distributed-locks/
2. Redlock算法
```

**代码阅读（1小时）：**
```
文件：server/internal/common/lock/redis_lock.go

关键点：
1. SET NX EX命令（原子性）
2. Lua脚本释放锁（校验owner）
3. 自动续期机制
4. 避免死锁
```

**实践任务（1小时）：**
```
任务1：用Redis实现一个简单的分布式锁
任务2：测试多个Goroutine并发获取锁
任务3：模拟锁超时自动释放
```

**面试问题准备：**
```
Q1: 为什么需要分布式锁？
A: 防止多个调度器节点同时触发同一个任务（重复执行）

Q2: 为什么用Lua脚本释放锁？
A: 保证"检查owner+删除key"的原子性，避免误删别人的锁

Q3: 如果业务执行时间超过锁超时怎么办？
A: 启动后台Goroutine定期续期（watchdog）

Q4: Redis挂了怎么办？
A: 可以用Redlock算法（多个Redis实例），但会增加复杂度
```

### 模块4：Goroutine池（3小时）

**理论学习（1小时）：**
- 为什么需要协程池？
- 池化技术的优势
- 如何优雅关闭

**代码阅读（1.5小时）：**
```
文件：server/internal/executor/pool/pool.go

关键点：
1. 任务队列（channel）
2. Worker启动和停止
3. WaitGroup等待任务完成
4. Context取消机制
```

**实践任务（0.5小时）：**
```go
// 手写一个简化版Goroutine池
type Pool struct {
    workers   int
    taskQueue chan func()
    wg        sync.WaitGroup
    ctx       context.Context
    cancel    context.CancelFunc
}

// 实现Submit、Stop、Wait方法
```

**面试问题准备：**
```
Q1: 为什么不直接go func()？
A: 无限制创建协程会导致内存耗尽，池化可以控制并发数

Q2: 如果任务队列满了怎么办？
A: 阻塞等待 or 拒绝策略 or 扩容（根据业务选择）

Q3: 如何实现优雅关闭？
A: 1. 停止接收新任务 2. 等待现有任务完成 3. 取消超时任务

Q4: 和Java线程池有什么区别？
A: Go协程更轻量（2KB vs 1MB），调度在用户态，切换成本低
```

### 模块5：DAG工作流（4小时）

**理论学习（1.5小时）：**
- DAG（有向无环图）
- 拓扑排序算法（Kahn算法）
- 循环依赖检测

**资源：**
```
1. 《算法导论》- 图算法章节
2. LeetCode 207. 课程表（拓扑排序）
```

**代码阅读（1.5小时）：**
```
文件：server/internal/scheduler/dag/dag.go

关键点：
1. 构建邻接表
2. 计算入度
3. BFS遍历
4. 循环依赖检测
```

**实践任务（1小时）：**
```
任务1：手写Kahn拓扑排序算法
任务2：设计一个任务依赖场景（A→B→C, A→D→C）
任务3：画出DAG图
```

**面试问题准备：**
```
Q1: 什么是DAG？
A: 有向无环图，表示任务的依赖关系（前置任务必须先完成）

Q2: 如何检测循环依赖？
A: 拓扑排序后，如果还有入度不为0的节点，说明有环

Q3: 如何并行执行？
A: 入度为0的任务可以并行执行（没有依赖）

Q4: 使用场景？
A: 数据处理管道、构建系统、工作流引擎
```

---

## 📊 第四阶段：可观测性实战（第7-8周，15小时）

### 目标：深入理解监控、追踪、日志三大支柱

### 1. Prometheus监控（5小时）

**理论学习（2小时）：**
- Prometheus架构和数据模型
- 指标类型（Counter, Gauge, Histogram, Summary）
- PromQL查询语言
- 抓取和存储机制

**资源：**
```
1. Prometheus官方文档：https://prometheus.io/docs/
2. 《Prometheus监控实战》
```

**代码阅读（1.5小时）：**
```
文件：server/pkg/metrics/metrics.go
文件：server/internal/middleware/prometheus.go

关键点：
1. 指标定义（promauto）
2. Label使用（WithLabelValues）
3. 中间件埋点
4. HTTP暴露 /metrics
```

**实践任务（1.5小时）：**
```
任务1：访问 http://localhost:9090
任务2：执行PromQL查询：
    - 任务执行总数
    - 任务成功率
    - P95执行耗时
    - 在线执行器数量
任务3：在Grafana中创建一个自定义Dashboard
```

**面试问题准备：**
```
Q1: Prometheus的4种指标类型分别用在什么场景？
A: Counter-累计值 Gauge-瞬时值 Histogram-分布 Summary-分位数

Q2: 如何计算任务成功率？
A: sum(rate(..{status="success"}[5m])) / sum(rate(..[5m]))

Q3: 为什么要用Label？
A: 多维度查询，相同指标按不同维度聚合（如按task_id分组）

Q4: Pull vs Push模式的优缺点？
A: Pull-服务发现简单,避免推送风暴 Push-短任务友好,实时性好
```

### 2. OpenTelemetry追踪（5小时）

**理论学习（2小时）：**
- 分布式追踪原理
- Span和Trace的关系
- Context传播机制
- W3C Trace Context标准

**资源：**
```
1. OpenTelemetry官方文档：https://opentelemetry.io/docs/
2. 《分布式系统观测性》
```

**代码阅读（1.5小时）：**
```
文件：server/pkg/tracing/tracing.go

关键点：
1. TracerProvider初始化
2. OTLP导出器配置
3. Span创建和结束
4. 属性和事件添加
5. Context传递
```

**实践任务（1.5小时）：**
```
任务1：访问 http://localhost:16686
任务2：手动触发一个任务
任务3：在Jaeger中找到完整的执行链路
任务4：查看每个Span的详细信息（耗时、标签）
任务5：理解父子Span的关系
```

**面试问题准备：**
```
Q1: 什么是分布式追踪？
A: 追踪一个请求在分布式系统中的完整路径和耗时

Q2: Trace、Span、Context的关系？
A: Trace=完整链路 Span=链路中的一段 Context=传递的上下文

Q3: 如何跨服务传递TraceID？
A: HTTP Header传递 W3C标准: traceparent, tracestate

Q4: 和日志有什么区别？
A: 追踪关注链路和性能，日志关注详细事件和错误
```

### 3. Kafka消息队列（3小时）

**理论学习（1小时）：**
- Kafka架构（Broker, Topic, Partition）
- 消息顺序性和可靠性
- Consumer Group
- 高吞吐原理

**代码阅读（1小时）：**
```
文件：server/pkg/kafka/kafka.go

关键点：
1. Producer配置（压缩、重试）
2. Consumer配置（offset管理）
3. 同步发送 vs 异步发送
4. 错误处理
```

**实践任务（1小时）：**
```
任务1：查看Kafka中的主题
docker exec -it scheduler-kafka kafka-topics --list --bootstrap-server localhost:9092

任务2：消费task.trigger主题的消息
docker exec -it scheduler-kafka kafka-console-consumer \
  --bootstrap-server localhost:9092 \
  --topic task.trigger --from-beginning

任务3：理解5个主题的用途
```

**面试问题准备：**
```
Q1: 为什么要用Kafka？
A: 异步解耦、削峰填谷、高吞吐、持久化、支持回放

Q2: 如何保证消息不丢失？
A: Producer acks=all Consumer手动提交offset

Q3: 分区的作用？
A: 并行消费、负载均衡、顺序保证（同一分区有序）

Q4: 和RabbitMQ的区别？
A: Kafka-高吞吐日志型 RabbitMQ-低延迟任务型
```

### 4. ClickHouse数据仓库（2小时）

**理论学习（1小时）：**
- 列式存储 vs 行式存储
- MergeTree引擎
- 分区和TTL
- OLAP vs OLTP

**代码阅读（0.5小时）：**
```
文件：server/pkg/clickhouse/clickhouse.go
文件：deployments/clickhouse/init.sql

关键点：
1. 表结构设计（分区键、排序键）
2. TTL自动清理
3. 批量插入
```

**实践任务（0.5小时）：**
```
任务1：进入ClickHouse容器
docker exec -it scheduler-clickhouse clickhouse-client

任务2：查询任务执行统计
SELECT 
    toDate(trigger_time) as date,
    count() as total,
    countIf(status = 3) as success
FROM task_instance_history
WHERE trigger_time >= today() - 7
GROUP BY date
ORDER BY date;

任务3：查询慢任务Top10
```

**面试问题准备：**
```
Q1: 为什么要用ClickHouse？
A: 列式存储，OLAP场景查询快（亿级数据秒级响应）

Q2: 列式存储的优势？
A: 只读需要的列、压缩率高、向量化执行

Q3: 为什么不全用MySQL？
A: MySQL是行式OLTP库，大数据分析慢；ClickHouse是列式OLAP库

Q4: 冷热分离的好处？
A: MySQL存热数据快速读写，ClickHouse存冷数据高效分析
```

---

## 🎤 第五阶段：面试准备强化（第9-10周，10小时）

### 目标：准备面试中的各种问题

### 1. 项目介绍话术（3小时）

**30秒电梯演讲（背诵）：**
```
这是一个企业级分布式任务调度系统。核心亮点：

1. 完整可观测性：Prometheus监控 + OpenTelemetry追踪 + FluentBit日志
2. 消息驱动：Kafka解耦，异步化，吞吐量提升2倍
3. 冷热分离：MySQL+ClickHouse，查询性能提升30倍
4. O(1)时间轮：高效调度，支持日均100万+任务
```

**3分钟详细介绍（练习）：**
```
[背景] 为什么做这个项目？
[架构] 整体架构是什么样的？
[技术栈] 用了哪些技术？为什么选它们？
[亮点] 有哪些技术亮点？
[收获] 学到了什么？遇到什么困难？
```

**STAR模型回答（准备3个故事）：**
```
故事1：如何实现高性能调度
Situation: 任务量大，Timer性能差
Task: 优化调度性能
Action: 实现时间轮算法，O(1)复杂度
Result: 单机支持10万+任务，延迟<100ms

故事2：如何保证可观测性
Situation: 分布式系统故障难定位
Task: 构建完整的可观测性体系
Action: 集成Prometheus/OpenTelemetry/ClickHouse
Result: 故障定位时间从1小时降到5分钟

故事3：如何优化数据库性能
Situation: MySQL存储历史数据查询慢
Task: 优化查询性能
Action: 冷热分离，ClickHouse存历史数据
Result: 查询性能提升30倍
```

### 2. 高频问题准备（4小时）

**分类整理100个问题，每个准备30秒答案**

#### 架构设计类（20题）

```
Q1: 为什么要做这个项目？
A: 学习分布式系统设计，积累实战经验，为跳槽做准备

Q2: 为什么选择Go语言？
A: 并发性能好、协程轻量、云原生标准、部署简单

Q3: 如何保证高可用？
A: 多节点部署、心跳检测、故障转移、自动重试

Q4: 如何扩展？
A: 调度器和执行器都可横向扩展，通过Kafka解耦

Q5: 单点故障怎么处理？
A: 调度器多实例+分布式锁，执行器心跳检测+故障转移

...（继续准备15个）
```

#### 性能优化类（15题）

```
Q1: 如何提升调度性能？
A: 时间轮O(1)算法、Goroutine池、连接池、批量操作

Q2: 如何提升数据库性能？
A: 索引优化、读写分离、冷热分离、批量插入

Q3: 如何处理大量并发？
A: Goroutine池限流、令牌桶限流、熔断降级

Q4: 如何减少网络开销？
A: Kafka批量发送、消息压缩、本地缓存

Q5: 如何优化内存使用？
A: 对象池、及时释放、避免内存泄漏、pprof分析

...（继续准备10个）
```

#### 技术细节类（30题）

```
Q1: 时间轮如何实现？
A: 循环数组+链表，槽位=delay%slots，圈数=delay/slots

Q2: 一致性哈希如何实现？
A: 哈希环+虚拟节点+二分查找

Q3: 分布式锁如何实现？
A: Redis SET NX EX + Lua脚本释放 + watchdog续期

Q4: DAG如何实现？
A: 邻接表+入度表+Kahn拓扑排序+BFS遍历

Q5: Goroutine池如何实现？
A: Channel任务队列 + Worker协程 + WaitGroup等待

...（继续准备25个）
```

#### 可观测性类（15题）

```
Q1: Prometheus的4种指标类型？
A: Counter累计 Gauge瞬时 Histogram分布 Summary分位数

Q2: 如何计算P95延迟？
A: histogram_quantile(0.95, rate(..._bucket[5m]))

Q3: OpenTelemetry如何传递Context？
A: HTTP Header: traceparent (trace-id, span-id)

Q4: Span和Trace的关系？
A: Trace是完整链路，Span是链路中的一段，多个Span组成Trace

Q5: 为什么要冷热分离？
A: MySQL适合OLTP（频繁读写），ClickHouse适合OLAP（分析查询）

...（继续准备10个）
```

#### 场景设计类（20题）

```
Q1: 如果任务执行失败怎么办？
A: 自动重试3次+告警通知+人工介入

Q2: 如果执行器宕机怎么办？
A: 心跳检测+故障转移+重新路由

Q3: 如果MySQL宕机怎么办？
A: 主从切换+读写分离+ClickHouse查询历史数据

Q4: 如果Kafka消息积压怎么办？
A: 增加Consumer实例+增加分区数+扩容Kafka集群

Q5: 如何防止任务重复执行？
A: Redis分布式锁+MySQL唯一索引+幂等性设计

...（继续准备15个）
```

### 3. 画图能力（2小时）

**练习画以下7张图（白板/纸上）：**

1. **系统架构图**：前端→API→Service→Repository→DB
2. **时间轮结构图**：循环数组+链表
3. **一致性哈希图**：哈希环+虚拟节点
4. **DAG任务图**：A→B→C依赖关系
5. **Kafka消息流转图**：5个主题的数据流
6. **冷热分离图**：MySQL ↔ ClickHouse
7. **链路追踪图**：HTTP→Service→DB→Kafka

**要求：**
- 5分钟内画完
- 结构清晰
- 能边画边讲

### 4. 代码演示（1小时）

**准备3段核心代码演示：**

1. **时间轮核心逻辑**（5分钟讲解）
2. **分布式锁实现**（5分钟讲解）
3. **Prometheus指标埋点**（5分钟讲解）

**要求：**
- 打开IDE，能快速定位到代码位置
- 能指着代码逐行解释
- 能回答面试官的追问

---

## 🎯 第六阶段：模拟面试（第11-12周，10小时）

### 目标：实战演练，查漏补缺

### 1. 自我模拟面试（5小时）

**每天1小时，录屏练习：**

**Day 1: 项目介绍**
- 录制3分钟项目介绍视频
- 回看，找出问题（口头禅、停顿、逻辑不清）
- 重新录制，直到流畅

**Day 2: 白板画图**
- 设置10分钟计时
- 画出7张核心图
- 边画边讲解

**Day 3: 技术细节提问**
- 准备30个问题卡片
- 随机抽取，30秒内回答
- 记录卡壳的问题

**Day 4: 场景设计**
- 准备5个场景题
- 15分钟内给出完整方案
- 画图+讲解

**Day 5: 代码走读**
- 打开项目，随机选3个文件
- 10分钟内讲清楚核心逻辑

### 2. 找人模拟面试（5小时）

**找3个朋友/同事扮演面试官：**

**第1轮（2小时）：**
- 提供问题清单给面试官
- 完整走一遍面试流程
- 记录所有卡壳的地方

**第2轮（2小时）：**
- 针对第1轮的问题，重点准备
- 换一个面试官，再走一遍
- 看是否有进步

**第3轮（1小时）：**
- 最终检验
- 要求面试官提出刁钻问题
- 测试临场应变能力

---

## 📝 学习检查清单（总表）

### 基础技术（第1-2周）

- [ ] Go语言：Goroutine、Channel、Context、Interface
- [ ] Gin框架：路由、中间件、请求处理
- [ ] Redis：数据类型、分布式锁、Lua脚本
- [ ] MySQL/GORM：CRUD、关联查询、事务、索引
- [ ] Docker：Dockerfile、docker-compose、网络

### 项目整体（第3-4周）

- [ ] 阅读完ARCHITECTURE.md和README.md
- [ ] 成功启动项目，访问所有服务
- [ ] 创建测试任务，观察执行过程
- [ ] 理解5个核心流程（登录、创建、调度、DAG、归档）

### 核心模块（第5-6周）

- [ ] 时间轮：原理、代码、手写实现
- [ ] 一致性哈希：原理、代码、手写实现
- [ ] 分布式锁：原理、代码、手写实现
- [ ] Goroutine池：原理、代码、手写实现
- [ ] DAG工作流：原理、代码、手写实现

### 可观测性（第7-8周）

- [ ] Prometheus：指标类型、PromQL、Grafana
- [ ] OpenTelemetry：Trace、Span、Context、Jaeger
- [ ] Kafka：架构、主题、消费模型
- [ ] ClickHouse：列式存储、MergeTree、TTL

### 面试准备（第9-12周）

- [ ] 30秒电梯演讲（背诵）
- [ ] 3分钟详细介绍（练习10遍）
- [ ] STAR模型3个故事（准备）
- [ ] 100个高频问题（整理+回答）
- [ ] 7张架构图（能画+能讲）
- [ ] 3段核心代码（能讲+能演示）
- [ ] 模拟面试3轮（录屏+复盘）

---

## 🎁 学习资源汇总

### 书籍推荐

1. **Go语言**
   - 《Go语言圣经》（必读）
   - 《Go语言并发之道》

2. **分布式系统**
   - 《分布式系统原理与范型》
   - 《设计数据密集型应用》（DDIA）

3. **可观测性**
   - 《Prometheus监控实战》
   - 《分布式系统观测性》

4. **算法**
   - 《算法导论》（图算法章节）

### 在线资源

1. **官方文档**
   - Go: https://go.dev/doc/
   - Gin: https://gin-gonic.com/docs/
   - Prometheus: https://prometheus.io/docs/
   - OpenTelemetry: https://opentelemetry.io/docs/
   - Kafka: https://kafka.apache.org/documentation/

2. **视频课程**
   - B站：Go语言入门到精通
   - B站：Prometheus监控实战
   - YouTube：OpenTelemetry Tutorial

3. **博客文章**
   - 时间轮算法详解
   - 一致性哈希原理与实现
   - 分布式锁的8种实现方式
   - ClickHouse vs MySQL性能对比

### 工具推荐

1. **画图工具**
   - draw.io（免费）
   - ProcessOn（在线）
   - Excalidraw（手绘风格）

2. **学习辅助**
   - Anki（记忆卡片）
   - Notion（笔记整理）
   - OBS Studio（录屏）

---

## 🏆 最终目标达成标准

### 必须能做到：

✅ **30秒内**讲清楚项目是什么、用了什么技术、有什么亮点

✅ **3分钟内**详细介绍项目背景、架构、实现、收获

✅ **5分钟内**画出任意一张架构图并讲解

✅ **10分钟内**讲清楚任意一个核心模块的实现

✅ **30秒内**回答任意一个高频问题

✅ **临场应变**能应对面试官的追问和刁钻问题

### 检验方式：

1. 找3个朋友模拟面试，都能通过
2. 录制项目介绍视频，自己看不卡壳
3. 准备的100个问题，随机抽取都能答
4. 白板画图，5分钟内画完7张图

---

## 💪 每日学习建议

### 工作日（每天1.5小时）

- **早上**：30分钟背诵+记忆（电梯演讲、高频问题）
- **晚上**：1小时实战（读代码、写代码、画图）

### 周末（每天4小时）

- **上午**：2小时深入学习（理论+代码）
- **下午**：1小时实践练习（手写算法、模拟面试）
- **晚上**：1小时整理笔记（总结+复盘）

---

**记住：面试官想听的不是你会多少技术，而是你如何用这些技术解决问题！**

**祝你学习顺利，面试成功！🎉**

