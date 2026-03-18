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
	"zendgo/storage"
	"zendgo/utils/logger"

	_ "github.com/mattn/go-sqlite3"
	"go.mau.fi/whatsmeow"
	waBinary "go.mau.fi/whatsmeow/binary"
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
	db           *gorm.DB
	cache        *cache.MemoryCache
	fileStore    *storage.FileSessionStore
	clients      map[string]*whatsmeow.Client
	sessionLocks sync.Map
	mu           sync.RWMutex
	sessionDir   string
	logger       waLog.Logger
}


type SessionData struct {
	SessionID   string
	PhoneNumber string
	APIKey      string
	Status      string
}

// Get button type 
func getMessageTypeFromMessage(msg *waE2E.Message) string {
	switch {
	case msg.ViewOnceMessage != nil:
		return getMessageTypeFromMessage(msg.ViewOnceMessage.Message)
	case msg.ViewOnceMessageV2 != nil:
		return getMessageTypeFromMessage(msg.ViewOnceMessageV2.Message)
	case msg.EphemeralMessage != nil:
		return getMessageTypeFromMessage(msg.EphemeralMessage.Message)
	case msg.EventMessage != nil:
	    return "event"
	case msg.ButtonsMessage != nil:
		return "buttons"
	case msg.ListMessage != nil:
		return "list"	
	case msg.InteractiveMessage != nil:
		return "interactive"
	default:
		return ""
	}
}

func UnwrapMessage(msg *waE2E.Message) *waE2E.Message {
	if msg == nil {
		return nil
	}
	if msg.ViewOnceMessage != nil && msg.ViewOnceMessage.Message != nil {
		return UnwrapMessage(msg.ViewOnceMessage.Message)
	}
	if msg.ViewOnceMessageV2 != nil && msg.ViewOnceMessageV2.Message != nil {
		return UnwrapMessage(msg.ViewOnceMessageV2.Message)
	}
	if msg.EphemeralMessage != nil && msg.EphemeralMessage.Message != nil {
		return UnwrapMessage(msg.EphemeralMessage.Message)
	}
	if msg.DocumentWithCaptionMessage != nil && msg.DocumentWithCaptionMessage.Message != nil {
		return UnwrapMessage(msg.DocumentWithCaptionMessage.Message)
	}
	if msg.DeviceSentMessage != nil && msg.DeviceSentMessage.Message != nil {
		return UnwrapMessage(msg.DeviceSentMessage.Message)
	}
	return msg
}

// GenerateWABinary for create button
func GenerateWABinary(to types.JID, msg *waE2E.Message) []waBinary.Node {
	nodes := make([]waBinary.Node, 0)
	msg = UnwrapMessage(msg)

	switch getMessageTypeFromMessage(msg) {
	case "interactive":
		im := msg.InteractiveMessage
		if im != nil {
			if nfWrap, ok := im.InteractiveMessage.(*waE2E.InteractiveMessage_NativeFlowMessage_); ok {
				nf := nfWrap.NativeFlowMessage
				if nf != nil && len(nf.Buttons) > 0 {
					// Use baseline version 1 for maximum OS intent compatibility
					v := "1"
					name := "mixed"

					// If only one button, use specific name for better intent mapping
					if len(nf.Buttons) == 1 && nf.Buttons[0].Name != nil && *nf.Buttons[0].Name == "cta_url" {
						name = *nf.Buttons[0].Name
					} else {
						v = "9"
						name = "mixed"
					}

					bizNode := waBinary.Node{
						Tag:   "biz",
						Attrs: waBinary.Attrs{},
						Content: []waBinary.Node{
							{
								Tag:   "interactive",
								Attrs: waBinary.Attrs{"type": "native_flow", "v": "1"},
								Content: []waBinary.Node{
									{
										Tag:   "native_flow",
										Attrs: waBinary.Attrs{"v": v, "name": name},
									},
								},
							},
						},
					}
					nodes = append(nodes, bizNode)
				}
			}
		}

	case "list":
		bizNode := waBinary.Node{
			Tag:   "biz",
			Attrs: waBinary.Attrs{},
			Content: []waBinary.Node{
				{
					Tag:   "list",
					Attrs: waBinary.Attrs{"v": "2", "type": "product_list"},
				},
			},
		}
		nodes = append(nodes, bizNode)

	case "buttons":
		bizNode := waBinary.Node{
			Tag:   "biz",
			Attrs: nil,
			Content: []waBinary.Node{
				{
					Tag:   "interactive",
					Attrs: waBinary.Attrs{"type": "native_flow", "v": "1"},
					Content: []waBinary.Node{
						{
							Tag:   "native_flow",
							Attrs: waBinary.Attrs{"v": "9", "name": "mixed"},
						},
					},
				},
			},
		}
		nodes = append(nodes, bizNode)

	}

	return nodes
}

