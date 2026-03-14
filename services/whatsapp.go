package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"zendgo/cache"
	"zendgo/models"
	"zendgo/utils/logger"

	_ "github.com/mattn/go-sqlite3"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waCompanionReg"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"
	"gorm.io/gorm"
)


type WhatsAppService struct {
	db         *gorm.DB
	cache      *cache.MemoryCache
	clients    map[string]*whatsmeow.Client
	mu         sync.RWMutex
	sessionDir string
	logger     waLog.Logger
}


type SessionData struct {
	SessionID   string
	PhoneNumber string
	APIKey      string
	Status      string
}


func NewWhatsAppService(db *gorm.DB, cache *cache.MemoryCache) *WhatsAppService {
	sessionDir := filepath.Join(os.TempDir(), "zendgo_sessions")
	os.MkdirAll(sessionDir, 0755)

	logger := waLog.Stdout("WhatsApp", "", true)

	return &WhatsAppService{
		db:         db,
		cache:      cache,
		clients:    make(map[string]*whatsmeow.Client),
		sessionDir: sessionDir,
		logger:     logger,
	}
}


func (s *WhatsAppService) CreateSession(apiKey, phoneNumber, sessionID string) (*models.Session, error) {
	
	phoneNumber = strings.TrimPrefix(phoneNumber, "+")
	phoneNumber = strings.ReplaceAll(phoneNumber, "(", "")
	phoneNumber = strings.ReplaceAll(phoneNumber, ")", "")
	phoneNumber = strings.ReplaceAll(phoneNumber, "-", "")
	phoneNumber = strings.ReplaceAll(phoneNumber, " ", "")

	if len(phoneNumber) < 10 {
		return nil, fmt.Errorf("invalid phone number format")
	}

	if sessionID == "" {
		sessionID = fmt.Sprintf("%s_%d", phoneNumber, time.Now().Unix())
	}

	session := &models.Session{
		APIKey:      apiKey,
		PhoneNumber: phoneNumber,
		SessionID:   sessionID,
		Status:      "pending",
	}

	result := s.db.Create(session)
	if result.Error != nil {
		return nil, result.Error
	}

	
	s.cache.Set(fmt.Sprintf("session:%s", sessionID), SessionData{
		SessionID:   sessionID,
		PhoneNumber: phoneNumber,
		APIKey:      apiKey,
		Status:      "pending",
	}, 30*time.Minute)

	return session, nil
}


func (s *WhatsAppService) GeneratePairingCode(sessionID string) (string, error) {
	session, err := s.GetSession(sessionID)
	if err != nil {
		return "", fmt.Errorf("session not found: %w", err)
	}

	if session.Status != "pending" {
		return "", fmt.Errorf("session is not in pending status")
	}

	
	if session.PairingCode != "" && time.Now().Before(session.PairingCodeExp) {
		return session.PairingCode, nil
	}

	
	client, err := s.createClient(session)
	if err != nil {
		return "", fmt.Errorf("failed to create client: %w", err)
	}

	
	if err := client.Connect(); err != nil {
		return "", fmt.Errorf("failed to connect client: %w", err)
	}

	
	s.mu.Lock()
	s.clients[sessionID] = client
	s.mu.Unlock()

	
	time.Sleep(2 * time.Second)

	
	pairingCode, err := client.PairPhone(context.Background(), session.PhoneNumber, true, whatsmeow.PairClientChrome, "Chrome (Linux)")
	if err != nil {
		return "", fmt.Errorf("failed to generate pairing code: %w", err)
	}

	
	expiration := time.Now().Add(15 * time.Minute)
	result := s.db.Model(&models.Session{}).Where("session_id = ?", sessionID).Updates(map[string]interface{}{
		"pairing_code":     pairingCode,
		"pairing_code_exp": expiration,
	})

	if result.Error != nil {
		return "", result.Error
	}

	
	s.cache.Set(fmt.Sprintf("session:%s", sessionID), SessionData{
		SessionID:   sessionID,
		PhoneNumber: session.PhoneNumber,
		APIKey:      session.APIKey,
		Status:      "pending_pairing",
	}, 15*time.Minute)

	return pairingCode, nil
}


