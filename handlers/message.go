package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"zendgo/services"
	"zendgo/storage"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)


type MessageHandler struct {
	whatsappService *services.WhatsAppService
	db              *gorm.DB
	fileStore       *storage.FileSessionStore
}


func NewMessageHandler(db *gorm.DB, whatsappService *services.WhatsAppService, fileStore *storage.FileSessionStore) *MessageHandler {
	return &MessageHandler{
		whatsappService: whatsappService,
		db:              db,
		fileStore:       fileStore,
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
		
		content := fmt.Sprintf("%.6f,%.6f", req.Latitude, req.Longitude)
		h.logMessage(apiKey, req.SessionID, req.Recipient, "location", content, "failed", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to send location",
			"message": err.Error(),
		})
		return
	}

	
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

	// Resolve LID to Phone Number for logging if it's a LID
	resolvedRecipient := h.whatsappService.ResolveLIDToPhone(sessionID, recipient)

	id := time.Now().UnixNano()

	var metadataStr string
	if metadata != nil {
		if b, err := json.Marshal(metadata); err == nil {
			metadataStr = string(b)
		}
	}

	messageLog := storage.MessageData{
		ID:          id,
		MessageID:   messageID,
		Recipient:   resolvedRecipient,
		MessageType: messageType,
		Content:     content,
		Status:      status,
		Error:       errMsg,
		RetryCount:  retryCount,
		CreatedAt:   time.Now(),
		Metadata:    metadataStr,
	}

	if status == "sent" {
		now := time.Now()
		messageLog.DeliveredAt = &now 
	}

	h.fileStore.AddMessage(apiKey, sessionID, messageLog)
}



func (h *MessageHandler) GetMessageLogs(c *gin.Context) {
	apiKey := c.GetString("api_key")
	sessionID := c.Query("session_id")
	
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

	var history *storage.MessageHistory
	var err error

	if sessionID == "" {
		history, err = h.fileStore.GetAllMessages(apiKey, limit, offset)
	} else {
		history, err = h.fileStore.GetMessages(apiKey, sessionID, limit, offset)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to get message logs",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    history.Messages,
		"count":   len(history.Messages),
		"pagination": gin.H{
			"limit":  limit,
			"offset": offset,
			"total":  history.Total,
		},
	})
}



func (h *MessageHandler) GetMessageDetail(c *gin.Context) {
	apiKey := c.GetString("api_key")
	if apiKey == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "Unauthorized"})
		return
	}

	messageID := c.Param("id")
	if messageID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "Message ID is required"})
		return
	}

	message, err := h.fileStore.GetMessageByID(apiKey, messageID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "Message not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    message,
	})
}
