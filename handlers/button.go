package handlers

import (
	"net/http"
	"time"

	"zendgo/services"
	"zendgo/storage"

	"github.com/gin-gonic/gin"
)

type ButtonHandler struct {
	whatsappService *services.WhatsAppService
	fileStore       *storage.FileSessionStore
}

func NewButtonHandler(whatsappService *services.WhatsAppService, fileStore *storage.FileSessionStore) *ButtonHandler {
	return &ButtonHandler{
		whatsappService: whatsappService,
		fileStore:       fileStore,
	}
}

func (h *ButtonHandler) logMessage(apiKey, sessionID, recipient, messageType, content, messageID, status, errMsg string) {
	// Resolve LID to Phone Number for logging if it's a LID
	resolvedRecipient := h.whatsappService.ResolveLIDToPhone(sessionID, recipient)

	now := time.Now()
	messageLog := storage.MessageData{
		ID:          now.UnixNano(),
		MessageID:   messageID,
		Recipient:   resolvedRecipient,
		MessageType: messageType,
		Content:     content,
		Status:      status,
		Error:       errMsg,
		CreatedAt:   now,
	}
	
	if status == "sent" {
		messageLog.DeliveredAt = &now
	}

	h.fileStore.AddMessage(apiKey, sessionID, messageLog)
}

// Structs untuk validasi yang ketat per tipe tombol
type ButtonBaseRequest struct {
	SessionID string `json:"session_id" binding:"required"`
	Recipient string `json:"recipient" binding:"required"`
	Title     string `json:"title"`
	Message   string `json:"message" binding:"required"`
	Footer    string `json:"footer"`
}

type CTAUrlRequest struct {
	ButtonBaseRequest
	DisplayText string `json:"display_text" binding:"required"`
	URL         string `json:"url" binding:"required,url"`
}

type CTACallRequest struct {
	ButtonBaseRequest
	DisplayText string `json:"display_text" binding:"required"`
	Phone       string `json:"phone" binding:"required"`
}

type CTACopyRequest struct {
	ButtonBaseRequest
	DisplayText string `json:"display_text" binding:"required"`
	Payload     string `json:"payload" binding:"required"`
}

type QuickReplyRequest struct {
	ButtonBaseRequest
	Buttons []struct {
		ID   string `json:"id" binding:"required"`
		Text string `json:"text" binding:"required"`
	} `json:"buttons" binding:"required"`
}

// Endpoint untuk CTA URL
func (h *ButtonHandler) SendCTAUrl(c *gin.Context) {
	apiKey := c.GetString("api_key")
	var req CTAUrlRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "Invalid request parameters", "message": err.Error()})
		return
	}

	// Bungkus jadi format yang diterima service
	buttons := []interface{}{
		map[string]interface{}{
			"id":   "url_btn_1",
			"text": req.DisplayText,
			"type": "cta_url",
			"url":  req.URL,
		},
	}

	messageID, err := h.whatsappService.SendFullButtonMessage(req.SessionID, req.Recipient, req.Message, req.Footer, req.Title, buttons)
	if err != nil {
		h.logMessage(apiKey, req.SessionID, req.Recipient, "cta_url", req.URL, "", "failed", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Failed to send URL button", "message": err.Error()})
		return
	}

	h.logMessage(apiKey, req.SessionID, req.Recipient, "cta_url", req.URL, messageID, "sent", "")
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "URL button sent", "data": gin.H{"message_id": messageID}})
}

// Endpoint untuk CTA Call
func (h *ButtonHandler) SendCTACall(c *gin.Context) {
	apiKey := c.GetString("api_key")
	var req CTACallRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "Invalid request", "message": err.Error()})
		return
	}

	buttons := []interface{}{
		map[string]interface{}{
			"id":    "call_btn_1",
			"text":  req.DisplayText,
			"type":  "cta_call",
			"phone": req.Phone,
		},
	}

	messageID, err := h.whatsappService.SendFullButtonMessage(req.SessionID, req.Recipient, req.Message, req.Footer, req.Title, buttons)
	if err != nil {
		h.logMessage(apiKey, req.SessionID, req.Recipient, "cta_call", req.Phone, "", "failed", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Failed to send Call button", "message": err.Error()})
		return
	}

	h.logMessage(apiKey, req.SessionID, req.Recipient, "cta_call", req.Phone, messageID, "sent", "")
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Call button sent", "data": gin.H{"message_id": messageID}})
}

