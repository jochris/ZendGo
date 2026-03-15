package models

import (
	"time"
)


type Session struct {
	ID           int64     `json:"id" gorm:"primaryKey"`
	APIKey       string    `json:"api_key" gorm:"index;not null"`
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


type Webhook struct {
	ID            int64      `json:"id" gorm:"primaryKey"`
	APIKey        string     `json:"api_key" gorm:"index;not null"`
	URL           string     `json:"url" gorm:"not null"`
	Events        string     `json:"events" gorm:"type:text"` 
	Secret        string     `json:"-" gorm:"not null"`       
	IsActive      bool       `json:"is_active" gorm:"default:true"`
	RetryCount    int        `json:"retry_count" gorm:"default:3"`
	Timeout       int        `json:"timeout" gorm:"default:30"` 
	LastTriggered *time.Time `json:"last_triggered,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}


type WebhookEvent struct {
	ID          int64      `json:"id" gorm:"primaryKey"`
	WebhookID   int64      `json:"webhook_id" gorm:"index;not null"`
	EventType   string     `json:"event_type" gorm:"not null"`
	Payload     string     `json:"payload" gorm:"type:text"` 
	Status      string     `json:"status" gorm:"default:'pending'"`
	Attempts    int        `json:"attempts" gorm:"default:0"`
	LastError   string     `json:"last_error,omitempty"`
	NextRetryAt *time.Time `json:"next_retry_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	SentAt      *time.Time `json:"sent_at,omitempty"`
}


type AuditLog struct {
	ID           int64     `json:"id" gorm:"primaryKey"`
	APIKey       string    `json:"api_key" gorm:"index;not null"`
	Action       string    `json:"action" gorm:"not null"`
	Resource     string    `json:"resource" gorm:"not null"`
	ResourceID   string    `json:"resource_id,omitempty"`
	IPAddress    string    `json:"ip_address" gorm:"not null"`
	UserAgent    string    `json:"user_agent" gorm:"type:text"`
	StatusCode   int       `json:"status_code"`
	RequestBody  string    `json:"request_body,omitempty" gorm:"type:text"`
	ResponseBody string    `json:"response_body,omitempty" gorm:"type:text"`
	CreatedAt    time.Time `json:"created_at" gorm:"index"`
}


type MessageTemplate struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	APIKey    string    `json:"api_key" gorm:"index;not null"`
	Name      string    `json:"name" gorm:"not null"`
	Category  string    `json:"category" gorm:"default:'TRANSACTIONAL'"`
	Content   string    `json:"content" gorm:"type:text;not null"`
	Variables string    `json:"variables" gorm:"type:text"` 
	Language  string    `json:"language" gorm:"default:'en'"`
	Status    string    `json:"status" gorm:"default:'active'"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}


type MessageQueue struct {
	ID          int64      `json:"id" gorm:"primaryKey"`
	APIKey      string     `json:"api_key" gorm:"index;not null"`
	SessionID   string     `json:"session_id" gorm:"index;not null"`
	Recipient   string     `json:"recipient" gorm:"not null"`
	MessageType string     `json:"message_type" gorm:"not null"`
	Payload     string     `json:"payload" gorm:"type:text;not null"`
	Priority    int        `json:"priority" gorm:"default:3"` 
	Status      string     `json:"status" gorm:"default:'pending'"`
	ScheduledAt *time.Time `json:"scheduled_at,omitempty"`
	MaxRetries  int        `json:"max_retries" gorm:"default:3"`
	RetryCount  int        `json:"retry_count" gorm:"default:0"`
	LastError   string     `json:"last_error,omitempty"`
	ProcessedAt *time.Time `json:"processed_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at" gorm:"index"`
	UpdatedAt   time.Time  `json:"updated_at"`
}


type IPWhitelist struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	APIKey    string    `json:"api_key" gorm:"index;not null"`
	IPAddress string    `json:"ip_address" gorm:"not null"`
	Type      string    `json:"type" gorm:"default:'whitelist'"`
	CreatedAt time.Time `json:"created_at"`
}
