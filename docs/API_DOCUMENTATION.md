# ZendGo API Documentation 🚀

This document is the **single source of truth** for the ZendGo WhatsApp Gateway API. It reflects the latest high-performance, enterprise-grade architecture.

---

## 🔒 Authentication

All API requests (except for creating an API Key initially via CLI/Dashboard) require an API Key passed in the `Authorization` header as a Bearer token.

**Header Format:**
```http
Authorization: Bearer zendgo_xxxxxxxxxxxxxxxxxxxx
```

---

## 📱 Session Management

ZendGo supports multiple WhatsApp numbers simultaneously. Each number is managed as a "Session".

### 1. Create Session
Registers a new WhatsApp number to the system.
* **Endpoint:** `POST /api/sessions`
* **Payload:**
  ```json
  {
    "phone_number": "6281234567890",
    "session_id": "optional_custom_id" 
  }
  ```
  *(Note: If `session_id` is omitted, the system generates one automatically).*

### 2. Generate Pairing Code
Generates a login code for WhatsApp Web (No QR scan required).
* **Endpoint:** `POST /api/sessions/:session_id/pair`
* **Response:** Returns an 8-character string (e.g., `AB12-CD34`) to be inputted on the WhatsApp app.

### 3. Get Session Status
Checks if the session is currently connected to WhatsApp.
* **Endpoint:** `GET /api/sessions/:session_id/status`

### 4. Disconnect Session
* **Endpoint:** `POST /api/sessions/:session_id/disconnect`

---

## ✉️ Messaging

All message endpoints require the target `session_id` and the `recipient` phone number (international format without `+`).

### 1. Send Text
* **Endpoint:** `POST /api/messages/text`
* **Payload:**
  ```json
  {
    "session_id": "your_session_id",
    "recipient": "6281234567890",
    "message": "Hello from ZendGo!"
  }
  ```

### 2. Send Image / Video / Document
* **Endpoints:** 
  - `POST /api/messages/image`
  - `POST /api/messages/video`
  - `POST /api/messages/document`
* **Payload (Example for Image):**
  ```json
  {
    "session_id": "your_session_id",
    "recipient": "6281234567890",
    "image_url": "https://example.com/image.jpg",
    "caption": "Check this out!"
  }
  ```
  *(Note: Max file size limits apply: 5MB for Images, 16MB for Video/Docs).*

---

## 🖱️ Interactive Buttons (Native Flow)

ZendGo provides highly optimized, native-feeling interactive buttons that bypass common Android "no proper app" errors.

### 1. CTA URL (Open Website)
Sends a single button that explicitly opens the device's browser.
* **Endpoint:** `POST /api/messages/button/cta-url`
* **Payload:**
  ```json
  {
    "session_id": "your_session_id",
    "recipient": "6281234567890",
    "title": "Promo Alert",
    "message": "Click below to claim your discount!",
    "footer": "Powered by ZendGo",
    "display_text": "🌐 Claim Now",
    "url": "https://zendgo.web.id"
  }
  ```

### 2. CTA Call (Phone Dialer)
Sends a button that opens the phone's dialer.
* **Endpoint:** `POST /api/messages/button/cta-call`
* **Payload:**
  ```json
  {
    "session_id": "your_session_id",
    "recipient": "6281234567890",
    "message": "Need help? Call our support.",
    "display_text": "📞 Call Support",
    "phone": "+6281234567890"
  }
  ```

### 3. CTA Copy (Copy Text/Code)
Sends a button that copies a specific payload to the user's clipboard.
* **Endpoint:** `POST /api/messages/button/cta-copy`
* **Payload:**
  ```json
  {
    "session_id": "your_session_id",
    "recipient": "6281234567890",
    "message": "Here is your unique voucher.",
    "display_text": "📋 Copy Voucher",
    "payload": "DISCOUNT50"
  }
  ```

### 4. Quick Reply (1-3 Buttons)
Sends simple text buttons. When clicked, the user sends the text back to you.
* **Endpoint:** `POST /api/messages/button/quick-reply`
* **Payload:**
  ```json
  {
    "session_id": "your_session_id",
    "recipient": "6281234567890",
    "message": "Do you agree?",
    "buttons": [
      {"id": "btn_yes", "text": "✅ Yes"},
      {"id": "btn_no", "text": "❌ No"}
    ]
  }
  ```

---

## 🗄️ Message History (JSONL)

Message history is stored locally using high-performance JSONL (JSON Lines) buffering.

* **Get All Messages (Globally):**
  `GET /api/messages/history?limit=50&offset=0`
* **Get Messages by Session:**
  `GET /api/messages/history?session_id=YOUR_SESSION&limit=50&offset=0`

*(Note: Fetching specific messages by ID is deprecated due to the massive speed improvements gained from JSONL append-only architecture).*

---

## 🪝 Webhooks (Per-Session)

Webhooks allow your external server to receive incoming messages instantly.

* **Register Webhook:** `POST /api/sessions/:session_id/webhooks`
  ```json
  {
    "url": "https://your-server.com/webhook",
    "events": ["message.received"]
  }
  ```
* **List Webhooks:** `GET /api/sessions/:session_id/webhooks`
* **Get Webhook Delivery Logs:** `GET /api/sessions/:session_id/webhooks/events`
