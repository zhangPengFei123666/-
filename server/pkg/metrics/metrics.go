package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// 确保所有指标在包初始化时注册

var (
	// 任务相关指标
	TaskTotal = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "scheduler_task_total",
			Help: "当前任务总数",
		},
		[]string{"status"}, // enabled, disabled
	)

	TaskExecutionTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "scheduler_task_execution_total",
			Help: "任务执行总次数",
		},
		[]string{"task_id", "task_name", "status"}, // success, failed, timeout
	)

	TaskExecutionDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "scheduler_task_execution_duration_seconds",
			Help:    "任务执行耗时（秒）",
			Buckets: []float64{0.1, 0.5, 1, 2, 5, 10, 30, 60, 120, 300},
		},
		[]string{"task_id", "task_name"},
	)

	// 时间轮指标
	TimeWheelTaskCount = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "scheduler_timewheel_task_count",
			Help: "时间轮中的任务数量",
		},
	)

	TimeWheelTickDuration = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "scheduler_timewheel_tick_duration_seconds",
			Help:    "时间轮滴答耗时（秒）",
			Buckets: prometheus.DefBuckets,
		},
	)

	// 执行器指标
	ExecutorTotal = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "scheduler_executor_total",
			Help: "执行器总数",
		},
		[]string{"status"}, // online, offline
	)

	ExecutorHeartbeatTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "scheduler_executor_heartbeat_total",
			Help: "执行器心跳总次数",
		},
		[]string{"executor_id", "app_name"},
	)

	// Goroutine池指标
	GoroutinePoolSize = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "scheduler_goroutine_pool_size",
			Help: "Goroutine池大小",
		},
	)

	GoroutinePoolRunning = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "scheduler_goroutine_pool_running",
			Help: "正在运行的Goroutine数量",
		},
	)

	GoroutinePoolWaiting = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "scheduler_goroutine_pool_waiting",
			Help: "等待中的任务数量",
		},
	)

	// 路由策略指标
	RouterStrategyTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "scheduler_router_strategy_total",
			Help: "路由策略使用次数",
		},
		[]string{"strategy"}, // round_robin, random, consistent_hash, least_used, failover
	)

	// 分布式锁指标
	DistributedLockTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "scheduler_distributed_lock_total",
			Help: "分布式锁操作次数",
		},
		[]string{"operation", "status"}, // operation: acquire/release, status: success/failed
	)

	DistributedLockDuration = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "scheduler_distributed_lock_duration_seconds",
			Help:    "分布式锁持有时长（秒）",
			Buckets: []float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1, 5},
		},
	)

	// 数据库指标
	DBQueryTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "scheduler_db_query_total",
			Help: "数据库查询总次数",
		},
		[]string{"operation", "table", "status"}, // operation: select/insert/update/delete
	)

	DBQueryDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "scheduler_db_query_duration_seconds",
			Help:    "数据库查询耗时（秒）",
			Buckets: []float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1},
		},
		[]string{"operation", "table"},
	)

	// Redis指标
	RedisCommandTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "scheduler_redis_command_total",
			Help: "Redis命令执行次数",
		},
		[]string{"command", "status"}, // command: get/set/del/etc
	)

	RedisCommandDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "scheduler_redis_command_duration_seconds",
			Help:    "Redis命令执行耗时（秒）",
			Buckets: []float64{0.0001, 0.0005, 0.001, 0.005, 0.01, 0.05, 0.1},
		},
		[]string{"command"},
	)

	// HTTP指标
	HTTPRequestTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "scheduler_http_request_total",
			Help: "HTTP请求总数",
		},
		[]string{"method", "path", "status"},
	)

	HTTPRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "scheduler_http_request_duration_seconds",
			Help:    "HTTP请求耗时（秒）",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)

	// Kafka指标（新增）
	KafkaProducerTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "scheduler_kafka_producer_total",
			Help: "Kafka消息生产总数",
		},
		[]string{"topic", "status"}, // success, failed
	)

	KafkaConsumerTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "scheduler_kafka_consumer_total",
			Help: "Kafka消息消费总数",
		},
		[]string{"topic", "status"}, // success, failed
	)

	KafkaMessageProcessDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "scheduler_kafka_message_process_duration_seconds",
			Help:    "Kafka消息处理耗时（秒）",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"topic"},
	)
)

// RecordTaskExecution 记录任务执行
func RecordTaskExecution(taskID, taskName, status string, duration float64) {
	TaskExecutionTotal.WithLabelValues(taskID, taskName, status).Inc()
	TaskExecutionDuration.WithLabelValues(taskID, taskName).Observe(duration)
}

// RecordRouterStrategy 记录路由策略使用
func RecordRouterStrategy(strategy string) {
	RouterStrategyTotal.WithLabelValues(strategy).Inc()
}

// RecordDistributedLock 记录分布式锁操作
func RecordDistributedLock(operation, status string, duration float64) {
	DistributedLockTotal.WithLabelValues(operation, status).Inc()
	if operation == "acquire" && status == "success" {
		DistributedLockDuration.Observe(duration)
	}
}

