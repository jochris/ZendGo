package services

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"zendgo/models"

	"gorm.io/gorm"
)


type MessageQueueService struct {
	db          *gorm.DB
	workerCount int
	queue       chan *models.MessageQueue
	wg          sync.WaitGroup
	ctx         context.Context
	cancel      context.CancelFunc
	mu          sync.RWMutex
	processor   MessageProcessor
}


type MessageProcessor interface {
	ProcessMessage(queue *models.MessageQueue) error
}

var messageQueueService *MessageQueueService


func NewMessageQueueService(db *gorm.DB, workerCount int, processor MessageProcessor) *MessageQueueService {
	ctx, cancel := context.WithCancel(context.Background())

	messageQueueService = &MessageQueueService{
		db:          db,
		workerCount: workerCount,
		queue:       make(chan *models.MessageQueue, 10000),
		ctx:         ctx,
		cancel:      cancel,
		processor:   processor,
	}

	// Recover stuck messages from previous runs
	// If a message was "processing" when the service stopped, it won't be picked up again unless reset.
	db.Model(&models.MessageQueue{}).
		Where("status = ?", "processing").
		Updates(map[string]interface{}{
			"status":     "pending",
			"last_error": "Recovered from crash/restart",
		})
	
	for i := 0; i < workerCount; i++ {
		go messageQueueService.worker(i)
	}

	
	go messageQueueService.scheduler()

	return messageQueueService
}


func GetMessageQueueService() *MessageQueueService {
	return messageQueueService
}


func (s *MessageQueueService) Enqueue(apiKey, sessionID, recipient, messageType string, payload interface{}, priority int, scheduledAt *time.Time) (*models.MessageQueue, error) {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	queue := &models.MessageQueue{
		APIKey:      apiKey,
		SessionID:   sessionID,
		Recipient:   recipient,
		MessageType: messageType,
		Payload:     string(payloadBytes),
		Priority:    priority,
		Status:      "pending",
		ScheduledAt: scheduledAt,
		MaxRetries:  3,
	}

	result := s.db.Create(queue)
	if result.Error != nil {
		return nil, result.Error
	}

	
	if scheduledAt != nil && scheduledAt.After(time.Now()) {
		return queue, nil
	}

	
	select {
	case s.queue <- queue:
	default:
	}

	return queue, nil
}


func (s *MessageQueueService) EnqueueBulk(apiKey, sessionID string, messages []BulkMessage, priority int) ([]int64, error) {
	var ids []int64

	err := s.db.Transaction(func(tx *gorm.DB) error {
		for _, msg := range messages {
			payloadBytes, err := json.Marshal(msg.Payload)
			if err != nil {
				return err
			}

			queue := &models.MessageQueue{
				APIKey:      apiKey,
				SessionID:   sessionID,
				Recipient:   msg.Recipient,
				MessageType: msg.MessageType,
				Payload:     string(payloadBytes),
				Priority:    priority,
				Status:      "pending",
				MaxRetries:  3,
			}

			if result := tx.Create(queue); result.Error != nil {
				return result.Error
			}

			ids = append(ids, queue.ID)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return ids, nil
}


type BulkMessage struct {
	Recipient   string      `json:"recipient"`
	MessageType string      `json:"message_type"`
	Payload     interface{} `json:"payload"`
}


func (s *MessageQueueService) worker(id int) {
	for {
		select {
		case <-s.ctx.Done():
			return
		case queue := <-s.queue:
			s.processMessage(queue)
		}
	}
}


func (s *MessageQueueService) processMessage(queue *models.MessageQueue) {
	s.wg.Add(1)
	defer s.wg.Done()

	
	if queue.ScheduledAt != nil && queue.ScheduledAt.After(time.Now()) {
		return
	}

	
	s.db.Model(queue).Update("status", "processing")

	
	err := s.processor.ProcessMessage(queue)

	if err == nil {
		
		now := time.Now()
		s.db.Model(queue).Updates(map[string]interface{}{
			"status":       "sent",
			"processed_at": now,
		})

		
		if webhookService != nil {
			webhookService.TriggerMessageSent(models.MessageLog{
				ID:        queue.ID,
				MessageID: fmt.Sprintf("queue_%d", queue.ID),
				SessionID: queue.SessionID,
				Recipient: queue.Recipient,
				MessageType: queue.MessageType,
				Status:    "sent",
			})
		}
	} else {
		
		queue.RetryCount++

		if queue.RetryCount >= queue.MaxRetries {
			
			s.db.Model(queue).Updates(map[string]interface{}{
				"status":      "failed",
				"retry_count": queue.RetryCount,
				"last_error":  err.Error(),
			})
		} else {
			
			s.db.Model(queue).Updates(map[string]interface{}{
				"retry_count": queue.RetryCount,
				"last_error":  err.Error(),
				"status":      "pending",
			})

			
			select {
			case s.queue <- queue:
			default:
			}
		}
	}
}


func (s *MessageQueueService) scheduler() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.cleanupStuckMessages()
			s.processScheduledMessages()
		}
	}
}

func (s *MessageQueueService) cleanupStuckMessages() {
	// If a message has been "processing" for > 5 mins, reset it.
	cutoff := time.Now().Add(-5 * time.Minute)
	s.db.Model(&models.MessageQueue{}).
		Where("status = ? AND updated_at < ?", "processing", cutoff).
		Updates(map[string]interface{}{
			"status":     "pending",
			"last_error": "Stuck in processing (timeout)",
		})
}

func (s *MessageQueueService) processScheduledMessages() {
	var queues []models.MessageQueue

	result := s.db.Where("status = ? AND scheduled_at <= ?", "pending", time.Now()).
		Order("priority DESC, created_at ASC").
		Limit(100).
		Find(&queues)

	if result.Error != nil {
		return
	}

	for i := range queues {
		select {
		case s.queue <- &queues[i]:
		default:
		}
	}
}


func (s *MessageQueueService) GetQueueStats() (map[string]interface{}, error) {
	var stats struct {
		Pending    int64 `gorm:"column:pending"`
		Processing int64 `gorm:"column:processing"`
		Sent       int64 `gorm:"column:sent"`
		Failed     int64 `gorm:"column:failed"`
	}

	result := s.db.Model(&models.MessageQueue{}).
		Select("COUNT(*) FILTER (WHERE status = 'pending') as pending").
		Select("COUNT(*) FILTER (WHERE status = 'processing') as processing").
		Select("COUNT(*) FILTER (WHERE status = 'sent') as sent").
		Select("COUNT(*) FILTER (WHERE status = 'failed') as failed").
		Scan(&stats)

	if result.Error != nil {
		return nil, result.Error
	}

	return map[string]interface{}{
		"pending":    stats.Pending,
		"processing": stats.Processing,
		"sent":       stats.Sent,
		"failed":     stats.Failed,
		"workers":    s.workerCount,
	}, nil
}


func (s *MessageQueueService) CleanupOldMessages(days int) (int64, error) {
	cutoffDate := time.Now().AddDate(0, 0, -days)

	result := s.db.Where("processed_at < ? AND status IN ?", cutoffDate, []string{"sent", "failed"}).
		Delete(&models.MessageQueue{})

	return result.RowsAffected, result.Error
}


func (s *MessageQueueService) Shutdown() {
	s.cancel()
	s.wg.Wait()
}
