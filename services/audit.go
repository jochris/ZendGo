package services

import (
	"encoding/json"
	"time"

	"zendgo/models"
	"zendgo/utils/logger"

	"gorm.io/gorm"
)


type AuditService struct {
	db *gorm.DB
}


func NewAuditService(db *gorm.DB) *AuditService {
	return &AuditService{db: db}
}


func (s *AuditService) Log(apiKey, action, resource, resourceID, ipAddress, userAgent string, statusCode int, requestBody, responseBody interface{}) {
	var reqBodyStr, respBodyStr string
	
	if requestBody != nil {
		if bytes, err := json.Marshal(requestBody); err == nil {
			reqBodyStr = string(bytes)
		}
	}
	
	if responseBody != nil {
		if bytes, err := json.Marshal(responseBody); err == nil {
			respBodyStr = string(bytes)
		}
	}

	auditLog := &models.AuditLog{
		APIKey:       apiKey,
		Action:       action,
		Resource:     resource,
		ResourceID:   resourceID,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
		StatusCode:   statusCode,
		RequestBody:  reqBodyStr,
		ResponseBody: respBodyStr,
		CreatedAt:    time.Now(),
	}

	result := s.db.Create(auditLog)
	if result.Error != nil {
		logger.Log.Error().Err(result.Error).
			Str("action", action).
			Str("resource", resource).
			Msg("Failed to create audit log")
	}
}


func (s *AuditService) LogAPIRequest(apiKey, method, path, ipAddress, userAgent string, statusCode int, requestBody, responseBody interface{}) {
	s.Log(apiKey, method, "api:"+path, "", ipAddress, userAgent, statusCode, requestBody, responseBody)
}


func (s *AuditService) GetAuditLogs(apiKey string, startDate, endDate time.Time, action string, limit, offset int) ([]models.AuditLog, int64, error) {
	var logs []models.AuditLog
	var total int64

	query := s.db.Model(&models.AuditLog{}).Where("api_key = ?", apiKey)

	if !startDate.IsZero() {
		query = query.Where("created_at >= ?", startDate)
	}
	if !endDate.IsZero() {
		query = query.Where("created_at <= ?", endDate)
	}
	if action != "" {
		query = query.Where("action = ?", action)
	}

	query.Count(&total)

	if limit <= 0 {
		limit = 50
	}

	result := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&logs)
	return logs, total, result.Error
}


func (s *AuditService) GetAuditLogsByResource(apiKey, resource, resourceID string, limit int) ([]models.AuditLog, error) {
	var logs []models.AuditLog

	query := s.db.Model(&models.AuditLog{}).
		Where("api_key = ?", apiKey).
		Where("resource = ?", resource)

	if resourceID != "" {
		query = query.Where("resource_id = ?", resourceID)
	}

	result := query.Order("created_at DESC").Limit(limit).Find(&logs)
	return logs, result.Error
}


func (s *AuditService) GetActionsSummary(apiKey string, startDate, endDate time.Time) ([]map[string]interface{}, error) {
	var results []map[string]interface{}

	query := s.db.Model(&models.AuditLog{}).
		Select("action, COUNT(*) as count").
		Where("api_key = ?", apiKey)

	if !startDate.IsZero() {
		query = query.Where("created_at >= ?", startDate)
	}
	if !endDate.IsZero() {
		query = query.Where("created_at <= ?", endDate)
	}

	result := query.Group("action").Scan(&results)
	return results, result.Error
}


func (s *AuditService) CleanupOldLogs(days int) (int64, error) {
	cutoffDate := time.Now().AddDate(0, 0, -days)
	
	result := s.db.Where("created_at < ?", cutoffDate).Delete(&models.AuditLog{})
	return result.RowsAffected, result.Error
}
