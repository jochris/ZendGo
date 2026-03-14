package models

import (
	"time"
)


type Session struct {
	ID           int64     `json:"id" gorm:"primaryKey"`
	APIKey       string    `json:"api_key" gorm:"uniqueIndex;not null"`
	PhoneNumber  string    `json:"phone_number" gorm:"not null"`
	SessionID    string    `json:"session_id" gorm:"uniqueIndex"`
	Status       string    `json:"status" gorm:"default:'pending'"` 
	PairingCode  string    `json:"pairing_code,omitempty"`
	PairingCodeExp time.Time `json:"pairing_code_exp,omitempty"`
	DeviceName   string    `json:"device_name,omitempty"`
	DeviceManufacturer string `json:"device_manufacturer,omitempty"`
	DeviceModel  string    `json:"device_model,omitempty"`
	PlatformType string    `json:"platform_type,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	LastActiveAt *time.Time `json:"last_active_at,omitempty"`
}


type APIKey struct {
	ID          int64     `json:"id" gorm:"primaryKey"`
	Key         string    `json:"key" gorm:"uniqueIndex;not null"`
	Name        string    `json:"name" gorm:"not null"`
	UserID      string    `json:"user_id" gorm:"index"`
	IsActive    bool      `json:"is_active" gorm:"default:true"`
	RateLimit   int       `json:"rate_limit" gorm:"default:100"`
	RateWindow  int       `json:"rate_window" gorm:"default:3600"` 
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}


type RateLimit struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	APIKey    string    `json:"api_key" gorm:"index;not null"`
	Endpoint  string    `json:"endpoint" gorm:"not null"`
	Count     int       `json:"count" gorm:"default:1"`
	ResetAt   time.Time `json:"reset_at" gorm:"index"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}


type MessageLog struct {
	ID          int64      `json:"id" gorm:"primaryKey"`
	APIKey      string     `json:"api_key" gorm:"index;not null"`
	SessionID   string     `json:"session_id" gorm:"index;not null"`
	Recipient   string     `json:"recipient" gorm:"not null"`
	MessageType string     `json:"message_type" gorm:"not null"` 
	Content     string     `json:"content" gorm:"type:text"`
	MessageID   string     `json:"message_id" gorm:"index"`
	Status      string     `json:"status" gorm:"default:'sent'"` 
	Error       string     `json:"error,omitempty"`
	Footer      string     `json:"footer,omitempty"`
	Metadata    string     `json:"metadata,omitempty" gorm:"type:text"` 
	RetryCount  int        `json:"retry_count" gorm:"default:0"`
	CreatedAt   time.Time  `json:"created_at"`
	DeliveredAt *time.Time `json:"delivered_at,omitempty"`
	ReadAt      *time.Time `json:"read_at,omitempty"`
}


func (MessageLog) TableName() string {
	return "message_logs"
}
