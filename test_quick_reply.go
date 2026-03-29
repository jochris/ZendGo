package main

import (
	"fmt"
	"os"

	"zendgo/config"
	"zendgo/database"
	"zendgo/services"
	"zendgo/storage"
)

func main() {
	// Initialize the core services
	cfg := config.LoadConfig()
	db, _ := database.InitDB(cfg)
	store := storage.NewFileSessionStore("./users/sessions")
	ws := services.NewWhatsAppService(db, store)

	// Replace with an active session ID and a real recipient number
	sessionID := "YOUR_ACTIVE_SESSION_ID"
	recipient := "6281234567890" // example format: 628...

	// Define the Quick Reply Buttons
	buttons := []interface{}{
		map[string]interface{}{
			"id":   "reply_yes",
			"text": "Yes, I agree",
			"type": "quick_reply",
		},
		map[string]interface{}{
			"id":   "reply_no",
			"text": "No, thanks",
			"type": "quick_reply",
		},
	}

	// Send the message
	fmt.Println("Sending quick reply message...")
	msgID, err := ws.SendFullButtonMessage(
		sessionID, 
		recipient, 
		"Hello! This is a test for Quick Reply buttons. Please choose an option below:", 
		"Powered by ZendGo", 
		"Quick Reply Demo", 
		buttons,
	)

	if err != nil {
		fmt.Printf("Failed to send message: %v\n", err)
		os.Exit(1)
	}
	
	fmt.Printf("Message Sent Successfully! Message ID: %s\n", msgID)
}