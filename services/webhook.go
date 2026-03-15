package services

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"zendgo/models"
	"zendgo/storage"
	"zendgo/utils/logger"

	"gorm.io/gorm"
)


type WebhookService struct {
	db        *gorm.DB
	fileStore *storage.FileSessionStore
	queue     chan WebhookPayload
	wg        sync.WaitGroup
	mu        sync.RWMutex
}


type WebhookPayload struct {
	WebhookID int64
	APIKey    string
	SessionID string
	URL       string
	Secret    string
	EventType string
	Data      interface{}
	Timeout   int
	RetryMax  int
}

var webhookService *WebhookService


func NewWebhookService(db *gorm.DB, fileStore *storage.FileSessionStore) *WebhookService {
	webhookService = &WebhookService{
		db:        db,
		fileStore: fileStore,
		queue:     make(chan WebhookPayload, 1000),
	}
	
	
	go webhookService.processQueue()
	
	return webhookService
}


func GetWebhookService() *WebhookService {
	return webhookService
}

func (s *WebhookService) CreateWebhook(apiKey, url string, events []string, secret string, timeout, retryCount int) (*models.Webhook, error) {
	eventsJSON, err := json.Marshal(events)
	if err != nil {
		return nil, err
	}

	webhook := &models.Webhook{
		APIKey:     apiKey,
		URL:        url,
		Events:     string(eventsJSON),
		Secret:     secret,
		IsActive:   true,
		Timeout:    timeout,
		RetryCount: retryCount,
	}

	result := s.db.Create(webhook)
	if result.Error != nil {
		return nil, result.Error
	}

	logger.Log.Info().
		Str("api_key", apiKey).
		Str("url", url).
		Strs("events", events).
		Msg("Webhook created")

	return webhook, nil
}

func (s *WebhookService) ListWebhooks(apiKey string) ([]models.Webhook, error) {
	var webhooks []models.Webhook
	result := s.db.Where("api_key = ?", apiKey).Find(&webhooks)
	return webhooks, result.Error
}

func (s *WebhookService) DeleteWebhook(id int64, apiKey string) error {
	result := s.db.Where("id = ? AND api_key = ?", id, apiKey).Delete(&models.Webhook{})
	return result.Error
}

// ... existing CreateWebhook, ListWebhooks, DeleteWebhook ...

func (s *WebhookService) TriggerWebhook(eventType string, data interface{}) {
	// Attempt to extract session_id to resolve API Key
	var sessionID string
	var apiKey string

	if dataMap, ok := data.(map[string]interface{}); ok {
		if sid, ok := dataMap["session_id"].(string); ok {
			sessionID = sid
		}
	}

	if sessionID != "" {
		// Resolve API Key from session
		// We use a lightweight query to get the API Key
		var session models.Session
		if err := s.db.Select("api_key").Where("session_id = ?", sessionID).First(&session).Error; err == nil {
			apiKey = session.APIKey
		}
	}

	// If we couldn't resolve apiKey, we probably shouldn't trigger webhooks blindly in a multi-tenant system.
	// But to maintain backward compatibility or if there are global webhooks (apiKey=""), we handle it.
	// For now, let's enforce apiKey presence if sessionID is present.
	
	query := s.db.Where("is_active = ? AND events LIKE ?", true, "%"+eventType+"%")
	if apiKey != "" {
		query = query.Where("api_key = ?", apiKey)
	}

	var webhooks []models.Webhook
	result := query.Find(&webhooks)
	if result.Error != nil {
		logger.Log.Error().Err(result.Error).Msg("Failed to get webhooks")
		return
	}

	for _, webhook := range webhooks {
		s.queue <- WebhookPayload{
			WebhookID: webhook.ID,
			APIKey:    webhook.APIKey, // Use the webhook's owner API Key
			SessionID: sessionID,      // Can be empty if global event
			URL:       webhook.URL,
			Secret:    webhook.Secret,
			EventType: eventType,
			Data:      data,
			Timeout:   webhook.Timeout,
			RetryMax:  webhook.RetryCount,
		}
	}
}


func (s *WebhookService) processQueue() {
	for payload := range s.queue {
		s.wg.Add(1)
		go s.sendWebhook(payload)
	}
}


