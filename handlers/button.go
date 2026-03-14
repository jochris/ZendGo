package handlers

import (
	"net/http"
	"strings"
	"time"

	"zendgo/models"
	"zendgo/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)


type ButtonHandler struct {
	whatsappService *services.WhatsAppService
	db              *gorm.DB
}


func NewButtonHandler(db *gorm.DB, whatsappService *services.WhatsAppService) *ButtonHandler {
	return &ButtonHandler{
		whatsappService: whatsappService,
		db:              db,
	}
}


type CTAButtonRequest struct {
	SessionID  string      `json:"session_id" binding:"required"`
	Recipient  string      `json:"recipient" binding:"required"`
	Message    string      `json:"message" binding:"required"`
	Footer     string      `json:"footer,omitempty"`
	Title      string      `json:"title,omitempty"`
	Buttons    []CTAButton `json:"buttons" binding:"required,min=1,max=3"`
}


type CTAButton struct {
	ID       string `json:"id" binding:"required"`
	Text     string `json:"text" binding:"required"`
	Type     string `json:"type" binding:"required,oneof=cta_url quick_reply call copy_code"`
	URL      string `json:"url,omitempty"`      
	Phone    string `json:"phone,omitempty"`    
	Payload  string `json:"payload,omitempty"`  
}



func (h *ButtonHandler) SendCTAButtonMessage(c *gin.Context) {
	apiKey := c.GetString("api_key")

	var req CTAButtonRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	
	if len(req.Buttons) < 1 || len(req.Buttons) > 3 {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid button count",
			"message": "Buttons must be between 1 and 3",
		})
		return
	}

	
	recipient := req.Recipient
	if !strings.Contains(recipient, "@") {
		recipient = recipient + "@s.whatsapp.net"
	}

	
	buttonsInterface := make([]interface{}, len(req.Buttons))
	for i, btn := range req.Buttons {
		buttonsInterface[i] = btn
	}

	messageID, err := h.whatsappService.SendCTAButtonMessage(req.SessionID, recipient, req.Message, req.Footer, req.Title, buttonsInterface)
	if err != nil {
		h.logMessage(apiKey, req.SessionID, req.Recipient, "cta_button", req.Message, "failed", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to send CTA button message",
			"message": err.Error(),
		})
		return
	}

	h.logMessage(apiKey, req.SessionID, req.Recipient, "cta_button", req.Message, "sent", "")

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"message_id": messageID,
			"recipient":  req.Recipient,
			"type":       "cta_button",
			"buttons":    len(req.Buttons),
		},
		"message": "CTA button message sent successfully",
	})
}



func (h *ButtonHandler) SendListMessage(c *gin.Context) {
	apiKey := c.GetString("api_key")

	var req ListMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	
	recipient := req.Recipient
	if !strings.Contains(recipient, "@") {
		recipient = recipient + "@s.whatsapp.net"
	}

	
	sectionsInterface := make([]interface{}, len(req.Sections))
	for i, sec := range req.Sections {
		sectionsInterface[i] = sec
	}

	messageID, err := h.whatsappService.SendListMessage(req.SessionID, recipient, req.Title, req.Footer, req.ButtonText, sectionsInterface)
	if err != nil {
		h.logMessage(apiKey, req.SessionID, req.Recipient, "list", req.Title, "failed", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to send list message",
			"message": err.Error(),
		})
		return
	}

	h.logMessage(apiKey, req.SessionID, req.Recipient, "list", req.Title, "sent", "")

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"message_id": messageID,
			"recipient":  req.Recipient,
			"type":       "list",
			"sections":   len(req.Sections),
		},
		"message": "List message sent successfully",
	})
}


type ListMessageRequest struct {
	SessionID  string          `json:"session_id" binding:"required"`
	Recipient  string          `json:"recipient" binding:"required"`
	Title      string          `json:"title" binding:"required"`
	Footer     string          `json:"footer,omitempty"`
	ButtonText string          `json:"button_text" binding:"required"`
	Sections   []ListSection   `json:"sections" binding:"required,min=1"`
}


type ListSection struct {
	Title string        `json:"title,omitempty"`
	Rows  []ListRow     `json:"rows" binding:"required,min=1"`
}


type ListRow struct {
	ID          string `json:"id" binding:"required"`
	Title       string `json:"title" binding:"required"`
	Description string `json:"description,omitempty"`
}


func (h *ButtonHandler) logMessage(apiKey, sessionID, recipient, messageType, content, status, errMsg string) {
	messageLog := &models.MessageLog{
		APIKey:      apiKey,
		SessionID:   sessionID,
		Recipient:   recipient,
		MessageType: messageType,
		Content:     content,
		Status:      status,
		Error:       errMsg,
		CreatedAt:   time.Now(),
	}
	h.db.Create(messageLog)
}