func (s *WhatsAppService) createClient(session *models.Session) (*whatsmeow.Client, error) {
	
	dbPath := filepath.Join(s.sessionDir, fmt.Sprintf("%s.db", session.SessionID))
	container, err := sqlstore.New(context.Background(), "sqlite3", dbPath+"?_foreign_keys=on", s.logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create database container: %w", err)
	}

	
	deviceStore, err := container.GetFirstDevice(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get device store: %w", err)
	}

	
	logger := waLog.Stdout("Client", session.SessionID, true)

	
	client := whatsmeow.NewClient(deviceStore, logger)

	
	platformType := waCompanionReg.DeviceProps_CHROME
	store.DeviceProps.PlatformType = &platformType
	store.DeviceProps.Os = proto.String("Linux")

	
	client.AddEventHandler(s.createEventHandler(session))

	return client, nil
}


func (s *WhatsAppService) createEventHandler(session *models.Session) func(interface{}) {
	return func(evt interface{}) {
		switch v := evt.(type) {
		case *events.Connected:
			logger.Log.Info().Str("session_id", session.SessionID).Msg("Session connected")
			s.updateSessionStatus(session.SessionID, "paired")
			s.cache.Set(fmt.Sprintf("connected:%s", session.SessionID), true, 0)

		case *events.Disconnected:
			logger.Log.Warn().Str("session_id", session.SessionID).Msg("Session disconnected")
			s.updateSessionStatus(session.SessionID, "disconnected")
			s.cache.Delete(fmt.Sprintf("connected:%s", session.SessionID))

		case *events.LoggedOut:
			logger.Log.Warn().Str("session_id", session.SessionID).Msg("Session logged out")
			s.updateSessionStatus(session.SessionID, "disconnected")
			s.cache.Delete(fmt.Sprintf("connected:%s", session.SessionID))

		case *events.Message:
			s.handleMessage(session, v)

		case *events.Receipt:
			s.handleReceipt(session, v)
		}
	}
}


func (s *WhatsAppService) handleMessage(session *models.Session, evt *events.Message) {
	logger.Log.Debug().
		Str("session_id", session.SessionID).
		Str("from", evt.Info.SourceString()).
		Msg("Received message")
}


func (s *WhatsAppService) handleReceipt(session *models.Session, evt *events.Receipt) {
	if evt.Type == types.ReceiptTypeRead || evt.Type == types.ReceiptTypeReadSelf {
		
		s.db.Model(&models.MessageLog{}).Where("session_id = ? AND recipient = ?", session.SessionID, evt.Chat.String()).Updates(map[string]interface{}{
			"status": "read",
		})
	}
}


func (s *WhatsAppService) updateSessionStatus(sessionID, status string) {
	s.db.Model(&models.Session{}).Where("session_id = ?", sessionID).Updates(map[string]interface{}{
		"status":       status,
		"last_active_at": time.Now(),
	})
}


func (s *WhatsAppService) GetSession(sessionID string) (*models.Session, error) {
	var session models.Session
	result := s.db.Where("session_id = ?", sessionID).First(&session)
	if result.Error != nil {
		return nil, result.Error
	}
	return &session, nil
}


func (s *WhatsAppService) GetClient(sessionID string) (*whatsmeow.Client, error) {
	s.mu.RLock()
	client, exists := s.clients[sessionID]
	s.mu.RUnlock()

	if exists && client != nil {
		return client, nil
	}

	
	session, err := s.GetSession(sessionID)
	if err != nil {
		return nil, err
	}

	if session.Status != "paired" {
		return nil, fmt.Errorf("session is not paired")
	}

	
	client, err = s.createClient(session)
	if err != nil {
		return nil, err
	}

	
	err = client.Connect()
	if err != nil {
		return nil, fmt.Errorf("failed to connect client: %w", err)
	}

	
	s.mu.Lock()
	s.clients[sessionID] = client
	s.mu.Unlock()

	return client, nil
}


