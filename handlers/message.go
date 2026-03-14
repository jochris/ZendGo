package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"zendgo/models"
	"zendgo/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)


type MessageHandler struct {
	whatsappService *services.WhatsAppService
	db              *gorm.DB
}


func NewMessageHandler(db *gorm.DB, whatsappService *services.WhatsAppService) *MessageHandler {
	return &MessageHandler{
		whatsappService: whatsappService,
		db:              db,
	}
}


type TextMessageRequest struct {
	SessionID string `json:"session_id" binding:"required"`
	Recipient string `json:"recipient" binding:"required"`
	Message   string `json:"message" binding:"required"`
}


type ImageMessageRequest struct {
	SessionID string `json:"session_id" binding:"required"`
	Recipient string `json:"recipient" binding:"required"`
	ImageURL  string `json:"image_url" binding:"required"`
	Caption   string `json:"caption"`
}


type VideoMessageRequest struct {
	SessionID string `json:"session_id" binding:"required"`
	Recipient string `json:"recipient" binding:"required"`
	VideoURL  string `json:"video_url" binding:"required"`
	Caption   string `json:"caption"`
}


type DocumentMessageRequest struct {
	SessionID  string `json:"session_id" binding:"required"`
	Recipient  string `json:"recipient" binding:"required"`
	DocumentURL string `json:"document_url" binding:"required"`
	Caption    string `json:"caption"`
	FileName   string `json:"file_name" binding:"required"`
}


type AudioMessageRequest struct {
	SessionID string `json:"session_id" binding:"required"`
	Recipient string `json:"recipient" binding:"required"`
	AudioURL  string `json:"audio_url" binding:"required"`
	Caption   string `json:"caption"`
}


type LocationMessageRequest struct {
	SessionID string  `json:"session_id" binding:"required"`
	Recipient string  `json:"recipient" binding:"required"`
	Latitude  float64 `json:"latitude" binding:"required"`
	Longitude float64 `json:"longitude" binding:"required"`
	Name      string  `json:"name"`
	Address   string  `json:"address"`
}


type ContactMessageRequest struct {
	SessionID   string `json:"session_id" binding:"required"`
	Recipient   string `json:"recipient" binding:"required"`
	DisplayName string `json:"display_name" binding:"required"`
	VCard       string `json:"vcard" binding:"required"`
}



func (h *MessageHandler) SendTextMessage(c *gin.Context) {
	apiKey := c.GetString("api_key")

	var req TextMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	messageID, err := h.whatsappService.SendTextMessage(req.SessionID, req.Recipient, req.Message)
	if err != nil {
		h.logMessageWithDetails(apiKey, req.SessionID, req.Recipient, "text", req.Message, "", "failed", err.Error(), 0, nil)
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to send message",
			"message": err.Error(),
		})
		return
	}

	h.logMessageWithDetails(apiKey, req.SessionID, req.Recipient, "text", req.Message, messageID, "sent", "", 0, gin.H{
		"footer": "Powered by zendgo.web.id",
		"character_count": len(req.Message),
	})

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"message_id": messageID,
			"recipient":  req.Recipient,
			"type":       "text",
		},
		"message": "Message sent successfully",
	})
}



func (h *MessageHandler) SendImageMessage(c *gin.Context) {
	apiKey := c.GetString("api_key")

	var req ImageMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	messageID, err := h.whatsappService.SendImageMessage(req.SessionID, req.Recipient, req.ImageURL, req.Caption)
	if err != nil {
		h.logMessage(apiKey, req.SessionID, req.Recipient, "image", req.ImageURL, "failed", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to send image",
			"message": err.Error(),
		})
		return
	}

	h.logMessage(apiKey, req.SessionID, req.Recipient, "image", req.ImageURL, "sent", "")

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"message_id": messageID,
			"recipient":  req.Recipient,
			"type":       "image",
			"caption":    req.Caption,
		},
		"message": "Image sent successfully",
	})
}



func (h *MessageHandler) SendVideoMessage(c *gin.Context) {
	apiKey := c.GetString("api_key")

	var req VideoMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	messageID, err := h.whatsappService.SendVideoMessage(req.SessionID, req.Recipient, req.VideoURL, req.Caption)
	if err != nil {
		h.logMessage(apiKey, req.SessionID, req.Recipient, "video", req.VideoURL, "failed", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to send video",
			"message": err.Error(),
		})
		return
	}

	h.logMessage(apiKey, req.SessionID, req.Recipient, "video", req.VideoURL, "sent", "")

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"message_id": messageID,
			"recipient":  req.Recipient,
			"type":       "video",
			"caption":    req.Caption,
		},
		"message": "Video sent successfully",
	})
}



func (h *MessageHandler) SendDocumentMessage(c *gin.Context) {
	apiKey := c.GetString("api_key")

	var req DocumentMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	messageID, err := h.whatsappService.SendDocumentMessage(req.SessionID, req.Recipient, req.DocumentURL, req.Caption, req.FileName)
	if err != nil {
		h.logMessage(apiKey, req.SessionID, req.Recipient, "document", req.DocumentURL, "failed", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to send document",
			"message": err.Error(),
		})
		return
	}

	h.logMessage(apiKey, req.SessionID, req.Recipient, "document", req.DocumentURL, "sent", "")

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"message_id": messageID,
			"recipient":  req.Recipient,
			"type":       "document",
			"file_name":  req.FileName,
			"caption":    req.Caption,
		},
		"message": "Document sent successfully",
	})
}



