package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

type FileSessionStore struct {
	baseDir     string
	mu          sync.RWMutex
	writeBuffer map[string][]interface{}
	bufferMu    sync.Mutex
}

// ... All Data Structs ...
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
	APIKey      string     `json:"api_key,omitempty"`
	SessionID   string     `json:"session_id,omitempty"`
	Recipient   string     `json:"recipient"`
	MessageType string     `json:"message_type"`
	Content     string     `json:"content"`
	MessageID   string     `json:"message_id"`
	Status      string     `json:"status"`
	Error       string     `json:"error,omitempty"`
	Footer      string     `json:"footer,omitempty"`
	Metadata    string     `json:"metadata,omitempty"`
	RetryCount  int        `json:"retry_count"`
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

	store := &FileSessionStore{
		baseDir:     baseDir,
		writeBuffer: make(map[string][]interface{}),
	}
	
	// Start background flusher for JSONL writes
	go store.backgroundFlusher()

	return store, nil
}

func (s *FileSessionStore) backgroundFlusher() {
	ticker := time.NewTicker(2 * time.Second)
	for range ticker.C {
		s.flushBuffer()
	}
}

func (s *FileSessionStore) flushBuffer() {
	s.bufferMu.Lock()
	if len(s.writeBuffer) == 0 {
		s.bufferMu.Unlock()
		return
	}
	// Swap buffer fast
	currentBuffer := s.writeBuffer
	s.writeBuffer = make(map[string][]interface{})
	s.bufferMu.Unlock()

	for filename, dataList := range currentBuffer {
		s.writeBatchToFile(filename, dataList)
	}
}

func (s *FileSessionStore) writeBatchToFile(filename string, dataList []interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()

	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return
	}

	file, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	for _, data := range dataList {
		_ = encoder.Encode(data)
	}
}

func (s *FileSessionStore) getAPIKeyDir(apiKey string) string {
	return filepath.Join(s.baseDir, apiKey)
}

func (s *FileSessionStore) getSessionDir(apiKey, sessionID string) string {
	return filepath.Join(s.getAPIKeyDir(apiKey), sessionID)
}

func (s *FileSessionStore) getSessionFile(apiKey, sessionID string) string {
	return filepath.Join(s.getSessionDir(apiKey, sessionID), "session.json")
}

// writeJSON and readJSON are for small configuration files (Session, Webhooks, Templates)
// which are updated infrequently and are small enough to be loaded fully into memory.
func (s *FileSessionStore) writeJSON(filename string, data interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	dir := filepath.Dir(filename)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

func (s *FileSessionStore) readJSON(filename string, v interface{}) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	return json.NewDecoder(file).Decode(v)
}

// appendJSONL pushes data to the memory buffer, returning instantly
func (s *FileSessionStore) appendJSONL(filename string, data interface{}) error {
	s.bufferMu.Lock()
	s.writeBuffer[filename] = append(s.writeBuffer[filename], data)
	s.bufferMu.Unlock()
	return nil
}


func (s *FileSessionStore) CreateSession(apiKey, sessionID, phoneNumber string) (*SessionData, error) {
	session := &SessionData{
		SessionID:   sessionID,
		APIKey:      apiKey,
		PhoneNumber: phoneNumber,
		Status:      "pending",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		IsConnected: false,
	}

	filename := s.getSessionFile(apiKey, sessionID)
	err := s.writeJSON(filename, session)
	return session, err
}

func (s *FileSessionStore) GetSession(apiKey, sessionID string) (*SessionData, error) {
	filename := s.getSessionFile(apiKey, sessionID)
	var session SessionData
	err := s.readJSON(filename, &session)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("session not found")
		}
		return nil, err
	}
	return &session, nil
}

func (s *FileSessionStore) UpdateSession(apiKey, sessionID string, updates map[string]interface{}) (*SessionData, error) {
	session, err := s.GetSession(apiKey, sessionID)
	if err != nil {
		return nil, err
	}

	for k, v := range updates {
		switch k {
		case "status":
			session.Status = v.(string)
		case "pairing_code":
			session.PairingCode = v.(string)
		case "pairing_code_exp":
			exp := v.(time.Time)
			session.PairingCodeExp = &exp
		case "is_connected":
			session.IsConnected = v.(bool)
		case "last_active_at":
			t := v.(time.Time)
			session.LastActiveAt = &t
		case "device_name":
			session.DeviceName = v.(string)
		case "platform_type":
			session.PlatformType = v.(string)
		}
	}
	session.UpdatedAt = time.Now()

	err = s.writeJSON(s.getSessionFile(apiKey, sessionID), session)
	return session, err
}