func NewWhatsAppService(db *gorm.DB, cache *cache.MemoryCache, fileStore *storage.FileSessionStore, sessionDir string) *WhatsAppService {
	// If sessionDir is empty, default to temp
	if sessionDir == "" {
		sessionDir = filepath.Join(os.TempDir(), "zendgo_sessions")
	}
	os.MkdirAll(sessionDir, 0755)

	logger := waLog.Stdout("WhatsApp", "", true)

	return &WhatsAppService{
		db:         db,
		cache:      cache,
		fileStore:  fileStore,
		clients:    make(map[string]*whatsmeow.Client),
		sessionDir: sessionDir,
		logger:     logger,
	}
}


func (s *WhatsAppService) CreateSession(apiKey, phoneNumber, sessionID string) (*models.Session, error) {
	if phoneNumber != "" {
		phoneNumber = strings.TrimPrefix(phoneNumber, "+")
		phoneNumber = strings.ReplaceAll(phoneNumber, "(", "")
		phoneNumber = strings.ReplaceAll(phoneNumber, ")", "")
		phoneNumber = strings.ReplaceAll(phoneNumber, "-", "")
		phoneNumber = strings.ReplaceAll(phoneNumber, " ", "")

		if len(phoneNumber) < 10 {
			return nil, fmt.Errorf("invalid phone number format")
		}
	}

	if sessionID == "" {
		if phoneNumber != "" {
			sessionID = fmt.Sprintf("%s_%d", phoneNumber, time.Now().Unix())
		} else {
			sessionID = fmt.Sprintf("session_%d", time.Now().Unix())
		}
	}

	session := &models.Session{
		APIKey:      apiKey,
		PhoneNumber: phoneNumber,
		SessionID:   sessionID,
		// Status is managed locally now
	}

	result := s.db.Create(session)
	if result.Error != nil {
		return nil, result.Error
	}

	// Create local session data
	if s.fileStore != nil {
		_, err := s.fileStore.CreateSession(apiKey, sessionID, phoneNumber)
		if err != nil {
			logger.Log.Error().Err(err).Msg("Failed to create local session data")
		}
	}

	
	s.cache.Set(fmt.Sprintf("session:%s", sessionID), SessionData{
		SessionID:   sessionID,
		PhoneNumber: phoneNumber,
		APIKey:      apiKey,
		Status:      "pending",
	}, 30*time.Minute)

	return session, nil
}

func (s *WhatsAppService) handleQRUpdates(sessionID string, apiKey string, qrChan <-chan whatsmeow.QRChannelItem) {
	for evt := range qrChan {
		if evt.Event == "code" {
			s.cache.Set(fmt.Sprintf("qr:%s", sessionID), evt.Code, 40*time.Second)
		} else {
			// "success", "timeout", etc.
			s.cache.Delete(fmt.Sprintf("qr:%s", sessionID))
			
			if evt.Event == "timeout" {
				if s.fileStore != nil {
					s.fileStore.UpdateSession(apiKey, sessionID, map[string]interface{}{
						"status": "disconnected",
					})
				}
				s.cache.Set(fmt.Sprintf("session:%s", sessionID), SessionData{
					SessionID:   sessionID,
					APIKey:      apiKey,
					Status:      "disconnected",
				}, 15*time.Minute)
			}
			break
		}
	}
}

