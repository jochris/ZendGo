package handlers

import (
	"net/http"
	"strconv"
	"time"

	"zendgo/services"

	"github.com/gin-gonic/gin"
)


type AuditHandler struct {
	auditService *services.AuditService
}


func NewAuditHandler(auditService *services.AuditService) *AuditHandler {
	return &AuditHandler{auditService: auditService}
}


func (h *AuditHandler) GetAuditLogs(c *gin.Context) {
	apiKey := c.GetString("api_key")

	
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	action := c.Query("action")
	resource := c.Query("resource")
	resourceID := c.Query("resource_id")

	
	var startDate, endDate time.Time
	dateFrom := c.Query("date_from")
	dateTo := c.Query("date_to")

	if dateFrom != "" {
		startDate, _ = time.Parse("2006-01-02", dateFrom)
	}
	if dateTo != "" {
		endDate, _ = time.Parse("2006-01-02", dateTo)
		endDate = time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 23, 59, 59, 0, endDate.Location())
	}

	
	var logs interface{}
	var total int64
	var err error

	if resource != "" {
		logs, err = h.auditService.GetAuditLogsByResource(apiKey, resource, resourceID, limit)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "Failed to get audit logs",
				"message": err.Error(),
			})
			return
		}
	} else {
		logs, total, err = h.auditService.GetAuditLogs(apiKey, startDate, endDate, action, limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "Failed to get audit logs",
				"message": err.Error(),
			})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    logs,
		"pagination": gin.H{
			"limit":  limit,
			"offset": offset,
			"total":  total,
		},
	})
}


func (h *AuditHandler) GetAuditSummary(c *gin.Context) {
	apiKey := c.GetString("api_key")

	dateFrom := c.Query("date_from")
	dateTo := c.Query("date_to")

	var startDate, endDate time.Time
	if dateFrom != "" {
		startDate, _ = time.Parse("2006-01-02", dateFrom)
	}
	if dateTo != "" {
		endDate, _ = time.Parse("2006-01-02", dateTo)
		endDate = time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 23, 59, 59, 0, endDate.Location())
	}

	summary, err := h.auditService.GetActionsSummary(apiKey, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to get audit summary",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    summary,
	})
}
