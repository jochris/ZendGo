package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strconv"
	"time"

	"zendgo/storage"

	"github.com/gin-gonic/gin"
)

type FileWebhookHandler struct {
	sessionStore *storage.FileSessionStore
}

func NewFileWebhookHandler(sessionStore *storage.FileSessionStore) *FileWebhookHandler {
	return &FileWebhookHandler{sessionStore: sessionStore}
}

type FileCreateWebhookRequest struct {
	URL        string   `json:"url" binding:"required,url"`
	Events     []string `json:"events" binding:"required,min=1"`
	Timeout    int      `json:"timeout"`
	RetryCount int      `json:"retry_count"`
}

func (h *FileWebhookHandler) CreateWebhook(c *gin.Context) {
	apiKey := c.GetString("api_key")
	sessionID := c.Param("session_id")

	var req FileCreateWebhookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	
	if req.Timeout <= 0 {
		req.Timeout = 30
	}
	if req.RetryCount <= 0 {
		req.RetryCount = 3
	}

	
	secret := generateFileWebhookSecret()

	webhook := storage.WebhookData{
		ID:         time.Now().UnixNano(),
		URL:        req.URL,
		Events:     req.Events,
		Secret:     secret,
		IsActive:   true,
		Timeout:    req.Timeout,
		RetryCount: req.RetryCount,
		CreatedAt:  time.Now(),
	}

	err := h.sessionStore.AddWebhook(apiKey, sessionID, webhook)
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
			"id":          webhook.ID,
			"url":         webhook.URL,
			"events":      webhook.Events,
			"is_active":   webhook.IsActive,
			"timeout":     webhook.Timeout,
			"retry_count": webhook.RetryCount,
			"secret":      secret,
			"created_at":  webhook.CreatedAt,
		},
		"message": "Webhook created successfully. Save the secret for verifying signatures!",
		"warning": "The secret will not be shown again!",
	})
}

func (h *FileWebhookHandler) ListWebhooks(c *gin.Context) {
	apiKey := c.GetString("api_key")
	sessionID := c.Param("session_id")

	webhooks, err := h.sessionStore.GetWebhooks(apiKey, sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to list webhooks",
			"message": err.Error(),
		})
		return
	}

	
	for i := range webhooks.Webhooks {
		webhooks.Webhooks[i].Secret = ""
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    webhooks.Webhooks,
		"count":   webhooks.Total,
	})
}

func (h *FileWebhookHandler) DeleteWebhook(c *gin.Context) {
	apiKey := c.GetString("api_key")
	sessionID := c.Param("session_id")
	id := c.Param("id")

	idInt, _ := strconv.ParseInt(id, 10, 64)

	err := h.sessionStore.DeleteWebhook(apiKey, sessionID, idInt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to delete webhook",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Webhook deleted successfully",
	})
}

func generateFileWebhookSecret() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return "whsec_" + hex.EncodeToString(bytes)
}