func (s *WhatsAppService) GeneratePairingQR(sessionID string) (string, error) {
	session, err := s.GetSession(sessionID)
	if err != nil {
		return "", fmt.Errorf("session not found: %w", err)
	}

	if cachedQR, found := s.cache.Get(fmt.Sprintf("qr:%s", sessionID)); found {
		return cachedQR.(string), nil
	}

	// Check local status
	var localStatus string

	if s.fileStore != nil {
		localData, err := s.fileStore.GetSession(session.APIKey, sessionID)
		if err == nil && localData != nil {
			localStatus = localData.Status
		}
	} else {
		// Fallback for cache if fileStore is not available
		if cached, found := s.cache.Get(fmt.Sprintf("session:%s", sessionID)); found {
			localStatus = cached.(SessionData).Status
		}
	}

	if localStatus != "pending" && localStatus != "disconnected" && localStatus != "pending_pairing_qr" {
		return "", fmt.Errorf("session is not in pending status (current: %s)", localStatus)
	}

	s.mu.RLock()
	client, exists := s.clients[sessionID]
	s.mu.RUnlock()

	if exists {
		if client.IsConnected() && !client.IsLoggedIn() {
			return "", fmt.Errorf("client already connecting, please wait or try again later")
		}
	}

	if !exists {
		client, err = s.createClient(session)
		if err != nil {
			return "", fmt.Errorf("failed to create client: %w", err)
		}
		s.mu.Lock()
		s.clients[sessionID] = client
		s.mu.Unlock()
	}

	if client.Store.ID != nil {
		return "", fmt.Errorf("session already paired")
	}

	qrChan, err := client.GetQRChannel(context.Background())
	if err != nil {
		return "", fmt.Errorf("failed to get QR channel: %w", err)
	}

	if err := client.Connect(); err != nil {
		return "", fmt.Errorf("failed to connect client: %w", err)
	}

	// Wait for the first code
	select {
	case evt := <-qrChan:
		if evt.Event == "code" {
			// Update local store only
			if s.fileStore != nil {
				s.fileStore.UpdateSession(session.APIKey, sessionID, map[string]interface{}{
					"status": "pending_pairing_qr",
				})
			}

			s.cache.Set(fmt.Sprintf("session:%s", sessionID), SessionData{
				SessionID:   sessionID,
				PhoneNumber: session.PhoneNumber,
				APIKey:      session.APIKey,
				Status:      "pending_pairing_qr",
			}, 15*time.Minute)

			s.cache.Set(fmt.Sprintf("qr:%s", sessionID), evt.Code, 40*time.Second)

			go s.handleQRUpdates(sessionID, session.APIKey, qrChan)

			return evt.Code, nil
		}
		return "", fmt.Errorf("unexpected qr event: %s", evt.Event)
	case <-time.After(15 * time.Second):
		return "", fmt.Errorf("timeout waiting for initial QR code")
	}
}


