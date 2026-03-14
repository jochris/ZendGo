package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)


type FileSessionStore struct {
	baseDir string
	mu      sync.RWMutex
}


type SessionData struct {
	SessionID          string     `json:"session_id"`
	APIKey             string     `json:"api_key"`
	PhoneNumber        string     `json:"phone_number"`
	Status             string     `json:"status"`
	PairingCode        string     `json:"pairing_code,omitempty"`
	PairingCodeExp     *time.Time `json:"pairing_code_exp,omitempty"`
	DeviceName         string     `json:"device_name,omitempty"`
	DeviceManufacturer string     `json:"device_manufacturer,omitempty"`
	DeviceModel        string     `json:"device_model,omitempty"`
	PlatformType       string     `json:"platform_type,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	LastActiveAt       *time.Time `json:"last_active_at,omitempty"`
	IsConnected        bool       `json:"is_connected"`
}


type MessageData struct {
	ID          int64      `json:"id"`
	MessageID   string     `json:"message_id"`
	Recipient   string     `json:"recipient"`
	MessageType string     `json:"message_type"`
	Content     string     `json:"content"`
	Status      string     `json:"status"`
	Error       string     `json:"error,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	DeliveredAt *time.Time `json:"delivered_at,omitempty"`
	ReadAt      *time.Time `json:"read_at,omitempty"`
}


type MessageHistory struct {
	Messages []MessageData `json:"messages"`
	Total    int           `json:"total"`
}


type WebhookData struct {
	ID            int64      `json:"id"`
	URL           string     `json:"url"`
	Events        []string   `json:"events"`
	Secret        string     `json:"secret"`
	IsActive      bool       `json:"is_active"`
	Timeout       int        `json:"timeout"`
	RetryCount    int        `json:"retry_count"`
	LastTriggered *time.Time `json:"last_triggered,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}


type WebhookList struct {
	Webhooks []WebhookData `json:"webhooks"`
	Total    int           `json:"total"`
}


type TemplateData struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Category  string    `json:"category"`
	Content   string    `json:"content"`
	Variables []string  `json:"variables"`
	Language  string    `json:"language"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}


type TemplateList struct {
	Templates []TemplateData `json:"templates"`
	Total     int            `json:"total"`
}


func NewFileSessionStore(baseDir string) (*FileSessionStore, error) {
	
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create base directory: %w", err)
	}

	return &FileSessionStore{
		baseDir: baseDir,
	}, nil
}


func (s *FileSessionStore) getAPIKeyDir(apiKey string) string {
	return filepath.Join(s.baseDir, apiKey)
}


func (s *FileSessionStore) getSessionDir(apiKey, sessionID string) string {
	return filepath.Join(s.getAPIKeyDir(apiKey), sessionID)
}


func (s *FileSessionStore) ensureAPIDir(apiKey string) error {
	dir := s.getAPIKeyDir(apiKey)
	return os.MkdirAll(dir, 0755)
}


func (s *FileSessionStore) ensureSessionDir(apiKey, sessionID string) error {
	if err := s.ensureAPIDir(apiKey); err != nil {
		return err
	}
	dir := s.getSessionDir(apiKey, sessionID)
	return os.MkdirAll(dir, 0755)
}


func (s *FileSessionStore) readJSON(filename string, data interface{}) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	return decoder.Decode(data)
}


func (s *FileSessionStore) writeJSON(filename string, data interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	
	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}


func (s *FileSessionStore) CreateSession(apiKey, sessionID, phoneNumber string) (*SessionData, error) {
	if err := s.ensureSessionDir(apiKey, sessionID); err != nil {
		return nil, err
	}

	now := time.Now()
	session := &SessionData{
		SessionID:     sessionID,
		APIKey:        apiKey,
		PhoneNumber:   phoneNumber,
		Status:        "pending",
		CreatedAt:     now,
		UpdatedAt:     now,
		IsConnected:   false,
	}

	filename := filepath.Join(s.getSessionDir(apiKey, sessionID), "session.json")
	if err := s.writeJSON(filename, session); err != nil {
		return nil, err
	}

	return session, nil
}


func (s *FileSessionStore) GetSession(apiKey, sessionID string) (*SessionData, error) {
	filename := filepath.Join(s.getSessionDir(apiKey, sessionID), "session.json")
	session := &SessionData{}

	if err := s.readJSON(filename, session); err != nil {
		return nil, err
	}

	return session, nil
}


func (s *FileSessionStore) UpdateSession(apiKey, sessionID string, updates map[string]interface{}) error {
	session, err := s.GetSession(apiKey, sessionID)
	if err != nil {
		return err
	}

	
	for key, value := range updates {
		switch key {
		case "status":
			session.Status = value.(string)
		case "pairing_code":
			session.PairingCode = value.(string)
		case "pairing_code_exp":
			if t, ok := value.(time.Time); ok {
				session.PairingCodeExp = &t
			}
		case "device_name":
			session.DeviceName = value.(string)
		case "device_manufacturer":
			session.DeviceManufacturer = value.(string)
		case "device_model":
			session.DeviceModel = value.(string)
		case "platform_type":
			session.PlatformType = value.(string)
		case "is_connected":
			session.IsConnected = value.(bool)
		case "last_active_at":
			if t, ok := value.(time.Time); ok {
				session.LastActiveAt = &t
			}
		}
	}

	session.UpdatedAt = time.Now()

	filename := filepath.Join(s.getSessionDir(apiKey, sessionID), "session.json")
	return s.writeJSON(filename, session)
}


func (s *FileSessionStore) DeleteSession(apiKey, sessionID string) error {
	dir := s.getSessionDir(apiKey, sessionID)
	return os.RemoveAll(dir)
}


