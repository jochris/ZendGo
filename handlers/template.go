package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"zendgo/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)


type MessageTemplateHandler struct {
	db *gorm.DB
}


func NewMessageTemplateHandler(db *gorm.DB) *MessageTemplateHandler {
	return &MessageTemplateHandler{db: db}
}


type CreateTemplateRequest struct {
	Name      string   `json:"name" binding:"required"`
	Category  string   `json:"category" binding:"required,oneof=TRANSACTIONAL MARKETING UTILITY"`
	Content   string   `json:"content" binding:"required"`
	Variables []string `json:"variables"`
	Language  string   `json:"language" default:"en"`
}


func (h *MessageTemplateHandler) CreateTemplate(c *gin.Context) {
	apiKey := c.GetString("api_key")

	var req CreateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	variablesJSON, _ := json.Marshal(req.Variables)

	template := &models.MessageTemplate{
		APIKey:    apiKey,
		Name:      req.Name,
		Category:  req.Category,
		Content:   req.Content,
		Variables: string(variablesJSON),
		Language:  req.Language,
		Status:    "active",
	}

	result := h.db.Create(template)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to create template",
			"message": result.Error.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    template,
		"message": "Template created successfully",
	})
}


func (h *MessageTemplateHandler) ListTemplates(c *gin.Context) {
	apiKey := c.GetString("api_key")
	category := c.Query("category")
	status := c.Query("status")

	var templates []models.MessageTemplate
	query := h.db.Where("api_key = ?", apiKey)

	if category != "" {
		query = query.Where("category = ?", category)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	result := query.Find(&templates)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to list templates",
			"message": result.Error.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    templates,
		"count":   len(templates),
	})
}


func (h *MessageTemplateHandler) GetTemplate(c *gin.Context) {
	apiKey := c.GetString("api_key")
	id := c.Param("id")

	idInt, _ := strconv.ParseInt(id, 10, 64)

	var template models.MessageTemplate
	result := h.db.Where("id = ? AND api_key = ?", idInt, apiKey).First(&template)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"error":   "Template not found",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "Failed to get template",
				"message": result.Error.Error(),
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    template,
	})
}


func (h *MessageTemplateHandler) UpdateTemplate(c *gin.Context) {
	apiKey := c.GetString("api_key")
	id := c.Param("id")

	idInt, _ := strconv.ParseInt(id, 10, 64)

	var req CreateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	variablesJSON, _ := json.Marshal(req.Variables)

	updates := map[string]interface{}{
		"name":      req.Name,
		"category":  req.Category,
		"content":   req.Content,
		"variables": string(variablesJSON),
		"language":  req.Language,
	}

	result := h.db.Model(&models.MessageTemplate{}).
		Where("id = ? AND api_key = ?", idInt, apiKey).
		Updates(updates)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to update template",
			"message": result.Error.Error(),
		})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "Template not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Template updated successfully",
	})
}


func (h *MessageTemplateHandler) DeleteTemplate(c *gin.Context) {
	apiKey := c.GetString("api_key")
	id := c.Param("id")

	idInt, _ := strconv.ParseInt(id, 10, 64)

	result := h.db.Where("id = ? AND api_key = ?", idInt, apiKey).Delete(&models.MessageTemplate{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to delete template",
			"message": result.Error.Error(),
		})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "Template not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Template deleted successfully",
	})
}


func (h *MessageTemplateHandler) RenderTemplate(c *gin.Context) {
	id := c.Param("id")
	variables := make(map[string]string)
	if err := c.ShouldBindJSON(&variables); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid variables",
			"message": err.Error(),
		})
		return
	}

	idInt, _ := strconv.ParseInt(id, 10, 64)

	var template models.MessageTemplate
	result := h.db.First(&template, idInt)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "Template not found",
		})
		return
	}

	
	content := template.Content
	for key, value := range variables {
		content = replaceAll(content, "{{"+key+"}}", value)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"template_id":   template.ID,
			"template_name": template.Name,
			"rendered":      content,
		},
	})
}

func replaceAll(s, old, new string) string {
	for i := 0; ; {
		idx := indexOf(s, old)
		if idx == -1 {
			break
		}
		s = s[:idx] + new + s[idx+len(old):]
		i++
	}
	return s
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
