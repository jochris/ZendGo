package services

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"zendgo/models"

	"gorm.io/gorm"
)


type APIKeyService struct {
	db *gorm.DB
}


func NewAPIKeyService(db *gorm.DB) *APIKeyService {
	return &APIKeyService{db: db}
}


func generateAPIKey() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return "zendgo_" + hex.EncodeToString(bytes), nil
}


func (s *APIKeyService) CreateAPIKey(name, userID string, rateLimit, rateWindow int) (*models.APIKey, error) {
	key, err := generateAPIKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate API key: %w", err)
	}

	apiKey := &models.APIKey{
		Key:        key,
		Name:       name,
		UserID:     userID,
		IsActive:   true,
		RateLimit:  rateLimit,
		RateWindow: rateWindow,
	}

	result := s.db.Create(apiKey)
	if result.Error != nil {
		return nil, result.Error
	}

	return apiKey, nil
}


func (s *APIKeyService) GetAPIKey(key string) (*models.APIKey, error) {
	var apiKey models.APIKey
	result := s.db.Where("key = ? AND is_active = ?", key, true).First(&apiKey)
	if result.Error != nil {
		return nil, result.Error
	}
	return &apiKey, nil
}


func (s *APIKeyService) ValidateAPIKey(key string) (*models.APIKey, error) {
	return s.GetAPIKey(key)
}


func (s *APIKeyService) RevokeAPIKey(key string) error {
	result := s.db.Model(&models.APIKey{}).Where("key = ?", key).Update("is_active", false)
	return result.Error
}


func (s *APIKeyService) ListAPIKeys(userID string) ([]models.APIKey, error) {
	var apiKeys []models.APIKey
	result := s.db.Where("user_id = ?", userID).Find(&apiKeys)
	if result.Error != nil {
		return nil, result.Error
	}
	return apiKeys, nil
}


func (s *APIKeyService) UpdateAPIKey(key string, name string, rateLimit, rateWindow int) error {
	result := s.db.Model(&models.APIKey{}).Where("key = ?", key).Updates(map[string]interface{}{
		"name":        name,
		"rate_limit":  rateLimit,
		"rate_window": rateWindow,
		"updated_at":  time.Now(),
	})
	return result.Error
}


func (s *APIKeyService) DeleteAPIKey(key string) error {
	result := s.db.Where("key = ?", key).Delete(&models.APIKey{})
	return result.Error
}
