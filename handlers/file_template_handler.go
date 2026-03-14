package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"zendgo/storage"

	"github.com/gin-gonic/gin"
)

type FileTemplateHandler struct {
	sessionStore *storage.FileSessionStore
}

func NewFileTemplateHandler(sessionStore *storage.FileSessionStore) *FileTemplateHandler {
	return &FileTemplateHandler{sessionStore: sessionStore}
}

type FileCreateTemplateRequest struct {
	Name      string   `json:"name" binding:"required"`
	Category  string   `json:"category" binding:"required,oneof=TRANSACTIONAL MARKETING UTILITY"`
	Content   string   `json:"content" binding:"required"`
	Variables []string `json:"variables"`
	Language  string   `json:"language" default:"en"`
}

func (h *FileTemplateHandler) CreateTemplate(c *gin.Context) {
	apiKey := c.GetString("api_key")
	sessionID := c.Param("session_id")

	var req FileCreateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	template := storage.TemplateData{
		ID:        time.Now().UnixNano(),
		Name:      req.Name,
		Category:  req.Category,
		Content:   req.Content,
		Variables: req.Variables,
		Language:  req.Language,
		Status:    "active",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err := h.sessionStore.AddTemplate(apiKey, sessionID, template)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to create template",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    template,
		"message": "Template created successfully",
	})
}

func (h *FileTemplateHandler) ListTemplates(c *gin.Context) {
	apiKey := c.GetString("api_key")
	sessionID := c.Param("session_id")

	templates, err := h.sessionStore.GetTemplates(apiKey, sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to list templates",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    templates.Templates,
		"count":   templates.Total,
	})
}

func (h *FileTemplateHandler) GetTemplate(c *gin.Context) {
	apiKey := c.GetString("api_key")
	sessionID := c.Param("session_id")
	id := c.Param("id")

	idInt, _ := strconv.ParseInt(id, 10, 64)

	templates, err := h.sessionStore.GetTemplates(apiKey, sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to get template",
			"message": err.Error(),
		})
		return
	}

	for _, t := range templates.Templates {
		if t.ID == idInt {
			c.JSON(http.StatusOK, gin.H{
				"success": true,
				"data":    t,
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"success": false,
		"error":   "Template not found",
	})
}

func (h *FileTemplateHandler) UpdateTemplate(c *gin.Context) {
	apiKey := c.GetString("api_key")
	sessionID := c.Param("session_id")
	id := c.Param("id")

	idInt, _ := strconv.ParseInt(id, 10, 64)

	var req FileCreateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	templates, err := h.sessionStore.GetTemplates(apiKey, sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to update template",
			"message": err.Error(),
		})
		return
	}

	updated := storage.TemplateData{}
	found := false

	for _, t := range templates.Templates {
		if t.ID == idInt {
			updated = storage.TemplateData{
				ID:        t.ID,
				Name:      req.Name,
				Category:  req.Category,
				Content:   req.Content,
				Variables: req.Variables,
				Language:  req.Language,
				Status:    t.Status,
				CreatedAt: t.CreatedAt,
				UpdatedAt: time.Now(),
			}
			found = true
			break
		}
	}

	if !found {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "Template not found",
		})
		return
	}

	err = h.sessionStore.UpdateTemplate(apiKey, sessionID, idInt, updated)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to update template",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Template updated successfully",
	})
}

func (h *FileTemplateHandler) DeleteTemplate(c *gin.Context) {
	apiKey := c.GetString("api_key")
	sessionID := c.Param("session_id")
	id := c.Param("id")

	idInt, _ := strconv.ParseInt(id, 10, 64)

	err := h.sessionStore.DeleteTemplate(apiKey, sessionID, idInt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to delete template",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Template deleted successfully",
	})
}

func (h *FileTemplateHandler) RenderTemplate(c *gin.Context) {
	sessionID := c.Param("session_id")
	apiKey := c.GetString("api_key")
	id := c.Param("id")

	idInt, _ := strconv.ParseInt(id, 10, 64)

	variables := make(map[string]string)
	if err := c.ShouldBindJSON(&variables); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid variables",
			"message": err.Error(),
		})
		return
	}

	templates, err := h.sessionStore.GetTemplates(apiKey, sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to render template",
			"message": err.Error(),
		})
		return
	}

	var template *storage.TemplateData
	for _, t := range templates.Templates {
		if t.ID == idInt {
			template = &t
			break
		}
	}

	if template == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "Template not found",
		})
		return
	}

	
	content := template.Content
	for key, value := range variables {
		content = strings.ReplaceAll(content, "{{"+key+"}}", value)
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

func (h *FileTemplateHandler) GetWebhookEvents(c *gin.Context) {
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
