package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"distributed-scheduler/internal/config"
	"distributed-scheduler/internal/router"
	"distributed-scheduler/pkg/clickhouse"
	"distributed-scheduler/pkg/kafka"
	"distributed-scheduler/pkg/logger"
	"distributed-scheduler/pkg/mysql"
	"distributed-scheduler/pkg/redis"
	"distributed-scheduler/pkg/tracing"
)

var configFile = flag.String("config", "config.yaml", "配置文件路径，默认为config.yaml")

func main() {
	flag.Parse()

	// 加载配置
	cfg, err := config.LoadConfig(*configFile)
	if err != nil {
		fmt.Printf("加载配置文件失败: %v\n", err)
		os.Exit(1)
	}

	// 初始化日志
	if err := logger.InitLogger(&cfg.Log); err != nil {
		fmt.Printf("初始化日志失败: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("分布式任务调度系统启动中...")

	// 初始化MySQL
	if err := mysql.InitMySQL(&cfg.MySQL); err != nil {
		logger.Fatalf("初始化MySQL失败: %v", err)
	}
	defer mysql.Close()

	// 初始化Redis
	if err := redis.InitRedis(&cfg.Redis); err != nil {
		logger.Fatalf("初始化Redis失败: %v", err)
	}
	defer redis.Close()

	// 初始化OpenTelemetry链路追踪
	shutdownTracing, err := tracing.InitTracing(&tracing.TracingConfig{
		Enable:      cfg.Tracing.Enable,
		ServiceName: cfg.Tracing.ServiceName,
		Endpoint:    cfg.Tracing.Endpoint,
		Environment: cfg.Tracing.Environment,
	})
	if err != nil {
		logger.Warnf("初始化链路追踪失败: %v", err)
	} else {
		defer func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := shutdownTracing(ctx); err != nil {
				logger.Errorf("关闭链路追踪失败: %v", err)
			}
		}()
	}

	// 初始化Kafka
	if err := kafka.InitKafka(&kafka.KafkaConfig{
		Enable:  cfg.Kafka.Enable,
		Brokers: cfg.Kafka.Brokers,
		Version: cfg.Kafka.Version,
		Topics: kafka.Topics{
			TaskTrigger:     cfg.Kafka.Topics.TaskTrigger,
			TaskResult:      cfg.Kafka.Topics.TaskResult,
			TaskLog:         cfg.Kafka.Topics.TaskLog,
			TaskAlarm:       cfg.Kafka.Topics.TaskAlarm,
			InstanceArchive: cfg.Kafka.Topics.InstanceArchive,
		},
	}); err != nil {
		logger.Warnf("初始化Kafka失败: %v", err)
	} else {
		defer kafka.Close()
	}

	// 初始化ClickHouse
	if err := clickhouse.InitClickHouse(&clickhouse.ClickHouseConfig{
		Enable:   cfg.ClickHouse.Enable,
		Host:     cfg.ClickHouse.Host,
		Port:     cfg.ClickHouse.Port,
		Database: cfg.ClickHouse.Database,
		Username: cfg.ClickHouse.Username,
		Password: cfg.ClickHouse.Password,
	}); err != nil {
		logger.Warnf("初始化ClickHouse失败: %v", err)
	} else {
		defer clickhouse.Close()
	}

	// 设置路由
	r := router.SetupRouter(cfg.Server.Mode)

	// Prometheus指标端点
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// 启动HTTP服务
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  60 * time.Second,
		WriteTimeout: 60 * time.Second,
	}

	// 启动服务
	go func() {
		logger.Infof("HTTP服务启动成功，监听地址: %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("HTTP服务启动失败: %v", err)
		}
	}()

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("正在关闭服务...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Errorf("服务关闭失败: %v", err)
	}

	logger.Info("服务已关闭")
}

// admin / admin123