func (s *FileSessionStore) SessionExists(apiKey, sessionID string) bool {
	_, err := os.Stat(s.getSessionFile(apiKey, sessionID))
	return err == nil
}

func (s *FileSessionStore) DeleteSession(apiKey, sessionID string) error {
	dir := s.getSessionDir(apiKey, sessionID)
	return os.RemoveAll(dir)
}

func (s *FileSessionStore) ListSessions(apiKey string) ([]SessionData, error) {
	dir := s.getAPIKeyDir(apiKey)
	var sessions []SessionData

	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return sessions, nil
		}
		return nil, err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			sessionID := entry.Name()
			session, err := s.GetSession(apiKey, sessionID)
			if err == nil {
				sessions = append(sessions, *session)
			}
		}
	}

	return sessions, nil
}


// JSONL LOGGING OPERATIONS (High Performance)

func (s *FileSessionStore) AddMessage(apiKey, sessionID string, message MessageData) error {
	// CHANGED: Use JSONL extension for messages
	filename := filepath.Join(s.getSessionDir(apiKey, sessionID), "messages.jsonl")

	if message.ID == 0 {
		message.ID = time.Now().UnixNano()
	}
	message.APIKey = apiKey
	message.SessionID = sessionID

	return s.appendJSONL(filename, message)
}

func (s *FileSessionStore) GetMessages(apiKey, sessionID string, limit, offset int) (*MessageHistory, error) {
	// Flush buffer before reading to ensure we get latest messages
	s.flushBuffer()
	
	filename := filepath.Join(s.getSessionDir(apiKey, sessionID), "messages.jsonl")

	s.mu.RLock()
	file, err := os.Open(filename)
	if err != nil {
		s.mu.RUnlock()
		if os.IsNotExist(err) {
			return &MessageHistory{Messages: []MessageData{}, Total: 0}, nil
		}
		return nil, err
	}
	
	var messages []MessageData
	decoder := json.NewDecoder(file)
	for decoder.More() {
		var msg MessageData
		if err := decoder.Decode(&msg); err == nil {
			messages = append(messages, msg)
		}
	}
	file.Close()
	s.mu.RUnlock()

	// Reverse to show newest first
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	total := len(messages)
	start := offset
	end := start + limit

	if start > total {
		return &MessageHistory{Messages: []MessageData{}, Total: total}, nil
	}
	if end > total {
		end = total
	}

	return &MessageHistory{
		Messages: messages[start:end],
		Total:    total,
	}, nil
}

func (s *FileSessionStore) GetAllMessages(apiKey string, limit, offset int) (*MessageHistory, error) {
	s.flushBuffer()
	
	sessions, err := s.ListSessions(apiKey)
	if err != nil {
		return nil, err
	}

	var allMessages []MessageData

	for _, session := range sessions {
		filename := filepath.Join(s.getSessionDir(apiKey, session.SessionID), "messages.jsonl")
		s.mu.RLock()
		file, err := os.Open(filename)
		if err == nil {
			decoder := json.NewDecoder(file)
			for decoder.More() {
				var msg MessageData
				if err := decoder.Decode(&msg); err == nil {
					allMessages = append(allMessages, msg)
				}
			}
			file.Close()
		}
		s.mu.RUnlock()
	}

	sort.SliceStable(allMessages, func(i, j int) bool {
		return allMessages[i].CreatedAt.After(allMessages[j].CreatedAt)
	})

	total := len(allMessages)
	start := offset
	end := start + limit

	if start > total {
		return &MessageHistory{Messages: []MessageData{}, Total: total}, nil
	}
	if end > total {
		end = total
	}

	return &MessageHistory{
		Messages: allMessages[start:end],
		Total:    total,
	}, nil
}

func (s *FileSessionStore) GetMessageByID(apiKey, messageID string) (*MessageData, error) {
	s.flushBuffer()
	
	sessions, err := s.ListSessions(apiKey)
	if err != nil {
		return nil, err
	}

	for _, session := range sessions {
		filename := filepath.Join(s.getSessionDir(apiKey, session.SessionID), "messages.jsonl")
		s.mu.RLock()
		file, err := os.Open(filename)
		if err == nil {
			decoder := json.NewDecoder(file)
			for decoder.More() {
				var msg MessageData
				if err := decoder.Decode(&msg); err == nil {
					if msg.MessageID == messageID {
						file.Close()
						s.mu.RUnlock()
						return &msg, nil
					}
				}
			}
			file.Close()
		}
		s.mu.RUnlock()
	}

	return nil, fmt.Errorf("message not found")
}

// WEBHOOKS AND TEMPLATES (Still using standard JSON as they are small and frequently updated)

