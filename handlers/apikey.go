package handlers

import (
	"net/http"

	"zendgo/models"
	"zendgo/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)


type APIKeyHandler struct {
	apiKeyService *services.APIKeyService
	db            *gorm.DB
}


func NewAPIKeyHandler(db *gorm.DB) *APIKeyHandler {
	return &APIKeyHandler{
		apiKeyService: services.NewAPIKeyService(db),
		db:            db,
	}
}


type CreateAPIKeyRequest struct {
	Name       string `json:"name" binding:"required"`
	UserID     string `json:"user_id"`
	RateLimit  int    `json:"rate_limit"`
	RateWindow int    `json:"rate_window"`
}



func (h *APIKeyHandler) CreateAPIKey(c *gin.Context) {
	var req CreateAPIKeyRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	
	if req.RateLimit <= 0 {
		req.RateLimit = 100
	}
	if req.RateWindow <= 0 {
		req.RateWindow = 3600
	}

	apiKey, err := h.apiKeyService.CreateAPIKey(req.Name, req.UserID, req.RateLimit, req.RateWindow)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to create API key",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data": gin.H{
			"api_key":     apiKey.Key,
			"name":        apiKey.Name,
			"user_id":     apiKey.UserID,
			"rate_limit":  apiKey.RateLimit,
			"rate_window": apiKey.RateWindow,
			"is_active":   apiKey.IsActive,
			"created_at":  apiKey.CreatedAt,
		},
		"message": "API key created successfully",
	})
}



func (h *APIKeyHandler) GetAPIKey(c *gin.Context) {
	key := c.Param("key")

	apiKey, err := h.apiKeyService.GetAPIKey(key)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"error":   "API key not found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "Failed to get API key",
				"message": err.Error(),
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"key":         apiKey.Key,
			"name":        apiKey.Name,
			"user_id":     apiKey.UserID,
			"rate_limit":  apiKey.RateLimit,
			"rate_window": apiKey.RateWindow,
			"is_active":   apiKey.IsActive,
			"created_at":  apiKey.CreatedAt,
		},
	})
}



func (h *APIKeyHandler) ListAPIKeys(c *gin.Context) {
	userID := c.Query("user_id")

	var apiKeys []models.APIKey
	var result *gorm.DB

	if userID != "" {
		result = h.db.Where("user_id = ?", userID).Find(&apiKeys)
	} else {
		result = h.db.Find(&apiKeys)
	}

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to list API keys",
			"message": result.Error.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    apiKeys,
		"count":   len(apiKeys),
	})
}



func (h *APIKeyHandler) RevokeAPIKey(c *gin.Context) {
	key := c.Param("key")

	err := h.apiKeyService.RevokeAPIKey(key)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to revoke API key",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "API key revoked successfully",
	})
}



func (h *APIKeyHandler) UpdateAPIKey(c *gin.Context) {
	key := c.Param("key")

	var req CreateAPIKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	err := h.apiKeyService.UpdateAPIKey(key, req.Name, req.RateLimit, req.RateWindow)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to update API key",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "API key updated successfully",
	})
}



func (h *APIKeyHandler) DeleteAPIKey(c *gin.Context) {
	key := c.Param("key")

	err := h.apiKeyService.DeleteAPIKey(key)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to delete API key",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "API key deleted successfully",
	})
}
