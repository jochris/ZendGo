package handlers

import (
	"net/http"
	"time"

	"zendgo/models"
	"zendgo/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)


type SessionHandler struct {
	whatsappService *services.WhatsAppService
	db              *gorm.DB
}


func NewSessionHandler(db *gorm.DB, whatsappService *services.WhatsAppService) *SessionHandler {
	return &SessionHandler{
		whatsappService: whatsappService,
		db:              db,
	}
}


type CreateSessionRequest struct {
	PhoneNumber string `json:"phone_number" binding:"required"`
}



func (h *SessionHandler) CreateSession(c *gin.Context) {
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

	session, err := h.whatsappService.CreateSession(apiKey, req.PhoneNumber, "")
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
			"id":           session.ID,
			"session_id":   session.SessionID,
			"phone_number": session.PhoneNumber,
			"status":       session.Status,
			"created_at":   session.CreatedAt,
		},
		"message": "Session created successfully. Use the session_id to generate pairing code.",
	})
}



func (h *SessionHandler) GeneratePairingCode(c *gin.Context) {
	sessionID := c.Param("session_id")

	pairingCode, err := h.whatsappService.GeneratePairingCode(sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to generate pairing code",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"session_id":   sessionID,
			"pairing_code": pairingCode,
			"expires_in":   15 * 60, 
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



func (h *SessionHandler) GetSession(c *gin.Context) {
	sessionID := c.Param("session_id")

	session, err := h.whatsappService.GetSession(sessionID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"error":   "Session not found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "Failed to get session",
				"message": err.Error(),
			})
		}
		return
	}

	isConnected, _ := h.whatsappService.GetSessionStatus(sessionID)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"id":               session.ID,
			"session_id":       session.SessionID,
			"phone_number":     session.PhoneNumber,
			"status":           session.Status,
			"is_connected":     isConnected,
			"device_name":      session.DeviceName,
			"device_manufacturer": session.DeviceManufacturer,
			"device_model":     session.DeviceModel,
			"platform_type":    session.PlatformType,
			"created_at":       session.CreatedAt,
			"last_active_at":   session.LastActiveAt,
		},
	})
}



func (h *SessionHandler) ListSessions(c *gin.Context) {
	apiKey := c.GetString("api_key")

	var sessions []models.Session
	result := h.db.Where("api_key = ?", apiKey).Find(&sessions)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to list sessions",
			"message": result.Error.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    sessions,
		"count":   len(sessions),
	})
}



func (h *SessionHandler) DisconnectSession(c *gin.Context) {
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

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Session disconnected successfully",
	})
}



func (h *SessionHandler) DeleteSession(c *gin.Context) {
	sessionID := c.Param("session_id")

	err := h.whatsappService.DeleteSession(sessionID)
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



func (h *SessionHandler) GetSessionStatus(c *gin.Context) {
	sessionID := c.Param("session_id")

	isConnected, err := h.whatsappService.GetSessionStatus(sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to get session status",
			"message": err.Error(),
		})
		return
	}

	status := "disconnected"
	if isConnected {
		status = "connected"
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"session_id":   sessionID,
			"is_connected": isConnected,
			"status":       status,
			"checked_at":   time.Now(),
		},
	})
}
