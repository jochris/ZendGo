# ZendGo API Documentation 🚀

This document is the **single source of truth** for the ZendGo WhatsApp Gateway API. It reflects the latest high-performance, enterprise-grade architecture.

---

## 🔒 Authentication

### User Authentication
All standard API requests require an API Key passed in the `Authorization` header as a Bearer token.
**Header Format:**
```http
Authorization: Bearer zendgo_xxxxxxxxxxxxxxxxxxxx
```

### Admin Authentication
Endpoints for managing API Keys (`/api/keys`) require **Admin Authentication**. Access is granted if **EITHER** of the following conditions is met:
1. A valid `X-admin-key` header is provided.
2. The request originates from a whitelisted IP address.

**Admin Header Format:**
```http
X-admin-key: AtharsNajing2$
```

---

## 🔑 API Key Management (Admin Only)

These endpoints are used to manage the API keys that grant access to the messaging and session APIs.

### 1. List API Keys
* **Endpoint:** `GET /api/keys`
* **Auth:** Admin Required.

### 2. Create API Key
* **Endpoint:** `POST /api/keys`
* **Payload:**
  ```json
  {
    "name": "My New App",
    "rate_limit": 1000,
    "rate_window": 3600
  }
  ```

### 3. Update API Key
* **Endpoint:** `PUT /api/keys/:key`

### 4. Revoke API Key (Deactivate)
* **Endpoint:** `DELETE /api/keys/:key`

### 5. Delete API Key (Permanent)
* **Endpoint:** `DELETE /api/keys/:key/permanent`

---

## 📱 Session Management

ZendGo supports multiple WhatsApp numbers simultaneously. Each number is managed as a "Session".

### 1. List All Sessions
Returns a list of all sessions associated with your API key.
* **Endpoint:** `GET /api/sessions`

### 2. Create Session
Registers a new WhatsApp number to the system.
* **Endpoint:** `POST /api/sessions`
* **Payload:**
  ```json
  {
    "phone_number": "6281234567890",
    "session_id": "optional_custom_id" 
  }
  ```

### 3. Generate Pairing Code
Generates a login code for WhatsApp Web.
* **Endpoint:** `POST /api/sessions/:session_id/pair`
* **Response:** Returns an 8-character string (e.g., `AB12-CD34`) to be inputted on the WhatsApp mobile app.

### 4. Get Session Status
* **Endpoint:** `GET /api/sessions/:session_id/status`

### 5. Disconnect Session
Logs out and disconnects the session from WhatsApp servers.
* **Endpoint:** `POST /api/sessions/:session_id/disconnect`

### 6. Delete Session
Removes the session and its data from the local storage and database.
* **Endpoint:** `DELETE /api/sessions/:session_id`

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

### 2. Send Image / Video / Audio / Document
* **Endpoints:** 
  - `POST /api/messages/image` (Max 5MB)
  - `POST /api/messages/video` (Max 16MB)
  - `POST /api/messages/audio` (Max 16MB)
  - `POST /api/messages/document` (Max 16MB)
* **Payload Example (Video):**
  ```json
  {
    "session_id": "your_session_id",
    "recipient": "6281234567890",
    "video_url": "https://example.com/video.mp4",
    "caption": "Check this out!"
  }
  ```

### 3. Send Location
* **Endpoint:** `POST /api/messages/location`
* **Payload:**
  ```json
  {
    "session_id": "your_session_id",
    "recipient": "6281234567890",
    "latitude": -6.2088,
    "longitude": 106.8456,
    "name": "Jakarta",
    "address": "Indonesia"
  }
  ```

### 4. Send Contact (VCard)
* **Endpoint:** `POST /api/messages/contact`
* **Payload:**
  ```json
  {
    "session_id": "your_session_id",
    "recipient": "6281234567890",
    "display_name": "ZendGo Support",
    "vcard": "BEGIN:VCARD\nVERSION:3.0\nFN:ZendGo Support\nTEL;type=CELL;type=VOICE;waid=628xxx:628xxx\nEND:VCARD"
  }
  ```

---

## 🖱️ Interactive Buttons (Native Flow)

ZendGo provides highly optimized, native-feeling interactive buttons that bypass common Android "no proper app" errors.

### 1. CTA URL (Open Website)
* **Endpoint:** `POST /api/messages/button/cta-url`
* **Payload:**
  ```json
  {
    "session_id": "your_session_id",
    "recipient": "6281234567890",
    "title": "ZendGo",
    "message": "Click below to visit our site.",
    "display_text": "🌐 Buka Website",
    "url": "https://zendgo.web.id"
  }
  ```

### 2. CTA Call (Phone Dialer)
* **Endpoint:** `POST /api/messages/button/cta-call`
* **Payload:**
  ```json
  {
    "session_id": "your_session_id",
    "recipient": "6281234567890",
    "display_text": "📞 Hubungi CS",
    "phone": "+6281234567890"
  }
  ```

### 3. CTA Copy (Copy Text/Code)
* **Endpoint:** `POST /api/messages/button/cta-copy`
* **Payload:**
  ```json
  {
    "session_id": "your_session_id",
    "recipient": "6281234567890",
    "display_text": "📋 Salin Kode",
    "payload": "PROMO2026"
  }
  ```

### 4. Quick Reply (1-3 Buttons)
* **Endpoint:** `POST /api/messages/button/quick-reply`
* **Payload:**
  ```json
  {
    "session_id": "your_session_id",
    "recipient": "6281234567890",
    "message": "Pilih jawaban Anda:",
    "buttons": [
      {"id": "btn_1", "text": "✅ Ya"},
      {"id": "btn_2", "text": "❌ Tidak"}
    ]
  }
  ```

### 5. Mix Buttons (Legacy/Custom)
* **Endpoint:** `POST /api/messages/button/mix`
* **Payload:** Allows an array of different button types in one message.

---

## 🗄️ Message History (JSONL)

Message history is stored locally using high-performance JSONL (JSON Lines) with memory buffering.

### 1. List History
* **Endpoint:** `GET /api/messages/history`
* **Query Params:** `session_id`, `limit`, `offset`.

### 2. Message Detail by ID
Returns the full content and metadata of a specific message.
* **Endpoint:** `GET /api/messages/history/:message_id`

---

## 🪝 Webhooks (Per-Session)

* **Create Webhook:** `POST /api/sessions/:session_id/webhooks`
* **List Webhooks:** `GET /api/sessions/:session_id/webhooks`
* **Delete Webhook:** `DELETE /api/sessions/:session_id/webhooks/:id`
* **Webhook Events (Logs):** `GET /api/sessions/:session_id/webhooks/events`

---

## 📝 Templates (Per-Session)

Manage message templates locally for fast reuse.

* **Create Template:** `POST /api/sessions/:session_id/templates`
* **List Templates:** `GET /api/sessions/:session_id/templates`
* **Render Template:** `POST /api/sessions/:session_id/templates/:id/render`
  *(Replaces variables like {{name}} with provided data).*
