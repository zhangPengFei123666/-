package config

import (
	"fmt"
	"github.com/spf13/viper"
)

// Config 全局配置结构体
type Config struct {
	Server     ServerConfig     `mapstructure:"server"`
	MySQL      MySQLConfig      `mapstructure:"mysql"`
	Redis      RedisConfig      `mapstructure:"redis"`
	JWT        JWTConfig        `mapstructure:"jwt"`
	Log        LogConfig        `mapstructure:"log"`
	Scheduler  SchedulerConfig  `mapstructure:"scheduler"`
	Executor   ExecutorConfig   `mapstructure:"executor"`
	Tracing    TracingConfig    `mapstructure:"tracing"`
	Kafka      KafkaConfig      `mapstructure:"kafka"`
	ClickHouse ClickHouseConfig `mapstructure:"clickhouse"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Mode string `mapstructure:"mode"`
	Port int    `mapstructure:"port"`
	Name string `mapstructure:"name"`
}

// MySQLConfig MySQL配置
type MySQLConfig struct {
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	Username     string `mapstructure:"username"`
	Password     string `mapstructure:"password"`
	Database     string `mapstructure:"database"`
	Charset      string `mapstructure:"charset"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
	LogMode      bool   `mapstructure:"log_mode"`
}

// DSN 生成MySQL连接字符串
func (m *MySQLConfig) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		m.Username, m.Password, m.Host, m.Port, m.Database, m.Charset)
}

// RedisConfig Redis配置
type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
	PoolSize int    `mapstructure:"pool_size"`
}

// Addr 获取Redis地址
func (r *RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret string `mapstructure:"secret"`
	Expire int64  `mapstructure:"expire"`
	Issuer string `mapstructure:"issuer"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level      string `mapstructure:"level"`
	Format     string `mapstructure:"format"`
	Output     string `mapstructure:"output"`
	FilePath   string `mapstructure:"file_path"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAge     int    `mapstructure:"max_age"`
	Compress   bool   `mapstructure:"compress"`
}

// SchedulerConfig 调度器配置
type SchedulerConfig struct {
	Enable          bool            `mapstructure:"enable"`
	TimeWheel       TimeWheelConfig `mapstructure:"time_wheel"`
	TriggerPoolSize int             `mapstructure:"trigger_pool_size"`
	PreReadTime     int             `mapstructure:"pre_read_time"`
}

// TimeWheelConfig 时间轮配置
type TimeWheelConfig struct {
	SlotNum  int `mapstructure:"slot_num"`
	Interval int `mapstructure:"interval"`
}

// ExecutorConfig 执行器配置
type ExecutorConfig struct {
	Enable            bool   `mapstructure:"enable"`
	AppName           string `mapstructure:"app_name"`
	Host              string `mapstructure:"host"`
	Port              int    `mapstructure:"port"`
	HeartbeatInterval int    `mapstructure:"heartbeat_interval"`
	MaxConcurrent     int    `mapstructure:"max_concurrent"`
	LogBatchSize      int    `mapstructure:"log_batch_size"`
	LogFlushInterval  int    `mapstructure:"log_flush_interval"`
}

// TracingConfig OpenTelemetry链路追踪配置
type TracingConfig struct {
	Enable      bool   `mapstructure:"enable"`
	ServiceName string `mapstructure:"service_name"`
	Endpoint    string `mapstructure:"endpoint"`
	Environment string `mapstructure:"environment"`
}

// KafkaConfig Kafka消息队列配置
type KafkaConfig struct {
	Enable  bool     `mapstructure:"enable"`
	Brokers []string `mapstructure:"brokers"`
	Version string   `mapstructure:"version"`
	Topics  Topics   `mapstructure:"topics"`
}

// Topics Kafka主题配置
type Topics struct {
	TaskTrigger     string `mapstructure:"task_trigger"`
	TaskResult      string `mapstructure:"task_result"`
	TaskLog         string `mapstructure:"task_log"`
	TaskAlarm       string `mapstructure:"task_alarm"`
	InstanceArchive string `mapstructure:"instance_archive"`
}

// ClickHouseConfig ClickHouse数据分析配置
type ClickHouseConfig struct {
	Enable   bool   `mapstructure:"enable"`
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Database string `mapstructure:"database"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
}

// 全局配置实例
var GlobalConfig *Config

// LoadConfig 加载配置文件
func LoadConfig(configPath string) (*Config, error) {
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	GlobalConfig = &config
	return &config, nil
}

// GetConfig 获取全局配置
func GetConfig() *Config {
	return GlobalConfig
}