func (h *MessageHandler) SendAudioMessage(c *gin.Context) {
	apiKey := c.GetString("api_key")

	var req AudioMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	messageID, err := h.whatsappService.SendAudioMessage(req.SessionID, req.Recipient, req.AudioURL, req.Caption)
	if err != nil {
		h.logMessage(apiKey, req.SessionID, req.Recipient, "audio", req.AudioURL, "failed", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to send audio",
			"message": err.Error(),
		})
		return
	}

	h.logMessage(apiKey, req.SessionID, req.Recipient, "audio", req.AudioURL, "sent", "")

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"message_id": messageID,
			"recipient":  req.Recipient,
			"type":       "audio",
		},
		"message": "Audio sent successfully",
	})
}



func (h *MessageHandler) SendLocationMessage(c *gin.Context) {
	apiKey := c.GetString("api_key")

	var req LocationMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	messageID, err := h.whatsappService.SendLocationMessage(req.SessionID, req.Recipient, req.Latitude, req.Longitude, req.Name, req.Address)
	if err != nil {
		// Fixed: use fmt.Sprintf instead of string(rune())
		content := fmt.Sprintf("%.6f,%.6f", req.Latitude, req.Longitude)
		h.logMessage(apiKey, req.SessionID, req.Recipient, "location", content, "failed", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to send location",
			"message": err.Error(),
		})
		return
	}

	// Fixed: use fmt.Sprintf instead of string(rune())
	content := fmt.Sprintf("%.6f,%.6f", req.Latitude, req.Longitude)
	h.logMessage(apiKey, req.SessionID, req.Recipient, "location", content, "sent", "")

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"message_id": messageID,
			"recipient":  req.Recipient,
			"type":       "location",
			"latitude":   req.Latitude,
			"longitude":  req.Longitude,
			"name":       req.Name,
			"address":    req.Address,
		},
		"message": "Location sent successfully",
	})
}



func (h *MessageHandler) SendContactMessage(c *gin.Context) {
	apiKey := c.GetString("api_key")

	var req ContactMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	messageID, err := h.whatsappService.SendContactMessage(req.SessionID, req.Recipient, req.DisplayName, req.VCard)
	if err != nil {
		h.logMessage(apiKey, req.SessionID, req.Recipient, "contact", req.DisplayName, "failed", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to send contact",
			"message": err.Error(),
		})
		return
	}

	h.logMessage(apiKey, req.SessionID, req.Recipient, "contact", req.DisplayName, "sent", "")

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"message_id":   messageID,
			"recipient":    req.Recipient,
			"type":         "contact",
			"display_name": req.DisplayName,
		},
		"message": "Contact sent successfully",
	})
}


func (h *MessageHandler) logMessage(apiKey, sessionID, recipient, messageType, content, status, errMsg string) {
	h.logMessageWithDetails(apiKey, sessionID, recipient, messageType, content, "", status, errMsg, 0, nil)
}

func (h *MessageHandler) logMessageWithDetails(apiKey, sessionID, recipient, messageType, content, messageID, status, errMsg string, retryCount int, metadata map[string]interface{}) {
	var metadataJSON string
	if metadata != nil {
		metaBytes, _ := json.Marshal(metadata)
		metadataJSON = string(metaBytes)
	}

	messageLog := &models.MessageLog{
		APIKey:      apiKey,
		SessionID:   sessionID,
		Recipient:   recipient,
		MessageType: messageType,
		Content:     content,
		MessageID:   messageID,
		Status:      status,
		Error:       errMsg,
		Footer:      "Powered by zendgo.web.id",
		Metadata:    metadataJSON,
		RetryCount:  retryCount,
		CreatedAt:   time.Now(),
	}
	h.db.Create(messageLog)
}



func (h *MessageHandler) GetMessageLogs(c *gin.Context) {
	sessionID := c.Query("session_id")
	recipient := c.Query("recipient")
	messageType := c.Query("message_type")
	status := c.Query("status")
	
	limit := 50
	offset := 0
	
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	if o := c.Query("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	var logs []models.MessageLog
	query := h.db.Model(&models.MessageLog{})

	if sessionID != "" {
		query = query.Where("session_id = ?", sessionID)
	}
	if recipient != "" {
		query = query.Where("recipient LIKE ?", "%"+recipient+"%")
	}
	if messageType != "" {
		query = query.Where("message_type = ?", messageType)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	
	var total int64
	query.Count(&total)

	query = query.Order("created_at DESC").Limit(limit).Offset(offset)

	result := query.Find(&logs)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to get message logs",
			"message": result.Error.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    logs,
		"count":   len(logs),
		"pagination": gin.H{
			"limit":  limit,
			"offset": offset,
			"total":  total,
		},
	})
}



func (h *MessageHandler) GetMessageDetail(c *gin.Context) {
	id := c.Param("id")

	var log models.MessageLog
	result := h.db.First(&log, id)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"error":   "Message log not found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "Failed to get message detail",
				"message": result.Error.Error(),
			})
		}
		return
	}

	
	var metadata map[string]interface{}
	if log.Metadata != "" {
		json.Unmarshal([]byte(log.Metadata), &metadata)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"id":            log.ID,
			"api_key":       log.APIKey,
			"session_id":    log.SessionID,
			"recipient":     log.Recipient,
			"message_type":  log.MessageType,
			"content":       log.Content,
			"message_id":    log.MessageID,
			"status":        log.Status,
			"error":         log.Error,
			"footer":        log.Footer,
			"metadata":      metadata,
			"retry_count":   log.RetryCount,
			"created_at":    log.CreatedAt,
			"delivered_at":  log.DeliveredAt,
			"read_at":       log.ReadAt,
		},
	})
}