func (s *WhatsAppService) SendTextMessage(sessionID, recipient, message string) (string, error) {
	client, err := s.GetClient(sessionID)
	if err != nil {
		return "", err
	}

	
	if !strings.Contains(recipient, "@") {
		recipient = recipient + "@s.whatsapp.net"
	}
	
	jid, err := types.ParseJID(recipient)
	if err != nil {
		return "", fmt.Errorf("invalid recipient: %w", err)
	}

	
	fullMessage := fmt.Sprintf("%s\n\n\n\n└─ Powered by zendgo.web.id", message)

	
	resp, err := client.SendMessage(context.Background(), jid, &waE2E.Message{
		Conversation: proto.String(fullMessage),
	})
	if err != nil {
		return "", fmt.Errorf("failed to send message: %w", err)
	}

	return resp.ID, nil
}


func (s *WhatsAppService) SendImageMessage(sessionID, recipient, imageURL, caption string) (string, error) {
	client, err := s.GetClient(sessionID)
	if err != nil {
		return "", err
	}

	jid, err := types.ParseJID(recipient)
	if err != nil {
		return "", fmt.Errorf("invalid recipient: %w", err)
	}

	
	imgData, mimeType, err := s.downloadMedia(imageURL)
	if err != nil {
		return "", fmt.Errorf("failed to download image: %w", err)
	}

	
	uploaded, err := client.Upload(context.Background(), imgData, whatsmeow.MediaImage)
	if err != nil {
		return "", fmt.Errorf("failed to upload image: %w", err)
	}

	fullCaption := fmt.Sprintf("%s\n\n\n\n└─ Powered by zendgo.web.id", caption)

	resp, err := client.SendMessage(context.Background(), jid, &waE2E.Message{
		ImageMessage: &waE2E.ImageMessage{
			Caption:       proto.String(fullCaption),
			URL:           proto.String(uploaded.URL),
			DirectPath:    proto.String(uploaded.DirectPath),
			MediaKey:      uploaded.MediaKey,
			Mimetype:      proto.String(mimeType),
			FileEncSHA256: uploaded.FileEncSHA256,
			FileSHA256:    uploaded.FileSHA256,
			FileLength:    proto.Uint64(uint64(len(imgData))),
		},
	})
	if err != nil {
		return "", fmt.Errorf("failed to send image: %w", err)
	}

	return resp.ID, nil
}


func (s *WhatsAppService) SendVideoMessage(sessionID, recipient, videoURL, caption string) (string, error) {
	client, err := s.GetClient(sessionID)
	if err != nil {
		return "", err
	}

	jid, err := types.ParseJID(recipient)
	if err != nil {
		return "", fmt.Errorf("invalid recipient: %w", err)
	}

	videoData, mimeType, err := s.downloadMedia(videoURL)
	if err != nil {
		return "", fmt.Errorf("failed to download video: %w", err)
	}

	uploaded, err := client.Upload(context.Background(), videoData, whatsmeow.MediaVideo)
	if err != nil {
		return "", fmt.Errorf("failed to upload video: %w", err)
	}

	fullCaption := fmt.Sprintf("%s\n\n\n\n└─ Powered by zendgo.web.id", caption)

	resp, err := client.SendMessage(context.Background(), jid, &waE2E.Message{
		VideoMessage: &waE2E.VideoMessage{
			Caption:       proto.String(fullCaption),
			URL:           proto.String(uploaded.URL),
			DirectPath:    proto.String(uploaded.DirectPath),
			MediaKey:      uploaded.MediaKey,
			Mimetype:      proto.String(mimeType),
			FileEncSHA256: uploaded.FileEncSHA256,
			FileSHA256:    uploaded.FileSHA256,
			FileLength:    proto.Uint64(uint64(len(videoData))),
		},
	})
	if err != nil {
		return "", fmt.Errorf("failed to send video: %w", err)
	}

	return resp.ID, nil
}