func (s *FileSessionStore) ListSessions(apiKey string) ([]SessionData, error) {
	dir := s.getAPIKeyDir(apiKey)

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var sessions []SessionData
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		sessionID := entry.Name()
		session, err := s.GetSession(apiKey, sessionID)
		if err != nil {
			continue
		}

		sessions = append(sessions, *session)
	}

	return sessions, nil
}


func (s *FileSessionStore) AddMessage(apiKey, sessionID string, message MessageData) error {
	filename := filepath.Join(s.getSessionDir(apiKey, sessionID), "messages.json")

	history := &MessageHistory{}
	if err := s.readJSON(filename, history); err != nil {
		
		history = &MessageHistory{}
	}

	history.Messages = append(history.Messages, message)
	history.Total = len(history.Messages)

	return s.writeJSON(filename, history)
}


func (s *FileSessionStore) GetMessages(apiKey, sessionID string, limit, offset int) (*MessageHistory, error) {
	filename := filepath.Join(s.getSessionDir(apiKey, sessionID), "messages.json")

	history := &MessageHistory{}
	if err := s.readJSON(filename, history); err != nil {
		return &MessageHistory{}, nil
	}

	
	start := offset
	end := start + limit

	if start > len(history.Messages) {
		return &MessageHistory{Messages: []MessageData{}, Total: history.Total}, nil
	}

	if end > len(history.Messages) {
		end = len(history.Messages)
	}

	paged := MessageHistory{
		Messages: history.Messages[start:end],
		Total:    history.Total,
	}

	return &paged, nil
}


func (s *FileSessionStore) AddWebhook(apiKey, sessionID string, webhook WebhookData) error {
	filename := filepath.Join(s.getSessionDir(apiKey, sessionID), "webhooks.json")

	webhooks := &WebhookList{}
	if err := s.readJSON(filename, webhooks); err != nil {
		webhooks = &WebhookList{}
	}

	webhooks.Webhooks = append(webhooks.Webhooks, webhook)
	webhooks.Total = len(webhooks.Webhooks)

	return s.writeJSON(filename, webhooks)
}


func (s *FileSessionStore) GetWebhooks(apiKey, sessionID string) (*WebhookList, error) {
	filename := filepath.Join(s.getSessionDir(apiKey, sessionID), "webhooks.json")

	webhooks := &WebhookList{}
	if err := s.readJSON(filename, webhooks); err != nil {
		return &WebhookList{}, nil
	}

	return webhooks, nil
}


func (s *FileSessionStore) DeleteWebhook(apiKey, sessionID string, webhookID int64) error {
	webhooks, err := s.GetWebhooks(apiKey, sessionID)
	if err != nil {
		return err
	}

	
	filtered := []WebhookData{}
	for _, w := range webhooks.Webhooks {
		if w.ID != webhookID {
			filtered = append(filtered, w)
		}
	}

	webhooks.Webhooks = filtered
	webhooks.Total = len(filtered)

	filename := filepath.Join(s.getSessionDir(apiKey, sessionID), "webhooks.json")
	return s.writeJSON(filename, webhooks)
}


func (s *FileSessionStore) AddTemplate(apiKey, sessionID string, template TemplateData) error {
	filename := filepath.Join(s.getSessionDir(apiKey, sessionID), "templates.json")

	templates := &TemplateList{}
	if err := s.readJSON(filename, templates); err != nil {
		templates = &TemplateList{}
	}

	templates.Templates = append(templates.Templates, template)
	templates.Total = len(templates.Templates)

	return s.writeJSON(filename, templates)
}


func (s *FileSessionStore) GetTemplates(apiKey, sessionID string) (*TemplateList, error) {
	filename := filepath.Join(s.getSessionDir(apiKey, sessionID), "templates.json")

	templates := &TemplateList{}
	if err := s.readJSON(filename, templates); err != nil {
		return &TemplateList{}, nil
	}

	return templates, nil
}


func (s *FileSessionStore) UpdateTemplate(apiKey, sessionID string, templateID int64, updates TemplateData) error {
	templates, err := s.GetTemplates(apiKey, sessionID)
	if err != nil {
		return err
	}

	
	for i, t := range templates.Templates {
		if t.ID == templateID {
			templates.Templates[i] = updates
			templates.Templates[i].UpdatedAt = time.Now()
			break
		}
	}

	filename := filepath.Join(s.getSessionDir(apiKey, sessionID), "templates.json")
	return s.writeJSON(filename, templates)
}


func (s *FileSessionStore) DeleteTemplate(apiKey, sessionID string, templateID int64) error {
	templates, err := s.GetTemplates(apiKey, sessionID)
	if err != nil {
		return err
	}

	
	filtered := []TemplateData{}
	for _, t := range templates.Templates {
		if t.ID != templateID {
			filtered = append(filtered, t)
		}
	}

	templates.Templates = filtered
	templates.Total = len(filtered)

	filename := filepath.Join(s.getSessionDir(apiKey, sessionID), "templates.json")
	return s.writeJSON(filename, templates)
}


func (s *FileSessionStore) SessionExists(apiKey, sessionID string) bool {
	filename := filepath.Join(s.getSessionDir(apiKey, sessionID), "session.json")
	_, err := os.Stat(filename)
	return err == nil
}


func (s *FileSessionStore) GetSessionCount(apiKey string) (int, error) {
	dir := s.getAPIKeyDir(apiKey)

	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}

	count := 0
	for _, entry := range entries {
		if entry.IsDir() {
			count++
		}
	}

	return count, nil
}
