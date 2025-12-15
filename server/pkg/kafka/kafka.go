package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/IBM/sarama"

	"distributed-scheduler/pkg/logger"
	"distributed-scheduler/pkg/metrics"
)

// KafkaConfig Kafka配置
type KafkaConfig struct {
	Enable  bool     `mapstructure:"enable"`
	Brokers []string `mapstructure:"brokers"`
	Version string   `mapstructure:"version"`
	Topics  Topics   `mapstructure:"topics"`
}

// Topics Kafka主题配置
type Topics struct {
	TaskTrigger       string `mapstructure:"task_trigger"`
	TaskResult        string `mapstructure:"task_result"`
	TaskLog           string `mapstructure:"task_log"`
	TaskAlarm         string `mapstructure:"task_alarm"`
	InstanceArchive   string `mapstructure:"instance_archive"` // 实例归档到ClickHouse
}

var (
	producer sarama.SyncProducer
	consumer sarama.Consumer
	cfg      *KafkaConfig
)

// InitKafka 初始化Kafka
func InitKafka(config *KafkaConfig) error {
	if !config.Enable {
		logger.Info("Kafka未启用")
		return nil
	}

	cfg = config

	// 解析Kafka版本
	version, err := sarama.ParseKafkaVersion(config.Version)
	if err != nil {
		return fmt.Errorf("解析Kafka版本失败: %w", err)
	}

	// 生产者配置
	producerConfig := sarama.NewConfig()
	producerConfig.Version = version
	producerConfig.Producer.RequiredAcks = sarama.WaitForAll
	producerConfig.Producer.Retry.Max = 3
	producerConfig.Producer.Return.Successes = true
	producerConfig.Producer.Compression = sarama.CompressionSnappy

	// 创建生产者
	producer, err = sarama.NewSyncProducer(config.Brokers, producerConfig)
	if err != nil {
		return fmt.Errorf("创建Kafka生产者失败: %w", err)
	}

	// 消费者配置
	consumerConfig := sarama.NewConfig()
	consumerConfig.Version = version
	consumerConfig.Consumer.Return.Errors = true
	consumerConfig.Consumer.Offsets.Initial = sarama.OffsetNewest

	// 创建消费者
	consumer, err = sarama.NewConsumer(config.Brokers, consumerConfig)
	if err != nil {
		producer.Close()
		return fmt.Errorf("创建Kafka消费者失败: %w", err)
	}

	logger.Info("Kafka初始化成功", logger.Any("brokers", config.Brokers))
	return nil
}

// Close 关闭Kafka连接
func Close() {
	if producer != nil {
		producer.Close()
	}
	if consumer != nil {
		consumer.Close()
	}
	logger.Info("Kafka连接已关闭")
}

// ProduceMessage 发送消息
func ProduceMessage(topic string, key string, value interface{}) error {
	if !cfg.Enable {
		return nil
	}

	start := time.Now()
	status := "success"
	defer func() {
		metrics.KafkaProducerTotal.WithLabelValues(topic, status).Inc()
	}()

	// 序列化消息
	data, err := json.Marshal(value)
	if err != nil {
		status = "failed"
		return fmt.Errorf("序列化消息失败: %w", err)
	}

	// 发送消息
	msg := &sarama.ProducerMessage{
		Topic:     topic,
		Key:       sarama.StringEncoder(key),
		Value:     sarama.ByteEncoder(data),
		Timestamp: time.Now(),
	}

	partition, offset, err := producer.SendMessage(msg)
	if err != nil {
		status = "failed"
		logger.Error("发送Kafka消息失败",
			logger.String("topic", topic),
			logger.String("key", key),
			logger.String("error", err.Error()),
		)
		return err
	}

	logger.Debug("发送Kafka消息成功",
		logger.String("topic", topic),
		logger.Int32("partition", partition),
		logger.Int64("offset", offset),
		logger.Duration("duration", time.Since(start)),
	)

	return nil
}

// ConsumeMessages 消费消息
func ConsumeMessages(ctx context.Context, topic string, handler func([]byte) error) error {
	if !cfg.Enable {
		return nil
	}

	partitionConsumer, err := consumer.ConsumePartition(topic, 0, sarama.OffsetNewest)
	if err != nil {
		return fmt.Errorf("创建分区消费者失败: %w", err)
	}

	go func() {
		defer partitionConsumer.Close()

		for {
			select {
			case msg := <-partitionConsumer.Messages():
				start := time.Now()
				status := "success"

				if err := handler(msg.Value); err != nil {
					status = "failed"
					logger.Error("处理Kafka消息失败",
						logger.String("topic", topic),
						logger.String("error", err.Error()),
					)
				}

				metrics.KafkaConsumerTotal.WithLabelValues(topic, status).Inc()
				metrics.KafkaMessageProcessDuration.WithLabelValues(topic).Observe(time.Since(start).Seconds())

			case err := <-partitionConsumer.Errors():
				logger.Error("Kafka消费错误",
					logger.String("topic", topic),
					logger.String("error", err.Error()),
				)

			case <-ctx.Done():
				logger.Info("停止消费Kafka消息", logger.String("topic", topic))
				return
			}
		}
	}()

	return nil
}

// GetTopics 获取主题配置
func GetTopics() *Topics {
	if cfg == nil {
		return nil
	}
	return &cfg.Topics
}

// IsEnabled 是否启用Kafka
func IsEnabled() bool {
	return cfg != nil && cfg.Enable
}