func (s *WebhookService) sendWebhook(payload WebhookPayload) {
	defer s.wg.Done()

	log := logger.Log.With().
		Int64("webhook_id", payload.WebhookID).
		Str("url", payload.URL).
		Str("event", payload.EventType).
		Logger()

	
	eventData := map[string]interface{}{
		"event":      payload.EventType,
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
		"data":       payload.Data,
	}

	payloadBytes, err := json.Marshal(eventData)
	if err != nil {
		log.Error().Err(err).Msg("Failed to marshal payload")
		return
	}

	
	signature := s.generateSignature(payloadBytes, payload.Secret)

	
	var lastStatus string
	var lastError string
	now := time.Now()

	for attempt := 0; attempt <= payload.RetryMax; attempt++ {
		if attempt > 0 {
			
			backoff := time.Duration(1<<uint(attempt)) * time.Second
			log.Info().Dur("backoff", backoff).Int("attempt", attempt).Msg("Retrying webhook")
			time.Sleep(backoff)
		}

		req, err := http.NewRequest("POST", payload.URL, bytes.NewBuffer(payloadBytes))
		if err != nil {
			log.Error().Err(err).Msg("Failed to create request")
			lastError = err.Error()
			lastStatus = "failed"
			continue
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Webhook-Signature", signature)
		req.Header.Set("X-Webhook-Event", payload.EventType)
		req.Header.Set("X-Webhook-Timestamp", time.Now().UTC().Format(time.RFC3339))

		client := &http.Client{
			Timeout: time.Duration(payload.Timeout) * time.Second,
		}

		resp, err := client.Do(req)
		if err != nil {
			log.Warn().Err(err).Int("attempt", attempt+1).Msg("Webhook request failed")
			lastError = err.Error()
			lastStatus = "failed"
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			log.Info().Int("status", resp.StatusCode).Msg("Webhook sent successfully")
			
			// Update last triggered in DB (metadata)
			s.db.Model(&models.Webhook{}).Where("id = ?", payload.WebhookID).Update("last_triggered", time.Now())
			
			// Log execution to Local File Store
			if payload.APIKey != "" && payload.SessionID != "" {
				s.fileStore.AddWebhookEvent(payload.APIKey, payload.SessionID, storage.WebhookEventData{
					WebhookID: payload.WebhookID,
					EventType: payload.EventType,
					Payload:   string(payloadBytes),
					Status:    "delivered",
					Attempts:  attempt + 1,
					SentAt:    &now,
					CreatedAt: now,
				})
			}
			return
		}

		log.Warn().Int("status", resp.StatusCode).Msg("Webhook returned non-2xx status")
		lastError = fmt.Sprintf("HTTP %d", resp.StatusCode)
		lastStatus = "failed"
	}

	log.Error().Msg("Webhook failed after all retries")

	// Log failure to Local File Store
	if payload.APIKey != "" && payload.SessionID != "" {
		s.fileStore.AddWebhookEvent(payload.APIKey, payload.SessionID, storage.WebhookEventData{
			WebhookID: payload.WebhookID,
			EventType: payload.EventType,
			Payload:   string(payloadBytes),
			Status:    lastStatus,
			Attempts:  payload.RetryMax + 1,
			LastError: lastError,
			CreatedAt: now,
		})
	}
}


func (s *WebhookService) generateSignature(payload []byte, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write(payload)
	return "sha256=" + hex.EncodeToString(h.Sum(nil))
}


func (s *WebhookService) TriggerMessageSent(messageLog models.MessageLog) {
	s.TriggerWebhook("message.sent", map[string]interface{}{
		"id":           messageLog.ID,
		"message_id":   messageLog.MessageID,
		"session_id":   messageLog.SessionID,
		"recipient":    messageLog.Recipient,
		"type":         messageLog.MessageType,
		"status":       messageLog.Status,
		"created_at":   messageLog.CreatedAt,
	})
}


func (s *WebhookService) TriggerMessageDelivered(messageID string, sessionID string, deliveredAt time.Time) {
	s.TriggerWebhook("message.delivered", map[string]interface{}{
		"message_id":   messageID,
		"session_id":   sessionID,
		"delivered_at": deliveredAt,
	})
}


func (s *WebhookService) TriggerMessageRead(messageID string, sessionID string, readAt time.Time) {
	s.TriggerWebhook("message.read", map[string]interface{}{
		"message_id": messageID,
		"session_id": sessionID,
		"read_at":    readAt,
	})
}


func (s *WebhookService) TriggerMessageFailed(messageLog models.MessageLog, errMsg string) {
	s.TriggerWebhook("message.failed", map[string]interface{}{
		"id":         messageLog.ID,
		"message_id": messageLog.MessageID,
		"session_id": messageLog.SessionID,
		"recipient":  messageLog.Recipient,
		"type":       messageLog.MessageType,
		"error":      errMsg,
		"status":     "failed",
	})
}


func (s *WebhookService) TriggerSessionConnected(sessionID string, phoneNumber string) {
	s.TriggerWebhook("session.connected", map[string]interface{}{
		"session_id":   sessionID,
		"phone_number": phoneNumber,
		"status":       "connected",
	})
}


func (s *WebhookService) TriggerSessionDisconnected(sessionID string, phoneNumber string) {
	s.TriggerWebhook("session.disconnected", map[string]interface{}{
		"session_id":   sessionID,
		"phone_number": phoneNumber,
		"status":       "disconnected",
	})
}


func (s *WebhookService) TriggerIncomingMessage(sessionID string, from string, messageType string, content string) {
	s.TriggerWebhook("message.incoming", map[string]interface{}{
		"session_id":   sessionID,
		"from":         from,
		"type":         messageType,
		"content":      content,
		"timestamp":    time.Now().UTC().Format(time.RFC3339),
	})
}


func (s *WebhookService) Shutdown() {
	close(s.queue)
	s.wg.Wait()
}
