package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"go.mau.fi/whatsmeow"
	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/proto/waCompanionReg"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"
)

// --- Type Definitions ---
type quickReplyParams struct {
	DisplayText string `json:"display_text"`
	ID          string `json:"id"`
}

// --- Protocol Helper Functions ---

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
	}

	return nodes
}

// --- Main Execution ---

func main() {
	var sessionID string
	var recipient string
	var message string
	
	flag.StringVar(&sessionID, "session", "", "Existing Session ID (e.g., zendgo_...)")
	flag.StringVar(&recipient, "to", "", "Recipient phone number (e.g., 628...)")
	flag.StringVar(&message, "msg", "Please select an option:", "Message body text")
	flag.Parse()

	if sessionID == "" || recipient == "" {
		fmt.Println("Usage: go run standalone_quick_reply.go -session <sessionID> -to <number>")
		os.Exit(1)
	}

	// 1. Locate Store DB
	dbPath := filepath.Join("users", "sessions", sessionID, "store.db")
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		fmt.Printf("Error: Database file not found at %s\n", dbPath)
		fmt.Println("Make sure the session ID is correct and you run this from the project root.")
		os.Exit(1)
	}

	// 2. Initialize whatsmeow store & client
	dbLog := waLog.Stdout("Database", "WARN", true)
	container, err := sqlstore.New(context.Background(), "sqlite3", dbPath+"?_foreign_keys=on", dbLog)
	if err != nil {
		fmt.Printf("Failed to open database: %v\n", err)
		os.Exit(1)
	}

	deviceStore, err := container.GetFirstDevice(context.Background())
	if err != nil {
		fmt.Printf("Failed to get device store: %v\n", err)
		os.Exit(1)
	}
	if deviceStore == nil {
		fmt.Println("No device found in database. This script requires an already logged-in session.")
		os.Exit(1)
	}

	// Replicate ZendGo device props
	platformType := waCompanionReg.DeviceProps_CHROME
	store.DeviceProps.PlatformType = &platformType
	store.DeviceProps.Os = proto.String("macOS")

	clientLog := waLog.Stdout("Client", "INFO", true)
	client := whatsmeow.NewClient(deviceStore, clientLog)
	client.EnableAutoReconnect = true
	client.AutoTrustIdentity = true

	// 3. Connect to WhatsApp
	err = client.Connect()
	if err != nil {
		fmt.Printf("Failed to connect to WhatsApp: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Connected to WhatsApp!")

	// 4. Resolve JID
	jid := types.JID{
		User:   recipient,
		Server: types.DefaultUserServer,
	}

	// 5. Build Buttons
	buttons := []struct {
		ID   string
		Text string
	}{
		{"yes_opt", "Yes, I agree"},
		{"no_opt", "No, cancel"},
	}

	var waButtons []*waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton
	for _, btn := range buttons {
		params := quickReplyParams{
			DisplayText: btn.Text,
			ID:          btn.ID,
		}
		paramsBytes, _ := json.Marshal(params)
		waButtons = append(waButtons, &waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton{
			Name:             proto.String("quick_reply"),
			ButtonParamsJSON: proto.String(string(paramsBytes)),
		})
	}

	// 6. Build Message Structure
	interactiveMsg := &waE2E.InteractiveMessage{
		Header: &waE2E.InteractiveMessage_Header{
			Title:              proto.String("Standalone Quick Reply"),
			HasMediaAttachment: proto.Bool(false),
		},
		Body: &waE2E.InteractiveMessage_Body{
			Text: proto.String(message),
		},
		Footer: &waE2E.InteractiveMessage_Footer{
			Text: proto.String("Powered by ZendGo"),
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

	// 7. Inject Binary Nodes and Send
	additionalNodes := GenerateWABinary(jid, msg)
	var extra whatsmeow.SendRequestExtra
	if len(additionalNodes) > 0 {
		extra.AdditionalNodes = &additionalNodes
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Printf("Sending message to %s...\n", jid.String())
	resp, err := client.SendMessage(ctx, jid, msg, extra)
	if err != nil {
		fmt.Printf("Failed to send message: %v\n", err)
	} else {
		fmt.Printf("Message Sent Successfully! ID: %s\n", resp.ID)
	}

	// Wait for a moment to ensure delivery or graceful disconnect
	time.Sleep(2 * time.Second)
	client.Disconnect()

	// Exit explicitly rather than waiting on signal since it's a simple sender script.
	fmt.Println("Done.")
}