// Endpoint untuk CTA Copy
func (h *ButtonHandler) SendCTACopy(c *gin.Context) {
	apiKey := c.GetString("api_key")
	var req CTACopyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "Invalid request", "message": err.Error()})
		return
	}

	buttons := []interface{}{
		map[string]interface{}{
			"id":      "copy_btn_1",
			"text":    req.DisplayText,
			"type":    "cta_copy",
			"payload": req.Payload,
		},
	}

	messageID, err := h.whatsappService.SendFullButtonMessage(req.SessionID, req.Recipient, req.Message, req.Footer, req.Title, buttons)
	if err != nil {
		h.logMessage(apiKey, req.SessionID, req.Recipient, "cta_copy", req.Payload, "", "failed", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Failed to send Copy button", "message": err.Error()})
		return
	}

	h.logMessage(apiKey, req.SessionID, req.Recipient, "cta_copy", req.Payload, messageID, "sent", "")
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Copy button sent", "data": gin.H{"message_id": messageID}})
}

// Endpoint untuk Quick Reply (Bisa banyak tombol)
func (h *ButtonHandler) SendQuickReply(c *gin.Context) {
	apiKey := c.GetString("api_key")
	var req QuickReplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "Invalid request", "message": err.Error()})
		return
	}

	var buttons []interface{}
	for _, b := range req.Buttons {
		buttons = append(buttons, map[string]interface{}{
			"id":   b.ID,
			"text": b.Text,
			"type": "quick_reply",
		})
	}

	messageID, err := h.whatsappService.SendFullButtonMessage(req.SessionID, req.Recipient, req.Message, req.Footer, req.Title, buttons)
	if err != nil {
		h.logMessage(apiKey, req.SessionID, req.Recipient, "quick_reply", req.Message, "", "failed", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Failed to send Quick Reply button", "message": err.Error()})
		return
	}

	h.logMessage(apiKey, req.SessionID, req.Recipient, "quick_reply", req.Message, messageID, "sent", "")
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Quick reply button sent", "data": gin.H{"message_id": messageID}})
}

// Endpoint legacy (untuk mix buttons) tetap dipertahankan
type ButtonRequest struct {
	SessionID string `json:"session_id" binding:"required"`
	Recipient string `json:"recipient" binding:"required"`
	Title     string `json:"title"`
	Message   string `json:"message" binding:"required"`
	Footer    string `json:"footer"`
	Buttons   []struct {
		ID      string `json:"id" binding:"required"`
		Text    string `json:"text" binding:"required"`
		Type    string `json:"type"` 
		URL     string `json:"url"`     
		Phone   string `json:"phone"`   
		Payload string `json:"payload"` 
	} `json:"buttons" binding:"required"`
}

func (h *ButtonHandler) SendFullButtonMessage(c *gin.Context) {
	apiKey := c.GetString("api_key")
	var req ButtonRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "Invalid request", "message": err.Error()})
		return
	}

	buttons := make([]interface{}, len(req.Buttons))
	for i, b := range req.Buttons {
		buttons[i] = map[string]interface{}{
			"id":      b.ID,
			"text":    b.Text,
			"type":    b.Type,
			"url":     b.URL,     
			"phone":   b.Phone,   
			"payload": b.Payload, 
		}
	}

	messageID, err := h.whatsappService.SendFullButtonMessage(req.SessionID, req.Recipient, req.Message, req.Footer, req.Title, buttons)
	if err != nil {
		h.logMessage(apiKey, req.SessionID, req.Recipient, "mix_button", req.Message, "", "failed", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Failed to send full button message", "message": err.Error()})
		return
	}

	h.logMessage(apiKey, req.SessionID, req.Recipient, "mix_button", req.Message, messageID, "sent", "")
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Full button message sent successfully",
		"data": gin.H{
			"message_id": messageID,
			"recipient":  req.Recipient,
		},
	})
}
