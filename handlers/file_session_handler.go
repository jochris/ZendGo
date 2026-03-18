package handlers

import (
	"net/http"
	"time"

	"zendgo/services"
	"zendgo/storage"

	"github.com/gin-gonic/gin"
)

type FileSessionHandler struct {
	whatsappService *services.WhatsAppService
	sessionStore    *storage.FileSessionStore
}

func NewFileSessionHandler(sessionStore *storage.FileSessionStore, whatsappService *services.WhatsAppService) *FileSessionHandler {
	return &FileSessionHandler{
		whatsappService: whatsappService,
		sessionStore:    sessionStore,
	}
}

func (h *FileSessionHandler) CreateSession(c *gin.Context) {
	apiKey := c.GetString("api_key")

	var req CreateSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	
	sessionID := generateSessionID(apiKey, req.PhoneNumber)

	
	_, err := h.whatsappService.CreateSession(apiKey, req.PhoneNumber, sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to create database session",
			"message": err.Error(),
		})
		return
	}

	
	session, err := h.sessionStore.CreateSession(apiKey, sessionID, req.PhoneNumber)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to create session",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data": gin.H{
			"session_id":   session.SessionID,
			"phone_number": session.PhoneNumber,
			"status":       session.Status,
			"created_at":   session.CreatedAt,
		},
		"message": "Session created successfully. Use the session_id to generate pairing code.",
	})
}

func (h *FileSessionHandler) GeneratePairingCode(c *gin.Context) {
	apiKey := c.GetString("api_key")
	sessionID := c.Param("session_id")

	
	if !h.sessionStore.SessionExists(apiKey, sessionID) {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "Session not found",
		})
		return
	}

	
	pairingCode, err := h.whatsappService.GeneratePairingCode(sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to generate pairing code",
			"message": err.Error(),
		})
		return
	}

	
	expiration := time.Now().Add(15 * time.Minute)
	h.sessionStore.UpdateSession(apiKey, sessionID, map[string]interface{}{
		"pairing_code":     pairingCode,
		"pairing_code_exp": expiration,
	})

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"session_id":   sessionID,
			"pairing_code": pairingCode,
			"expires_in":   900,
		},
		"message": "Pairing code generated successfully. Enter this code on WhatsApp Web to connect.",
		"instructions": []string{
			"Open WhatsApp Web on your phone",
			"Go to Settings > Linked Devices",
			"Tap 'Link a Device'",
			"Enter the pairing code when prompted",
		},
	})
}

func (h *FileSessionHandler) GeneratePairingQR(c *gin.Context) {
	apiKey := c.GetString("api_key")
	sessionID := c.Param("session_id")

	if !h.sessionStore.SessionExists(apiKey, sessionID) {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "Session not found",
		})
		return
	}

	qrCode, err := h.whatsappService.GeneratePairingQR(sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to generate pairing QR",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"session_id": sessionID,
			"qr_code":    qrCode,
			"expires_in": 40,
		},
		"message": "QR code generated successfully. Scan this code on WhatsApp Web to connect.",
	})
}

func (h *FileSessionHandler) GetSession(c *gin.Context) {
	apiKey := c.GetString("api_key")
	sessionID := c.Param("session_id")

	session, err := h.sessionStore.GetSession(apiKey, sessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "Session not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"session_id":          session.SessionID,
			"phone_number":        session.PhoneNumber,
			"status":              session.Status,
			"is_connected":        session.IsConnected,
			"device_name":         session.DeviceName,
			"device_manufacturer": session.DeviceManufacturer,
			"device_model":        session.DeviceModel,
			"platform_type":       session.PlatformType,
			"created_at":          session.CreatedAt,
			"last_active_at":      session.LastActiveAt,
		},
	})
}

func (h *FileSessionHandler) ListSessions(c *gin.Context) {
	apiKey := c.GetString("api_key")

	sessions, err := h.sessionStore.ListSessions(apiKey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to list sessions",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    sessions,
		"count":   len(sessions),
	})
}

func (h *FileSessionHandler) DisconnectSession(c *gin.Context) {
	apiKey := c.GetString("api_key")
	sessionID := c.Param("session_id")

	
	err := h.whatsappService.DisconnectSession(sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to disconnect session",
			"message": err.Error(),
		})
		return
	}

	
	h.sessionStore.UpdateSession(apiKey, sessionID, map[string]interface{}{
		"status":       "disconnected",
		"is_connected": false,
	})

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Session disconnected successfully",
	})
}

func (h *FileSessionHandler) DeleteSession(c *gin.Context) {
	apiKey := c.GetString("api_key")
	sessionID := c.Param("session_id")

	
	h.whatsappService.DisconnectSession(sessionID)

	
	err := h.sessionStore.DeleteSession(apiKey, sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to delete session",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Session deleted successfully",
	})
}

func (h *FileSessionHandler) GetSessionStatus(c *gin.Context) {
	apiKey := c.GetString("api_key")
	sessionID := c.Param("session_id")

	session, err := h.sessionStore.GetSession(apiKey, sessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "Session not found",
		})
		return
	}

	status := "disconnected"
	if session.IsConnected {
		status = "connected"
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"session_id":   sessionID,
			"is_connected": session.IsConnected,
			"status":       status,
			"checked_at":   time.Now(),
		},
	})
}

func generateSessionID(apiKey, phoneNumber string) string {
	if phoneNumber == "" {
		return "session_" + time.Now().Format("20060102150405")
	}
	return phoneNumber + "_" + time.Now().Format("20060102150405")
}