func (s *FileSessionStore) AddWebhook(apiKey, sessionID string, webhook WebhookData) error {
	filename := filepath.Join(s.getSessionDir(apiKey, sessionID), "webhooks.json")
	webhooks := &WebhookList{}
	_ = s.readJSON(filename, webhooks)
	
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

func (s *FileSessionStore) AddTemplate(apiKey, sessionID string, template TemplateData) error {
	filename := filepath.Join(s.getSessionDir(apiKey, sessionID), "templates.json")
	templates := &TemplateList{}
	_ = s.readJSON(filename, templates)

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

func (s *FileSessionStore) UpdateTemplate(apiKey, sessionID string, templateID int64, update TemplateData) error {
	filename := filepath.Join(s.getSessionDir(apiKey, sessionID), "templates.json")
	templates := &TemplateList{}
	if err := s.readJSON(filename, templates); err != nil {
		return fmt.Errorf("templates not found")
	}

	for i, t := range templates.Templates {
		if t.ID == templateID {
			update.ID = templateID
			update.CreatedAt = t.CreatedAt
			update.UpdatedAt = time.Now()
			templates.Templates[i] = update
			return s.writeJSON(filename, templates)
		}
	}
	return fmt.Errorf("template not found")
}

func (s *FileSessionStore) DeleteTemplate(apiKey, sessionID string, templateID int64) error {
	filename := filepath.Join(s.getSessionDir(apiKey, sessionID), "templates.json")
	templates := &TemplateList{}
	if err := s.readJSON(filename, templates); err != nil {
		return fmt.Errorf("templates not found")
	}

	var newTemplates []TemplateData
	for _, t := range templates.Templates {
		if t.ID != templateID {
			newTemplates = append(newTemplates, t)
		}
	}
	templates.Templates = newTemplates
	templates.Total = len(newTemplates)
	return s.writeJSON(filename, templates)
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

type WebhookEventData struct {
	ID        int64      `json:"id"`
	WebhookID int64      `json:"webhook_id"`
	EventType string     `json:"event_type"`
	Payload   string     `json:"payload"`
	Status    string     `json:"status"`
	Attempts  int        `json:"attempts"`
	LastError string     `json:"last_error,omitempty"`
	SentAt    *time.Time `json:"sent_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

type WebhookEventList struct {
	Events []WebhookEventData `json:"events"`
	Total  int                `json:"total"`
}

func (s *FileSessionStore) AddWebhookEvent(apiKey, sessionID string, event WebhookEventData) error {
	filename := filepath.Join(s.getSessionDir(apiKey, sessionID), "webhook_events.jsonl")

	if event.ID == 0 {
		event.ID = time.Now().UnixNano()
	}

	return s.appendJSONL(filename, event)
}

func (s *FileSessionStore) GetWebhookEvents(apiKey, sessionID string, limit, offset int) (*WebhookEventList, error) {
	s.flushBuffer()
	filename := filepath.Join(s.getSessionDir(apiKey, sessionID), "webhook_events.jsonl")

	s.mu.RLock()
	file, err := os.Open(filename)
	if err != nil {
		s.mu.RUnlock()
		if os.IsNotExist(err) {
			return &WebhookEventList{Events: []WebhookEventData{}, Total: 0}, nil
		}
		return nil, err
	}

	var events []WebhookEventData
	decoder := json.NewDecoder(file)
	for decoder.More() {
		var evt WebhookEventData
		if err := decoder.Decode(&evt); err == nil {
			events = append(events, evt)
		}
	}
	file.Close()
	s.mu.RUnlock()

	for i, j := 0, len(events)-1; i < j; i, j = i+1, j-1 {
		events[i], events[j] = events[j], events[i]
	}

	total := len(events)
	start := offset
	end := start + limit

	if start > total {
		return &WebhookEventList{Events: []WebhookEventData{}, Total: total}, nil
	}
	if end > total {
		end = total
	}

	return &WebhookEventList{
		Events: events[start:end],
		Total:  total,
	}, nil
}

func (s *FileSessionStore) DeleteWebhook(apiKey, sessionID string, webhookID int64) error {
	filename := filepath.Join(s.getSessionDir(apiKey, sessionID), "webhooks.json")
	webhooks := &WebhookList{}
	if err := s.readJSON(filename, webhooks); err != nil {
		return fmt.Errorf("webhooks not found")
	}

	var newWebhooks []WebhookData
	for _, w := range webhooks.Webhooks {
		if w.ID != webhookID {
			newWebhooks = append(newWebhooks, w)
		}
	}
	webhooks.Webhooks = newWebhooks
	webhooks.Total = len(newWebhooks)
	return s.writeJSON(filename, webhooks)
}