func (s *WhatsAppService) SendDocumentMessage(sessionID, recipient, docURL, caption, fileName string) (string, error) {
	client, err := s.GetClient(sessionID)
	if err != nil {
		return "", err
	}

	jid, err := types.ParseJID(recipient)
	if err != nil {
		return "", fmt.Errorf("invalid recipient: %w", err)
	}

	docData, mimeType, err := s.downloadMedia(docURL)
	if err != nil {
		return "", fmt.Errorf("failed to download document: %w", err)
	}

	uploaded, err := client.Upload(context.Background(), docData, whatsmeow.MediaDocument)
	if err != nil {
		return "", fmt.Errorf("failed to upload document: %w", err)
	}

	fullCaption := fmt.Sprintf("%s\n\n\n\n└─ Powered by zendgo.web.id", caption)

	resp, err := client.SendMessage(context.Background(), jid, &waE2E.Message{
		DocumentMessage: &waE2E.DocumentMessage{
			Caption:       proto.String(fullCaption),
			URL:           proto.String(uploaded.URL),
			DirectPath:    proto.String(uploaded.DirectPath),
			MediaKey:      uploaded.MediaKey,
			Mimetype:      proto.String(mimeType),
			FileEncSHA256: uploaded.FileEncSHA256,
			FileSHA256:    uploaded.FileSHA256,
			FileLength:    proto.Uint64(uint64(len(docData))),
			FileName:      proto.String(fileName),
		},
	})
	if err != nil {
		return "", fmt.Errorf("failed to send document: %w", err)
	}

	return resp.ID, nil
}


func (s *WhatsAppService) SendAudioMessage(sessionID, recipient, audioURL, caption string) (string, error) {
	client, err := s.GetClient(sessionID)
	if err != nil {
		return "", err
	}

	jid, err := types.ParseJID(recipient)
	if err != nil {
		return "", fmt.Errorf("invalid recipient: %w", err)
	}

	audioData, mimeType, err := s.downloadMedia(audioURL)
	if err != nil {
		return "", fmt.Errorf("failed to download audio: %w", err)
	}

	uploaded, err := client.Upload(context.Background(), audioData, whatsmeow.MediaAudio)
	if err != nil {
		return "", fmt.Errorf("failed to upload audio: %w", err)
	}

	resp, err := client.SendMessage(context.Background(), jid, &waE2E.Message{
		AudioMessage: &waE2E.AudioMessage{
			URL:           proto.String(uploaded.URL),
			DirectPath:    proto.String(uploaded.DirectPath),
			MediaKey:      uploaded.MediaKey,
			Mimetype:      proto.String(mimeType),
			FileEncSHA256: uploaded.FileEncSHA256,
			FileSHA256:    uploaded.FileSHA256,
			FileLength:    proto.Uint64(uint64(len(audioData))),
		},
	})
	if err != nil {
		return "", fmt.Errorf("failed to send audio: %w", err)
	}

	return resp.ID, nil
}


func (s *WhatsAppService) SendLocationMessage(sessionID, recipient string, latitude, longitude float64, name, address string) (string, error) {
	client, err := s.GetClient(sessionID)
	if err != nil {
		return "", err
	}

	jid, err := types.ParseJID(recipient)
	if err != nil {
		return "", fmt.Errorf("invalid recipient: %w", err)
	}

	resp, err := client.SendMessage(context.Background(), jid, &waE2E.Message{
		LocationMessage: &waE2E.LocationMessage{
			DegreesLatitude:  proto.Float64(latitude),
			DegreesLongitude: proto.Float64(longitude),
			Name:             proto.String(name),
			Address:          proto.String(address),
		},
	})
	if err != nil {
		return "", fmt.Errorf("failed to send location: %w", err)
	}

	return resp.ID, nil
}


