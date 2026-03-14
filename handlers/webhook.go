package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strconv"

	"zendgo/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)


type WebhookHandler struct {
	webhookService *services.WebhookService
	db             *gorm.DB
}


func NewWebhookHandler(db *gorm.DB, webhookService *services.WebhookService) *WebhookHandler {
	return &WebhookHandler{
		webhookService: webhookService,
		db:             db,
	}
}


type CreateWebhookRequest struct {
	URL        string   `json:"url" binding:"required,url"`
	Events     []string `json:"events" binding:"required,min=1"`
	Timeout    int      `json:"timeout"`
	RetryCount int      `json:"retry_count"`
}


func (h *WebhookHandler) CreateWebhook(c *gin.Context) {
	apiKey := c.GetString("api_key")

	var req CreateWebhookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	
	secret := generateWebhookSecret()

	
	if req.Timeout <= 0 {
		req.Timeout = 30
	}
	if req.RetryCount <= 0 {
		req.RetryCount = 3
	}

	webhook, err := h.webhookService.CreateWebhook(apiKey, req.URL, req.Events, secret, req.Timeout, req.RetryCount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to create webhook",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data": gin.H{
			"id":         webhook.ID,
			"url":        webhook.URL,
			"events":     webhook.Events,
			"is_active":  webhook.IsActive,
			"timeout":    webhook.Timeout,
			"retry_count": webhook.RetryCount,
			"secret":     secret, 
			"created_at": webhook.CreatedAt,
		},
		"message": "Webhook created successfully. Save the secret for verifying signatures!",
		"warning": "The secret will not be shown again!",
	})
}


func (h *WebhookHandler) ListWebhooks(c *gin.Context) {
	apiKey := c.GetString("api_key")

	webhooks, err := h.webhookService.ListWebhooks(apiKey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to list webhooks",
			"message": err.Error(),
		})
		return
	}

	
	for i := range webhooks {
		webhooks[i].Secret = ""
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    webhooks,
		"count":   len(webhooks),
	})
}


func (h *WebhookHandler) DeleteWebhook(c *gin.Context) {
	apiKey := c.GetString("api_key")
	id := c.Param("id")

	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid webhook ID",
		})
		return
	}

	err = h.webhookService.DeleteWebhook(idInt, apiKey)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"error":   "Webhook not found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "Failed to delete webhook",
				"message": err.Error(),
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Webhook deleted successfully",
	})
}


func (h *WebhookHandler) GetWebhookEvents(c *gin.Context) {
	events := []map[string]string{
		{"event": "message.sent", "description": "Triggered when a message is sent successfully"},
		{"event": "message.delivered", "description": "Triggered when a message is delivered"},
		{"event": "message.read", "description": "Triggered when a message is read"},
		{"event": "message.failed", "description": "Triggered when a message fails to send"},
		{"event": "message.incoming", "description": "Triggered when a message is received"},
		{"event": "session.connected", "description": "Triggered when a session connects"},
		{"event": "session.disconnected", "description": "Triggered when a session disconnects"},
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    events,
	})
}


func generateWebhookSecret() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return "whsec_" + hex.EncodeToString(bytes)
}