func (s *WhatsAppService) GeneratePairingCode(sessionID string) (string, error) {
	session, err := s.GetSession(sessionID)
	if err != nil {
		return "", fmt.Errorf("session not found: %w", err)
	}

	if session.PhoneNumber == "" {
		return "", fmt.Errorf("phone number is required for pairing code method. Please recreate session with a phone number or use QR pairing")
	}

	// Check local status
	var localStatus string
	var localPairingCode string
	var localPairingCodeExp *time.Time

	if s.fileStore != nil {
		localData, err := s.fileStore.GetSession(session.APIKey, sessionID)
		if err == nil && localData != nil {
			localStatus = localData.Status
			localPairingCode = localData.PairingCode
			localPairingCodeExp = localData.PairingCodeExp
		}
	} else {
		// Fallback for cache if fileStore is not available
		if cached, found := s.cache.Get(fmt.Sprintf("session:%s", sessionID)); found {
			localStatus = cached.(SessionData).Status
		}
	}

	if localStatus != "pending" && localStatus != "disconnected" { // allow retry if disconnected
		return "", fmt.Errorf("session is not in pending status (current: %s)", localStatus)
	}

	
	if localPairingCode != "" && localPairingCodeExp != nil && time.Now().Before(*localPairingCodeExp) {
		return localPairingCode, nil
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

	// Update local store only
	if s.fileStore != nil {
		s.fileStore.UpdateSession(session.APIKey, sessionID, map[string]interface{}{
			"status":           "pending_pairing",
			"pairing_code":     pairingCode,
			"pairing_code_exp": expiration,
		})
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

	// Set device properties directly on the store for this session
	platformType := waCompanionReg.DeviceProps_CHROME
	store.DeviceProps.PlatformType = &platformType
	store.DeviceProps.Os = proto.String("macOS")

	
	logger := waLog.Stdout("Client", session.SessionID, true)

	
	client := whatsmeow.NewClient(deviceStore, logger)

	// Best practice: Enable AutoReconnect and TrustIdentity
	client.EnableAutoReconnect = true
	client.AutoTrustIdentity = true

	
	client.AddEventHandler(s.createEventHandler(session))

	return client, nil
}


func (s *WhatsAppService) createEventHandler(session *models.Session) func(interface{}) {
	return func(evt interface{}) {
		switch v := evt.(type) {
		case *events.PairSuccess:
			phoneNumber := v.ID.User
			logger.Log.Info().Str("session_id", session.SessionID).Str("phone_number", phoneNumber).Msg("Session paired successfully")
			
			// Update the session in memory
			session.PhoneNumber = phoneNumber
			
			// Update in DB
			s.db.Model(session).Update("phone_number", phoneNumber)

			// Update in local file store
			if s.fileStore != nil {
				s.fileStore.UpdateSession(session.APIKey, session.SessionID, map[string]interface{}{
					"phone_number": phoneNumber,
					"status":       "paired",
				})
			}

		case *events.Connected:
			logger.Log.Info().Str("session_id", session.SessionID).Msg("Session connected")
			s.cache.Set(fmt.Sprintf("connected:%s", session.SessionID), true, 0)
			if s.fileStore != nil {
				s.fileStore.UpdateSession(session.APIKey, session.SessionID, map[string]interface{}{
					"status":       "paired",
					"is_connected": true,
					"last_active_at": time.Now(),
				})
			}

		case *events.Disconnected:
			logger.Log.Warn().Str("session_id", session.SessionID).Msg("Session disconnected (socket closed)")
			s.cache.Delete(fmt.Sprintf("connected:%s", session.SessionID))
			if s.fileStore != nil {
				s.fileStore.UpdateSession(session.APIKey, session.SessionID, map[string]interface{}{
					"is_connected":   false,
					"last_active_at": time.Now(),
				})
			}

		case *events.LoggedOut:
			logger.Log.Warn().Str("session_id", session.SessionID).Msg("Session logged out")
			s.cache.Delete(fmt.Sprintf("connected:%s", session.SessionID))
			if s.fileStore != nil {
				s.fileStore.UpdateSession(session.APIKey, session.SessionID, map[string]interface{}{
					"status":       "disconnected",
					"is_connected": false,
					"last_active_at": time.Now(),
				})
			}

		case *events.Message:
			s.handleMessage(session, v)

		case *events.Receipt:
			s.handleReceipt(session, v)
		}
	}
}


func (s *WhatsAppService) handleMessage(session *models.Session, evt *events.Message) {
	// Gunakan evt.Info.Chat (bukan SourceString() yang bisa menghasilkan format "A in B")
	senderJID := evt.Info.Chat.String()
	resolvedSender := s.ResolveLIDToPhone(session.SessionID, senderJID)

	logger.Log.Debug().
		Str("session_id", session.SessionID).
		Str("from", resolvedSender).
		Msg("Received message")

	// Hanya simpan pesan pribadi (bukan dari grup)
	if s.fileStore != nil && !evt.Info.IsGroup {
		msgType := "text"
		content := ""

		if evt.Message.GetConversation() != "" {
			content = evt.Message.GetConversation()
		} else if evt.Message.GetExtendedTextMessage() != nil {
			content = evt.Message.GetExtendedTextMessage().GetText()
		} else if evt.Message.GetImageMessage() != nil {
			msgType = "image"
			content = "[Image]"
		} else if evt.Message.GetVideoMessage() != nil {
			msgType = "video"
			content = "[Video]"
		} else if evt.Message.GetDocumentMessage() != nil {
			msgType = "document"
			content = evt.Message.GetDocumentMessage().GetTitle()
			if content == "" {
				content = "[Document]"
			}
		} else {
			msgType = "other"
			content = "[Other]"
		}

		now := time.Now()
		status := "received"
		if evt.Info.IsFromMe {
			status = "sent"
		}

		messageLog := storage.MessageData{
			ID:          now.UnixNano(),
			MessageID:   evt.Info.ID,
			Recipient:   resolvedSender,
			MessageType: msgType,
			Content:     content,
			Status:      status,
			CreatedAt:   now,
			DeliveredAt: &now,
			ReadAt:      &now,
		}

		s.fileStore.AddMessage(session.APIKey, session.SessionID, messageLog)

		// Trigger webhook for incoming message
		if webhookService != nil {
			webhookService.TriggerIncomingMessage(session.SessionID, resolvedSender, msgType, content)
		}
	}
}


func (s *WhatsAppService) handleReceipt(session *models.Session, evt *events.Receipt) {
	if evt.Type == types.ReceiptTypeRead || evt.Type == types.ReceiptTypeReadSelf {
		// This used to update Postgres models.MessageLog.
		// Since we migrated logs to local storage, updating read receipts retroactively in JSONL is hard.
		// For now, we skip updating the read receipt in the log, or log a new event.
		// TODO: Implement read receipt logging in local storage if needed.
	}
}


func (s *WhatsAppService) GetSession(sessionID string) (*models.Session, error) {
	var session models.Session
	result := s.db.Where("session_id = ?", sessionID).First(&session)
	if result.Error != nil {
		return nil, result.Error
	}
	return &session, nil
}


// ResolveLIDToPhone otomatis mengubah ID berakhiran @lid menjadi nomor HP asli (jika ada di database)
func (s *WhatsAppService) ResolveLIDToPhone(sessionID string, jid string) string {
	client, err := s.GetClient(sessionID)
	if err != nil {
		return strings.Split(jid, "@")[0]
	}

	rawJID := jid
	if !strings.Contains(rawJID, "@") {
		rawJID = rawJID + "@s.whatsapp.net"
	}

	// Coba parsing
	parsedJID, err := types.ParseJID(rawJID)
	if err != nil {
		return strings.Split(jid, "@")[0]
	}

	// Jika murni angka tanpa server asli di input, atau berakhiran @s.whatsapp.net, 
	// kita bisa coba cari di LID store JIKA dia sebenarnya LID tapi lupa diketik @lid
	isLID := (parsedJID.Server == types.HiddenUserServer)
	if !isLID && !strings.Contains(jid, "@") {
		// Asumsikan dia mungkin ngetik LID kosongan, mari kita buat JID mock
		mockLid := types.NewJID(parsedJID.User, types.HiddenUserServer)
		if client.Store != nil && client.Store.LIDs != nil {
			pnJid, err := client.Store.LIDs.GetPNForLID(context.Background(), mockLid)
			if err == nil && !pnJid.IsEmpty() {
				return pnJid.User
			}
		}
	}

	if isLID {
		if client.Store != nil && client.Store.LIDs != nil {
			pnJid, err := client.Store.LIDs.GetPNForLID(context.Background(), parsedJID)
			if err == nil && !pnJid.IsEmpty() {
				return pnJid.User
			}
		}
	}

	// Fallback ke input awal jika parsed user kosong, tapi harusnya tidak kosong
	if parsedJID.User == "" {
		return strings.Split(jid, "@")[0]
	}

	return parsedJID.User
}

// ResolveRecipientJID otomatis menentukan apakah input adalah nomor HP biasa atau LID, 
// lalu melakukan resolve ke nomor HP asli jika itu LID yang terdaftar.
func (s *WhatsAppService) ResolveRecipientJID(sessionID string, recipient string) (types.JID, error) {
	client, err := s.GetClient(sessionID)
	if err != nil {
		return types.JID{}, err
	}

	// Jika murni angka, asumsikan HP atau LID tanpa server
	jidStr := recipient
	if !strings.Contains(jidStr, "@") {
		// Cek dulu apakah ini LID yang dikenal
		mockLid := types.NewJID(recipient, types.HiddenUserServer)
		if client.Store != nil && client.Store.LIDs != nil {
			pnJid, err := client.Store.LIDs.GetPNForLID(context.Background(), mockLid)
			if err == nil && !pnJid.IsEmpty() {
				// Ini LID yang dikenal! Kembalikan PN-nya
				return pnJid, nil
			}
		}
		// Bukan LID dikenal, asumsikan nomor HP biasa
		jidStr = recipient + "@s.whatsapp.net"
	}

	parsedJID, err := types.ParseJID(jidStr)
	if err != nil {
		return types.JID{}, err
	}

	// Jika tipenya eksplisit LID (@lid), coba resolve
	if parsedJID.Server == types.HiddenUserServer {
		if client.Store != nil && client.Store.LIDs != nil {
			pnJid, err := client.Store.LIDs.GetPNForLID(context.Background(), parsedJID)
			if err == nil && !pnJid.IsEmpty() {
				return pnJid, nil
			}
		}
	}

	return parsedJID, nil
}

// GetClient retrieves or creates a WhatsApp client for the given session ID
func (s *WhatsAppService) GetClient(sessionID string) (*whatsmeow.Client, error) {
	s.mu.RLock()
	client, exists := s.clients[sessionID]
	s.mu.RUnlock()

	if exists && client != nil {
		if !client.IsConnected() {
			// Try to reconnect in background if not connected
			go client.Connect()
		}
		return client, nil
	}

	// Get or create a specific lock for this session
	lockObj, _ := s.sessionLocks.LoadOrStore(sessionID, &sync.Mutex{})
	sessionMutex := lockObj.(*sync.Mutex)

	// Lock only for this specific session
	sessionMutex.Lock()
	defer sessionMutex.Unlock()

	// Check again in case another goroutine created it while we were waiting for the lock
	s.mu.RLock()
	client, exists = s.clients[sessionID]
	s.mu.RUnlock()

	if exists && client != nil {
		if !client.IsConnected() {
			go client.Connect()
		}
		return client, nil
	}


	session, err := s.GetSession(sessionID)
	if err != nil {
		return nil, err
	}

	// Check local status for 'paired'
	isPaired := false
	if s.fileStore != nil {
		localData, err := s.fileStore.GetSession(session.APIKey, sessionID)
		if err == nil && localData != nil {
			isPaired = (localData.Status == "paired")
		}
	} else {
		// Fallback to postgres for backward compatibility if fileStore is somehow nil
		isPaired = (session.Status == "paired")
	}

	if !isPaired {
		return nil, fmt.Errorf("session is not paired")
	}


	client, err = s.createClient(session)
	if err != nil {
		return nil, err
	}

	// Only lock the global map momentarily to save the newly created client
	s.mu.Lock()
	s.clients[sessionID] = client
	s.mu.Unlock()

	// Connect in background to avoid blocking heavily inside the session lock
	if err := client.Connect(); err != nil {
		logger.Log.Warn().Err(err).Str("session_id", sessionID).Msg("Failed to connect client immediately (will retry)")
	}

	return client, nil
}


func (s *WhatsAppService) SendTextMessage(sessionID, recipient, message string) (string, error) {
	client, err := s.GetClient(sessionID)
	if err != nil {
		return "", err
	}

	jid, err := s.ResolveRecipientJID(sessionID, recipient)
	if err != nil {
		return "", fmt.Errorf("invalid recipient: %w", err)
	}

	// Tambahkan footer sesuai project context
	fullMessage := fmt.Sprintf("%s\n\n> Powered by zendgo.web.id", message)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	resp, err := client.SendMessage(ctx, jid, &waE2E.Message{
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

	if !strings.Contains(recipient, "@") {
		recipient = recipient + "@s.whatsapp.net"
	}
	jid, err := types.ParseJID(recipient)
	if err != nil {
		return "", fmt.Errorf("invalid recipient: %w", err)
	}

	
	imgData, mimeType, err := s.downloadMedia(imageURL, 5*1024*1024)
	if err != nil {
		return "", fmt.Errorf("failed to download image: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	uploaded, err := client.Upload(ctx, imgData, whatsmeow.MediaImage)
	if err != nil {
		return "", fmt.Errorf("failed to upload image: %w", err)
	}

	fullCaption := fmt.Sprintf("%s\n\n> Powered by zendgo.web.id", caption)

	resp, err := client.SendMessage(ctx, jid, &waE2E.Message{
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

	if !strings.Contains(recipient, "@") {
		recipient = recipient + "@s.whatsapp.net"
	}
	jid, err := types.ParseJID(recipient)
	if err != nil {
		return "", fmt.Errorf("invalid recipient: %w", err)
	}

	videoData, mimeType, err := s.downloadMedia(videoURL, 16*1024*1024)
	if err != nil {
		return "", fmt.Errorf("failed to download video: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	uploaded, err := client.Upload(ctx, videoData, whatsmeow.MediaVideo)
	if err != nil {
		return "", fmt.Errorf("failed to upload video: %w", err)
	}

	fullCaption := fmt.Sprintf("%s\n\n> Powered by zendgo.web.id", caption)

	resp, err := client.SendMessage(ctx, jid, &waE2E.Message{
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

	if !strings.Contains(recipient, "@") {
		recipient = recipient + "@s.whatsapp.net"
	}
	jid, err := types.ParseJID(recipient)
	if err != nil {
		return "", fmt.Errorf("invalid recipient: %w", err)
	}

	docData, mimeType, err := s.downloadMedia(docURL, 16*1024*1024)
	if err != nil {
		return "", fmt.Errorf("failed to download document: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	uploaded, err := client.Upload(ctx, docData, whatsmeow.MediaDocument)
	if err != nil {
		return "", fmt.Errorf("failed to upload document: %w", err)
	}

	fullCaption := fmt.Sprintf("%s\n\n> Powered by zendgo.web.id", caption)

	resp, err := client.SendMessage(ctx, jid, &waE2E.Message{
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

	if !strings.Contains(recipient, "@") {
		recipient = recipient + "@s.whatsapp.net"
	}
	jid, err := types.ParseJID(recipient)
	if err != nil {
		return "", fmt.Errorf("invalid recipient: %w", err)
	}

	audioData, mimeType, err := s.downloadMedia(audioURL, 16*1024*1024)
	if err != nil {
		return "", fmt.Errorf("failed to download audio: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	uploaded, err := client.Upload(ctx, audioData, whatsmeow.MediaAudio)
	if err != nil {
		return "", fmt.Errorf("failed to upload audio: %w", err)
	}

	resp, err := client.SendMessage(ctx, jid, &waE2E.Message{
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

	if !strings.Contains(recipient, "@") {
		recipient = recipient + "@s.whatsapp.net"
	}
	jid, err := types.ParseJID(recipient)
	if err != nil {
		return "", fmt.Errorf("invalid recipient: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	resp, err := client.SendMessage(ctx, jid, &waE2E.Message{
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

	if !strings.Contains(recipient, "@") {
		recipient = recipient + "@s.whatsapp.net"
	}
	jid, err := types.ParseJID(recipient)
	if err != nil {
		return "", fmt.Errorf("invalid recipient: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	resp, err := client.SendMessage(ctx, jid, &waE2E.Message{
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


func (s *WhatsAppService) downloadMedia(url string, maxSize int64) ([]byte, string, error) {
	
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

	// 1. Early rejection based on Content-Length header (saves bandwidth)
	if resp.ContentLength > maxSize {
		return nil, "", fmt.Errorf("file size exceeds the maximum allowed limit of %d bytes", maxSize)
	}

	// 2. Stream rejection using LimitReader (handles missing or spoofed Content-Length)
	// We read maxSize + 1 bytes. If we actually get maxSize + 1 bytes, the file is too big.
	limitReader := io.LimitReader(resp.Body, maxSize+1)
	data, err := io.ReadAll(limitReader)
	if err != nil {
		return nil, "", fmt.Errorf("failed to read response: %w", err)
	}

	if int64(len(data)) > maxSize {
		return nil, "", fmt.Errorf("file size exceeds the maximum allowed limit of %d bytes", maxSize)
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


func (s *WhatsAppService) RestoreSessions() {
	var sessions []models.Session
	// Get all sessions from DB to know what exists
	if err := s.db.Find(&sessions).Error; err != nil {
		logger.Log.Error().Err(err).Msg("Failed to fetch sessions for restoration")
		return
	}

	logger.Log.Info().Int("total_sessions_in_db", len(sessions)).Msg("Checking sessions for restoration...")

	restoredCount := 0
	for _, session := range sessions {
		// Check if already in memory and connected
		s.mu.RLock()
		existingClient, exists := s.clients[session.SessionID]
		s.mu.RUnlock()

		if exists && existingClient != nil && existingClient.IsConnected() {
			continue
		}

		// Check local status
		isPaired := false
		if s.fileStore != nil {
			localData, err := s.fileStore.GetSession(session.APIKey, session.SessionID)
			if err == nil && localData != nil {
				isPaired = (localData.Status == "paired")
			}
		} else {
			isPaired = (session.Status == "paired")
		}

		if !isPaired {
			continue
		}

		logger.Log.Info().Str("session_id", session.SessionID).Msg("Restoring paired session")
		client, err := s.createClient(&session)
		if err != nil {
			logger.Log.Error().Err(err).Str("session_id", session.SessionID).Msg("Failed to create client")
			continue
		}

		s.mu.Lock()
		s.clients[session.SessionID] = client
		s.mu.Unlock()

		// Small delay between connections to avoid overwhelming
		time.Sleep(500 * time.Millisecond)

		if err := client.Connect(); err != nil {
			logger.Log.Warn().Err(err).Str("session_id", session.SessionID).Msg("Failed to connect client immediately (will retry in background)")
		}
		restoredCount++
	}

	logger.Log.Info().Int("restored_count", restoredCount).Msg("Session restoration complete")
}

func (s *WhatsAppService) DisconnectSession(sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	client, exists := s.clients[sessionID]
	if exists && client != nil {
		client.Disconnect()
		delete(s.clients, sessionID)
	}

	// Fetch API Key from DB to update local file store
	var session models.Session
	if err := s.db.Select("api_key").Where("session_id = ?", sessionID).First(&session).Error; err == nil {
		if s.fileStore != nil {
			s.fileStore.UpdateSession(session.APIKey, sessionID, map[string]interface{}{
				"status":       "disconnected",
				"is_connected": false,
				"last_active_at": time.Now(),
			})
		}
	}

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


type ctaUrlParams struct {
	DisplayText string `json:"display_text"`
	URL         string `json:"url"`
	MerchantURL string `json:"merchant_url"`
}

type ctaCallParams struct {
	DisplayText string `json:"display_text"`
	PhoneNumber string `json:"phone_number"`
}

type ctaCopyParams struct {
	DisplayText string `json:"display_text"`
	ID          string `json:"id"`
	CopyCode    string `json:"copy_code"`
}

type quickReplyParams struct {
	DisplayText string `json:"display_text"`
	ID          string `json:"id"`
}

func (s *WhatsAppService) SendFullButtonMessage(sessionID, recipient, message, footer, title string, buttons []interface{}) (string, error) {
	client, err := s.GetClient(sessionID)
	if err != nil {
		return "", err
	}

	jid, err := s.ResolveRecipientJID(sessionID, recipient)
	if err != nil {
		return "", fmt.Errorf("invalid recipient: %w", err)
	}

	var waButtons []*waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton
	for i, btn := range buttons {
		if btnMap, ok := btn.(map[string]interface{}); ok {
			btnID, _ := btnMap["id"].(string)
			btnText, _ := btnMap["text"].(string)
			btnType, _ := btnMap["type"].(string)
			
			if btnID == "" {
				btnID = fmt.Sprintf("btn_%d", i)
			}

			var buttonName string

			switch btnType {
			case "cta_url":
				url, _ := btnMap["url"].(string)
				buttonName = "cta_url"
				params := ctaUrlParams{
					DisplayText: btnText,
					URL:         url,
					MerchantURL: url,
				}
				paramsBytes, _ := json.Marshal(params)
				waButtons = append(waButtons, &waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton{
					Name:             proto.String(buttonName),
					ButtonParamsJSON: proto.String(string(paramsBytes)),
				})
				continue
			case "call", "cta_call":
				phone, _ := btnMap["phone"].(string)
				buttonName = "cta_call"
				params := ctaCallParams{
					DisplayText: btnText,
					PhoneNumber: phone,
				}
				paramsBytes, _ := json.Marshal(params)
				waButtons = append(waButtons, &waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton{
					Name:             proto.String(buttonName),
					ButtonParamsJSON: proto.String(string(paramsBytes)),
				})
				continue
			case "copy_code", "cta_copy":
				code, _ := btnMap["payload"].(string)
				if code == "" {
					code = btnID
				}
				buttonName = "cta_copy"
				params := ctaCopyParams{
					DisplayText: btnText,
					ID:          btnID,
					CopyCode:    code,
				}
				paramsBytes, _ := json.Marshal(params)
				waButtons = append(waButtons, &waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton{
					Name:             proto.String(buttonName),
					ButtonParamsJSON: proto.String(string(paramsBytes)),
				})
				continue
			case "list":
				buttonName = "single_select"
				paramsJSON := fmt.Sprintf(`{"title":"%s","sections":[{"title":"General","rows":[{"title":"%s","id":"%s"}]}]}`, btnText, btnText, btnID)
				waButtons = append(waButtons, &waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton{
					Name:             proto.String(buttonName),
					ButtonParamsJSON: proto.String(paramsJSON),
				})
				continue
			default: // quick_reply
				buttonName = "quick_reply"
				params := quickReplyParams{
					DisplayText: btnText,
					ID:          btnID,
				}
				paramsBytes, _ := json.Marshal(params)
				waButtons = append(waButtons, &waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton{
					Name:             proto.String(buttonName),
					ButtonParamsJSON: proto.String(string(paramsBytes)),
				})
				continue
			}
		}
	}

	footerText := footer
	if footerText == "" {
		footerText = "Powered by zendgo.web.id"
	}

	interactiveMsg := &waE2E.InteractiveMessage{
		Header: &waE2E.InteractiveMessage_Header{
			Title:              proto.String(title),
			HasMediaAttachment: proto.Bool(false),
		},
		Body: &waE2E.InteractiveMessage_Body{
			Text: proto.String(message),
		},
		Footer: &waE2E.InteractiveMessage_Footer{
			Text: proto.String(footerText),
		},
		InteractiveMessage: &waE2E.InteractiveMessage_NativeFlowMessage_{
			NativeFlowMessage: &waE2E.InteractiveMessage_NativeFlowMessage{
				Buttons:           waButtons,
				MessageParamsJSON: proto.String(""),
				MessageVersion:    proto.Int32(1),
			},
		},
	}

	msg := &waE2E.Message{
		InteractiveMessage: interactiveMsg,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// Generate Binary Nodes for Bypass (including bot node for private chats)
	additionalNodes := GenerateWABinary(jid, msg)
	var extra whatsmeow.SendRequestExtra
	if len(additionalNodes) > 0 {
		extra.AdditionalNodes = &additionalNodes
	}

	resp, err := client.SendMessage(ctx, jid, msg, extra)
	if err != nil {
		return "", fmt.Errorf("failed to send button message: %w", err)
	}

	return resp.ID, nil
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
