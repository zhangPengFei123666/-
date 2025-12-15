package clickhouse

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/ClickHouse/clickhouse-go/v2"

	"distributed-scheduler/pkg/logger"
)

// ClickHouseConfig ClickHouse配置
type ClickHouseConfig struct {
	Enable   bool   `mapstructure:"enable"`
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Database string `mapstructure:"database"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
}

var (
	db *sql.DB
	cfg *ClickHouseConfig
)

// InitClickHouse 初始化ClickHouse
func InitClickHouse(config *ClickHouseConfig) error {
	if !config.Enable {
		logger.Info("ClickHouse未启用")
		return nil
	}

	cfg = config

	// 构建DSN
	dsn := fmt.Sprintf("clickhouse://%s:%s@%s:%d/%s?dial_timeout=10s&max_execution_time=60",
		config.Username,
		config.Password,
		config.Host,
		config.Port,
		config.Database,
	)

	// 打开连接
	var err error
	db, err = sql.Open("clickhouse", dsn)
	if err != nil {
		return fmt.Errorf("连接ClickHouse失败: %w", err)
	}

	// 测试连接
	if err := db.Ping(); err != nil {
		return fmt.Errorf("ClickHouse连接测试失败: %w", err)
	}

	// 创建表（如果不存在）
	if err := createTables(); err != nil {
		return fmt.Errorf("创建ClickHouse表失败: %w", err)
	}

	logger.Info("ClickHouse初始化成功",
		logger.String("host", config.Host),
		logger.Int("port", config.Port),
		logger.String("database", config.Database),
	)

	return nil
}

// createTables 创建表
func createTables() error {
	ctx := context.Background()

	// 任务实例历史表
	instanceTableSQL := `
	CREATE TABLE IF NOT EXISTS task_instance_history (
		id UInt64,
		task_id UInt64,
		group_id UInt64,
		executor_handler String,
		executor_param String,
		shard_index Int32,
		shard_total Int32,
		trigger_type Int8,
		trigger_time DateTime,
		status Int8,
		start_time DateTime,
		end_time DateTime,
		duration Int32,
		result String,
		error String,
		created_at DateTime,
		updated_at DateTime
	) ENGINE = MergeTree()
	PARTITION BY toYYYYMM(trigger_time)
	ORDER BY (task_id, trigger_time)
	TTL trigger_time + INTERVAL 90 DAY
	SETTINGS index_granularity = 8192
	`

	if _, err := db.ExecContext(ctx, instanceTableSQL); err != nil {
		return fmt.Errorf("创建task_instance_history表失败: %w", err)
	}

	// 任务执行统计表（物化视图）
	statsTableSQL := `
	CREATE TABLE IF NOT EXISTS task_execution_stats (
		task_id UInt64,
		date Date,
		total_count UInt64,
		success_count UInt64,
		failed_count UInt64,
		timeout_count UInt64,
		avg_duration Float64,
		max_duration Int32,
		min_duration Int32
	) ENGINE = SummingMergeTree()
	PARTITION BY toYYYYMM(date)
	ORDER BY (task_id, date)
	SETTINGS index_granularity = 8192
	`

	if _, err := db.ExecContext(ctx, statsTableSQL); err != nil {
		return fmt.Errorf("创建task_execution_stats表失败: %w", err)
	}

	// 任务日志表
	logTableSQL := `
	CREATE TABLE IF NOT EXISTS task_logs (
		id UInt64,
		instance_id UInt64,
		task_id UInt64,
		log_time DateTime64(3),
		level String,
		message String
	) ENGINE = MergeTree()
	PARTITION BY toYYYYMM(log_time)
	ORDER BY (instance_id, log_time)
	TTL log_time + INTERVAL 30 DAY
	SETTINGS index_granularity = 8192
	`

	if _, err := db.ExecContext(ctx, logTableSQL); err != nil {
		return fmt.Errorf("创建task_logs表失败: %w", err)
	}

	return nil
}

// Close 关闭连接
func Close() {
	if db != nil {
		db.Close()
		logger.Info("ClickHouse连接已关闭")
	}
}

// IsEnabled 是否启用ClickHouse
func IsEnabled() bool {
	return cfg != nil && cfg.Enable
}

// TaskInstance 任务实例（用于归档）
type TaskInstance struct {
	ID              uint64
	TaskID          uint64
	GroupID         uint64
	ExecutorHandler string
	ExecutorParam   string
	ShardIndex      int32
	ShardTotal      int32
	TriggerType     int8
	TriggerTime     time.Time
	Status          int8
	StartTime       *time.Time
	EndTime         *time.Time
	Duration        int32
	Result          string
	Error           string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// InsertTaskInstance 插入任务实例
func InsertTaskInstance(ctx context.Context, instance *TaskInstance) error {
	if !IsEnabled() {
		return nil
	}

	query := `
		INSERT INTO task_instance_history (
			id, task_id, group_id, executor_handler, executor_param,
			shard_index, shard_total, trigger_type, trigger_time,
			status, start_time, end_time, duration, result, error,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := db.ExecContext(ctx, query,
		instance.ID,
		instance.TaskID,
		instance.GroupID,
		instance.ExecutorHandler,
		instance.ExecutorParam,
		instance.ShardIndex,
		instance.ShardTotal,
		instance.TriggerType,
		instance.TriggerTime,
		instance.Status,
		instance.StartTime,
		instance.EndTime,
		instance.Duration,
		instance.Result,
		instance.Error,
		instance.CreatedAt,
		instance.UpdatedAt,
	)

	if err != nil {
		logger.Error("插入ClickHouse失败",
			logger.Uint64("instance_id", instance.ID),
			logger.String("error", err.Error()),
		)
		return err
	}

	return nil
}

// BatchInsertTaskInstances 批量插入任务实例
func BatchInsertTaskInstances(ctx context.Context, instances []*TaskInstance) error {
	if !IsEnabled() || len(instances) == 0 {
		return nil
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO task_instance_history (
			id, task_id, group_id, executor_handler, executor_param,
			shard_index, shard_total, trigger_type, trigger_time,
			status, start_time, end_time, duration, result, error,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, instance := range instances {
		_, err := stmt.ExecContext(ctx,
			instance.ID,
			instance.TaskID,
			instance.GroupID,
			instance.ExecutorHandler,
			instance.ExecutorParam,
			instance.ShardIndex,
			instance.ShardTotal,
			instance.TriggerType,
			instance.TriggerTime,
			instance.Status,
			instance.StartTime,
			instance.EndTime,
			instance.Duration,
			instance.Result,
			instance.Error,
			instance.CreatedAt,
			instance.UpdatedAt,
		)
		if err != nil {
			logger.Error("批量插入ClickHouse失败",
				logger.Uint64("instance_id", instance.ID),
				logger.String("error", err.Error()),
			)
			return err
		}
	}

	return tx.Commit()
}

// TaskLog 任务日志
type TaskLog struct {
	ID         uint64
	InstanceID uint64
	TaskID     uint64
	LogTime    time.Time
	Level      string
	Message    string
}

// InsertTaskLog 插入任务日志
func InsertTaskLog(ctx context.Context, log *TaskLog) error {
	if !IsEnabled() {
		return nil
	}

	query := `
		INSERT INTO task_logs (id, instance_id, task_id, log_time, level, message)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	_, err := db.ExecContext(ctx, query,
		log.ID,
		log.InstanceID,
		log.TaskID,
		log.LogTime,
		log.Level,
		log.Message,
	)

	return err
}

// GetTaskExecutionStats 获取任务执行统计
func GetTaskExecutionStats(ctx context.Context, taskID uint64, startDate, endDate time.Time) ([]map[string]interface{}, error) {
	if !IsEnabled() {
		return nil, fmt.Errorf("ClickHouse未启用")
	}

	query := `
		SELECT
			toDate(trigger_time) as date,
			count() as total_count,
			countIf(status = 2) as success_count,
			countIf(status = 3) as failed_count,
			countIf(status = 4) as timeout_count,
			avg(duration) as avg_duration,
			max(duration) as max_duration,
			min(duration) as min_duration
		FROM task_instance_history
		WHERE task_id = ?
		  AND trigger_time >= ?
		  AND trigger_time < ?
		GROUP BY date
		ORDER BY date
	`

	rows, err := db.QueryContext(ctx, query, taskID, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		var (
			date         time.Time
			totalCount   uint64
			successCount uint64
			failedCount  uint64
			timeoutCount uint64
			avgDuration  float64
			maxDuration  int32
			minDuration  int32
		)

		if err := rows.Scan(&date, &totalCount, &successCount, &failedCount, &timeoutCount, &avgDuration, &maxDuration, &minDuration); err != nil {
			return nil, err
		}

		results = append(results, map[string]interface{}{
			"date":          date.Format("2006-01-02"),
			"total_count":   totalCount,
			"success_count": successCount,
			"failed_count":  failedCount,
			"timeout_count": timeoutCount,
			"avg_duration":  avgDuration,
			"max_duration":  maxDuration,
			"min_duration":  minDuration,
		})
	}

	return results, nil
}