func (s *WhatsAppService) SendContactMessage(sessionID, recipient, displayName, vcard string) (string, error) {
	client, err := s.GetClient(sessionID)
	if err != nil {
		return "", err
	}

	jid, err := types.ParseJID(recipient)
	if err != nil {
		return "", fmt.Errorf("invalid recipient: %w", err)
	}

	resp, err := client.SendMessage(context.Background(), jid, &waE2E.Message{
		ContactMessage: &waE2E.ContactMessage{
			DisplayName: proto.String(displayName),
			Vcard:       proto.String(vcard),
		},
	})
	if err != nil {
		return "", fmt.Errorf("failed to send contact: %w", err)
	}

	return resp.ID, nil
}


func (s *WhatsAppService) downloadMedia(url string) ([]byte, string, error) {
	
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	
	resp, err := client.Get(url)
	if err != nil {
		return nil, "", fmt.Errorf("failed to download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", fmt.Errorf("failed to read response: %w", err)
	}

	
	mimeType := resp.Header.Get("Content-Type")
	if mimeType == "" {
		
		if strings.HasSuffix(url, ".jpg") || strings.HasSuffix(url, ".jpeg") {
			mimeType = "image/jpeg"
		} else if strings.HasSuffix(url, ".png") {
			mimeType = "image/png"
		} else if strings.HasSuffix(url, ".mp4") {
			mimeType = "video/mp4"
		} else if strings.HasSuffix(url, ".mp3") {
			mimeType = "audio/mpeg"
		} else if strings.HasSuffix(url, ".pdf") {
			mimeType = "application/pdf"
		} else {
			mimeType = "application/octet-stream"
		}
	}

	return data, mimeType, nil
}


func (s *WhatsAppService) DisconnectSession(sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	client, exists := s.clients[sessionID]
	if exists && client != nil {
		client.Disconnect()
		delete(s.clients, sessionID)
	}

	s.updateSessionStatus(sessionID, "disconnected")
	return nil
}


func (s *WhatsAppService) DeleteSession(sessionID string) error {
	s.DisconnectSession(sessionID)
	
	result := s.db.Where("session_id = ?", sessionID).Delete(&models.Session{})
	return result.Error
}


func (s *WhatsAppService) GetSessionStatus(sessionID string) (bool, error) {
	_, exists := s.cache.Get(fmt.Sprintf("connected:%s", sessionID))
	return exists, nil
}



func (s *WhatsAppService) SendCTAButtonMessage(sessionID, recipient, message, footer, title string, buttons []interface{}) (string, error) {
	client, err := s.GetClient(sessionID)
	if err != nil {
		return "", err
	}

	
	jid, err := types.ParseJID(recipient)
	if err != nil {
		return "", fmt.Errorf("invalid recipient: %w", err)
	}

	
	
	fullMessage := fmt.Sprintf("*%s*\n\n%s\n\n\n> Powered by zendgo.web.id", title, message)
	
	
	buttonTexts := make([]string, 0, len(buttons))
	for _, btn := range buttons {
		if btnMap, ok := btn.(map[string]interface{}); ok {
			if text, ok := btnMap["text"].(string); ok {
				buttonTexts = append(buttonTexts, text)
			}
		}
	}
	
	if len(buttonTexts) > 0 {
		fullMessage += fmt.Sprintf("\n\n[%s]", strings.Join(buttonTexts, " | "))
	}

	resp, err := client.SendMessage(context.Background(), jid, &waE2E.Message{
		Conversation: proto.String(fullMessage),
	})
	if err != nil {
		return "", fmt.Errorf("failed to send button message: %w", err)
	}

	return resp.ID, nil
}



func (s *WhatsAppService) SendListMessage(sessionID, recipient, title, footer, buttonText string, sections []interface{}) (string, error) {
	client, err := s.GetClient(sessionID)
	if err != nil {
		return "", err
	}

	jid, err := types.ParseJID(recipient)
	if err != nil {
		return "", fmt.Errorf("invalid recipient: %w", err)
	}

	
	fullMessage := fmt.Sprintf("*%s*\n\n", title)
	
	
	for _, sec := range sections {
		if secMap, ok := sec.(map[string]interface{}); ok {
			if secTitle, ok := secMap["title"].(string); ok {
				fullMessage += fmt.Sprintf("\n*%s*\n", secTitle)
			}
			
			if rows, ok := secMap["rows"].([]interface{}); ok {
				for j, row := range rows {
					if rowMap, ok := row.(map[string]interface{}); ok {
						rowTitle := ""
						rowDesc := ""
						if t, ok := rowMap["title"].(string); ok {
							rowTitle = t
						}
						if d, ok := rowMap["description"].(string); ok {
							rowDesc = d
						}
						fullMessage += fmt.Sprintf("%d.%s", j+1, rowTitle)
						if rowDesc != "" {
							fullMessage += fmt.Sprintf(" - %s", rowDesc)
						}
						fullMessage += "\n"
					}
				}
			}
		}
	}
	
	fullMessage += fmt.Sprintf("\n\n%s\n\n\n> Powered by zendgo.web.id", footer)

	resp, err := client.SendMessage(context.Background(), jid, &waE2E.Message{
		Conversation: proto.String(fullMessage),
	})
	if err != nil {
		return "", fmt.Errorf("failed to send list message: %w", err)
	}

	return resp.ID, nil
}


func (s *WhatsAppService) DisconnectAll() {
	s.mu.Lock()
	defer s.mu.Unlock()

	for sessionID, client := range s.clients {
		if client != nil {
			client.Disconnect()
			logger.Log.Info().Str("session_id", sessionID).Msg("WhatsApp client disconnected")
		}
		delete(s.clients, sessionID)
	}
}


func (s *WhatsAppService) ProcessMessage(queue *models.MessageQueue) error {
	
	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(queue.Payload), &payload); err != nil {
		return err
	}

	
	var messageID string
	var err error

	switch queue.MessageType {
	case "text":
		message, _ := payload["message"].(string)
		messageID, err = s.SendTextMessage(queue.SessionID, queue.Recipient, message)
	case "image":
		imageURL, _ := payload["image_url"].(string)
		caption, _ := payload["caption"].(string)
		messageID, err = s.SendImageMessage(queue.SessionID, queue.Recipient, imageURL, caption)
	case "video":
		videoURL, _ := payload["video_url"].(string)
		caption, _ := payload["caption"].(string)
		messageID, err = s.SendVideoMessage(queue.SessionID, queue.Recipient, videoURL, caption)
	case "document":
		docURL, _ := payload["document_url"].(string)
		caption, _ := payload["caption"].(string)
		fileName, _ := payload["file_name"].(string)
		messageID, err = s.SendDocumentMessage(queue.SessionID, queue.Recipient, docURL, caption, fileName)
	case "audio":
		audioURL, _ := payload["audio_url"].(string)
		caption, _ := payload["caption"].(string)
		messageID, err = s.SendAudioMessage(queue.SessionID, queue.Recipient, audioURL, caption)
	case "location":
		latitude, _ := payload["latitude"].(float64)
		longitude, _ := payload["longitude"].(float64)
		name, _ := payload["name"].(string)
		address, _ := payload["address"].(string)
		messageID, err = s.SendLocationMessage(queue.SessionID, queue.Recipient, latitude, longitude, name, address)
	case "contact":
		displayName, _ := payload["display_name"].(string)
		vcard, _ := payload["vcard"].(string)
		messageID, err = s.SendContactMessage(queue.SessionID, queue.Recipient, displayName, vcard)
	default:
		return fmt.Errorf("unsupported message type: %s", queue.MessageType)
	}

	if err != nil {
		return err
	}

	
	if messageID != "" {
		s.db.Model(&models.MessageQueue{}).Where("id = ?", queue.ID).Update("message_id", messageID)
	}

	return nil
}
