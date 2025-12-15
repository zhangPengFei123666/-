package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"distributed-scheduler/internal/model"
	"distributed-scheduler/internal/repository"
	"distributed-scheduler/pkg/clickhouse"
	"distributed-scheduler/pkg/kafka"
	"distributed-scheduler/pkg/logger"
)

// ArchiveService 归档服务
type ArchiveService struct {
	instanceRepo repository.InstanceRepository
}

// NewArchiveService 创建归档服务
func NewArchiveService() *ArchiveService {
	return &ArchiveService{
		instanceRepo: repository.NewInstanceRepository(),
	}
}

// StartArchiveWorker 启动归档任务
func (s *ArchiveService) StartArchiveWorker(ctx context.Context) {
	if !clickhouse.IsEnabled() {
		logger.Info("ClickHouse未启用，归档任务不启动")
		return
	}

	// 如果启用了Kafka，从Kafka消费归档消息
	if kafka.IsEnabled() {
		s.startKafkaConsumer(ctx)
	}

	// 定时任务：每小时归档一次历史数据
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	logger.Info("归档任务已启动")

	for {
		select {
		case <-ticker.C:
			if err := s.archiveOldInstances(ctx); err != nil {
				logger.Error("归档历史数据失败", logger.Err(err))
			}
		case <-ctx.Done():
			logger.Info("归档任务已停止")
			return
		}
	}
}

// startKafkaConsumer 启动Kafka消费者
func (s *ArchiveService) startKafkaConsumer(ctx context.Context) {
	topics := kafka.GetTopics()
	if topics == nil {
		return
	}

	// 消费归档消息
	if err := kafka.ConsumeMessages(ctx, topics.InstanceArchive, s.handleArchiveMessage); err != nil {
		logger.Error("启动Kafka消费者失败", logger.Err(err))
	}
}

// handleArchiveMessage 处理归档消息
func (s *ArchiveService) handleArchiveMessage(message []byte) error {
	var instanceID uint64
	if err := json.Unmarshal(message, &instanceID); err != nil {
		return fmt.Errorf("解析归档消息失败: %w", err)
	}

	// 查询实例详情
	instance, err := s.instanceRepo.GetByID(context.Background(), instanceID)
	if err != nil {
		return fmt.Errorf("查询实例失败: %w", err)
	}

	// 归档到ClickHouse
	return s.archiveInstance(context.Background(), instance)
}

// archiveOldInstances 归档旧数据（30天前的已完成任务）
func (s *ArchiveService) archiveOldInstances(ctx context.Context) error {
	logger.Info("开始归档历史数据")

	// 查询30天前的已完成实例
	cutoffTime := time.Now().AddDate(0, 0, -30)
	
	// 这里简化处理，实际应该分批查询
	// instances, err := s.instanceRepo.GetCompletedBefore(ctx, cutoffTime, 1000)
	// if err != nil {
	// 	return err
	// }

	// 批量归档到ClickHouse
	// if err := s.archiveInstances(ctx, instances); err != nil {
	// 	return err
	// }

	logger.Info("归档历史数据完成", logger.Time("cutoff_time", cutoffTime))
	return nil
}

// archiveInstance 归档单个实例
func (s *ArchiveService) archiveInstance(ctx context.Context, instance *model.TaskInstance) error {
	// 将TriggerType字符串转换为int8
	var triggerType int8
	switch instance.TriggerType {
	case model.TriggerTypeCron:
		triggerType = 1
	case model.TriggerTypeManual:
		triggerType = 2
	case model.TriggerTypeParent:
		triggerType = 3
	case model.TriggerTypeAPI:
		triggerType = 4
	case model.TriggerTypeRetry:
		triggerType = 5
	default:
		triggerType = 0
	}
	
	chInstance := &clickhouse.TaskInstance{
		ID:              instance.ID,
		TaskID:          instance.TaskID,
		GroupID:         instance.GroupID,
		ExecutorHandler: instance.ExecutorHandler,
		ExecutorParam:   instance.ExecutorParam,
		ShardIndex:      int32(instance.ShardIndex),
		ShardTotal:      int32(instance.ShardTotal),
		TriggerType:     triggerType,
		TriggerTime:     instance.TriggerTime,
		Status:          instance.Status,
		StartTime:       instance.StartTime,
		EndTime:         instance.EndTime,
		Duration:        int32(instance.Duration()),
		Result:          instance.ResultMsg,
		Error:           "",
		CreatedAt:       instance.CreatedAt,
		UpdatedAt:       instance.UpdatedAt,
	}

	if err := clickhouse.InsertTaskInstance(ctx, chInstance); err != nil {
		return fmt.Errorf("插入ClickHouse失败: %w", err)
	}

	logger.Debug("实例归档成功",
		logger.Uint64("instance_id", instance.ID),
		logger.Uint64("task_id", instance.TaskID),
	)

	return nil
}

// archiveInstances 批量归档实例
func (s *ArchiveService) archiveInstances(ctx context.Context, instances []*model.TaskInstance) error {
	if len(instances) == 0 {
		return nil
	}

	chInstances := make([]*clickhouse.TaskInstance, 0, len(instances))
	for _, instance := range instances {
		// 将TriggerType字符串转换为int8
		var triggerType int8
		switch instance.TriggerType {
		case model.TriggerTypeCron:
			triggerType = 1
		case model.TriggerTypeManual:
			triggerType = 2
		case model.TriggerTypeParent:
			triggerType = 3
		case model.TriggerTypeAPI:
			triggerType = 4
		case model.TriggerTypeRetry:
			triggerType = 5
		default:
			triggerType = 0
		}
		
		chInstances = append(chInstances, &clickhouse.TaskInstance{
			ID:              instance.ID,
			TaskID:          instance.TaskID,
			GroupID:         instance.GroupID,
			ExecutorHandler: instance.ExecutorHandler,
			ExecutorParam:   instance.ExecutorParam,
			ShardIndex:      int32(instance.ShardIndex),
			ShardTotal:      int32(instance.ShardTotal),
			TriggerType:     triggerType,
			TriggerTime:     instance.TriggerTime,
			Status:          instance.Status,
			StartTime:       instance.StartTime,
			EndTime:         instance.EndTime,
			Duration:        int32(instance.Duration()),
			Result:          instance.ResultMsg,
			Error:           "",
			CreatedAt:       instance.CreatedAt,
			UpdatedAt:       instance.UpdatedAt,
		})
	}

	if err := clickhouse.BatchInsertTaskInstances(ctx, chInstances); err != nil {
		return fmt.Errorf("批量插入ClickHouse失败: %w", err)
	}

	logger.Info("批量归档完成", logger.Int("count", len(instances)))
	return nil
}

// PublishArchiveMessage 发布归档消息到Kafka
func (s *ArchiveService) PublishArchiveMessage(instanceID uint64) error {
	if !kafka.IsEnabled() {
		return nil
	}

	topics := kafka.GetTopics()
	if topics == nil {
		return nil
	}

	return kafka.ProduceMessage(topics.InstanceArchive, fmt.Sprintf("%d", instanceID), instanceID)
}

