# ZendGo Enterprise WhatsApp Gateway - Complete API Reference 🚀

Welcome to the definitive guide for **ZendGo**. This gateway is a high-performance, enterprise-grade solution for managing multiple WhatsApp sessions simultaneously.

## 📌 Base URL
All API requests should be made to:
`http://your-server-ip:9213/api`

---

## 🔒 Authentication

### 1. User Authentication (Standard API)
Used for messaging, sessions, and webhook operations. Pass your API Key in the `Authorization` header.
*   **Header**: `Authorization: Bearer <your_api_key>`
*   **Legacy Header**: `X-API-Key: <your_api_key>`

### 2. Admin Authentication (Key Management)
Required ONLY for managing API Keys (`/keys`).
*   **Method A (Header)**: `X-admin-key: AtharsNajing2$`
*   **Method B (Whitelist)**: Request from a whitelisted IP.

---

## 📱 Session Management

### 1. Create New Session
Registers a new WhatsApp number. The `phone_number` is optional if you intend to use QR code pairing.
*   **POST** `/sessions`
*   **cURL Example**:
    ```bash
    curl -X POST http://localhost:9213/api/sessions \
    -H "Authorization: Bearer YOUR_API_KEY" \
    -H "Content-Type: application/json" \
    -d '{
      "phone_number": "6281234567890",
      "session_id": "session_custom_01"
    }'
    ```

### 2. Generate Pairing Code
Generates an 8-character code to link your phone.
*(Note: Requires a `phone_number` to be provided during Session Creation).*
*   **POST** `/sessions/:session_id/pair`
*   **cURL Example**:
    ```bash
    curl -X POST http://localhost:9213/api/sessions/session_custom_01/pair \
    -H "Authorization: Bearer YOUR_API_KEY"
    ```

### 3. Generate QR Pairing Code
Generates a raw string that can be rendered into a QR code to link your phone.
*   **POST** `/sessions/:session_id/pair/qr`
*   **cURL Example**:
    ```bash
    curl -X POST http://localhost:9213/api/sessions/session_custom_01/pair/qr \
    -H "Authorization: Bearer YOUR_API_KEY"
    ```

### 4. List All Sessions
*   **GET** `/sessions`
*   **cURL Example**:
    ```bash
    curl -G http://localhost:9213/api/sessions \
    -H "Authorization: Bearer YOUR_API_KEY"
    ```

### 5. Check Session Status
*   **GET** `/sessions/:session_id/status`
*   **cURL Example**:
    ```bash
    curl http://localhost:9213/api/sessions/session_custom_01/status \
    -H "Authorization: Bearer YOUR_API_KEY"
    ```

### 6. Disconnect/Logout Session
*   **POST** `/sessions/:session_id/disconnect`
*   **cURL Example**:
    ```bash
    curl -X POST http://localhost:9213/api/sessions/session_custom_01/disconnect \
    -H "Authorization: Bearer YOUR_API_KEY"
    ```

---

## ✉️ Standard Messaging

### 1. Send Text Message
*   **POST** `/messages/text`
*   **cURL Example**:
    ```bash
    curl -X POST http://localhost:9213/api/messages/text \
    -H "Authorization: Bearer YOUR_API_KEY" \
    -H "Content-Type: application/json" \
    -d '{
      "session_id": "sid_01",
      "recipient": "6281234567890",
      "message": "Hello! This is a test message from ZendGo."
    }'
    ```

### 2. Send Image
*   **POST** `/messages/image`
*   **cURL Example**:
    ```bash
    curl -X POST http://localhost:9213/api/messages/image \
    -H "Authorization: Bearer YOUR_API_KEY" \
    -H "Content-Type: application/json" \
    -d '{
      "session_id": "sid_01",
      "recipient": "6281234567890",
      "image_url": "https://example.com/photo.jpg",
      "caption": "Check out this image!"
    }'
    ```
    *(Limit: 5MB)*

### 3. Send Video
*   **POST** `/messages/video`
*   **cURL Example**:
    ```bash
    curl -X POST http://localhost:9213/api/messages/video \
    -H "Authorization: Bearer YOUR_API_KEY" \
    -H "Content-Type: application/json" \
    -d '{
      "session_id": "sid_01",
      "recipient": "6281234567890",
      "video_url": "https://example.com/video.mp4",
      "caption": "Check out this video!"
    }'
    ```
    *(Limit: 16MB)*

### 4. Send Document
*   **POST** `/messages/document`
*   **cURL Example**:
    ```bash
    curl -X POST http://localhost:9213/api/messages/document \
    -H "Authorization: Bearer YOUR_API_KEY" \
    -H "Content-Type: application/json" \
    -d '{
      "session_id": "sid_01",
      "recipient": "6281234567890",
      "document_url": "https://example.com/report.pdf",
      "file_name": "Monthly_Report.pdf",
      "caption": "Here is the report you requested."
    }'
    ```
    *(Limit: 16MB)*

### 5. Send Location
*   **POST** `/messages/location`
*   **cURL Example**:
    ```bash
    curl -X POST http://localhost:9213/api/messages/location \
    -H "Authorization: Bearer YOUR_API_KEY" \
    -H "Content-Type: application/json" \
    -d '{
      "session_id": "sid_01",
      "recipient": "6281234567890",
      "latitude": -6.2088,
      "longitude": 106.8456,
      "name": "ZendGo HQ",
      "address": "Jakarta, Indonesia"
    }'
    ```

---

## 🖱️ Interactive Buttons (Native Flow)

ZendGo's button endpoints are optimized to trigger OS-level intents (Browser, Dialer, Clipboard) reliably.

### 1. CTA URL (Open Link)
*   **POST** `/messages/button/cta-url`
*   **cURL Example**:
    ```bash
    curl -X POST http://localhost:9213/api/messages/button/cta-url \
    -H "Authorization: Bearer YOUR_API_KEY" \
    -H "Content-Type: application/json" \
    -d '{
      "session_id": "sid_01",
      "recipient": "6281234567890",
      "title": "Visit Site",
      "message": "Click below to visit our official website.",
      "display_text": "🌐 Open Website",
      "url": "https://zendgo.web.id"
    }'
    ```

### 2. CTA Call (Phone Dialer)
*   **POST** `/messages/button/cta-call`
*   **cURL Example**:
    ```bash
    curl -X POST http://localhost:9213/api/messages/button/cta-call \
    -H "Authorization: Bearer YOUR_API_KEY" \
    -H "Content-Type: application/json" \
    -d '{
      "session_id": "sid_01",
      "recipient": "6281234567890",
      "message": "Call our 24/7 support line.",
      "display_text": "📞 Call Support",
      "phone": "+6281234567890"
    }'
    ```

### 3. CTA Copy (Clipboard)
*   **POST** `/messages/button/cta-copy`
*   **cURL Example**:
    ```bash
    curl -X POST http://localhost:9213/api/messages/button/cta-copy \
    -H "Authorization: Bearer YOUR_API_KEY" \
    -H "Content-Type: application/json" \
    -d '{
      "session_id": "sid_01",
      "recipient": "6281234567890",
      "message": "Use this code at checkout.",
      "display_text": "📋 Copy Promo Code",
      "payload": "ZENDGO_SAVE_50"
    }'
    ```

### 4. Quick Reply (Text Buttons)
*   **POST** `/messages/button/quick-reply`
*   **cURL Example**:
    ```bash
    curl -X POST http://localhost:9213/api/messages/button/quick-reply \
    -H "Authorization: Bearer YOUR_API_KEY" \
    -H "Content-Type: application/json" \
    -d '{
      "session_id": "sid_01",
      "recipient": "6281234567890",
      "message": "How was your experience?",
      "buttons": [
        {"id": "rate_5", "text": "⭐ Excellent"},
        {"id": "rate_3", "text": "😐 Average"},
        {"id": "rate_1", "text": "👎 Poor"}
      ]
    }'
    ```

---

## 🗄️ Message History (High Performance)

History is stored in JSONL format with memory buffering for near-instant retrieval.

### 1. Get Message History
*   **GET** `/messages/history`
*   **Query Params**:
    - `session_id`: (Optional) Filter by session.
    - `limit`: (Optional) Number of records (default 50).
    - `offset`: (Optional) Pagination offset.
*   **cURL Example**:
    ```bash
    curl -G http://localhost:9213/api/messages/history \
    -H "Authorization: Bearer YOUR_API_KEY" \
    -d "limit=10" \
    -d "session_id=sid_01"
    ```

### 2. Get Message Detail by ID
*   **GET** `/messages/history/:message_id`
*   **cURL Example**:
    ```bash
    curl http://localhost:9213/api/messages/history/3EB04FC30F189F250383C2 \
    -H "Authorization: Bearer YOUR_API_KEY"
    ```

---

## 🪝 Webhooks (Per-Session)

Receive incoming messages and status updates at your own URL.

### 1. Register Webhook
*   **POST** `/sessions/:session_id/webhooks`
*   **cURL Example**:
    ```bash
    curl -X POST http://localhost:9213/api/sessions/sid_01/webhooks \
    -H "Authorization: Bearer YOUR_API_KEY" \
    -H "Content-Type: application/json" \
    -d '{
      "url": "https://callback.yoursite.com/webhook",
      "events": ["message.received", "message.sent", "message.delivered", "message.read"],
      "secret": "my_secure_secret"
    }'
    ```

### 2. Get Webhook Delivery Logs
*   **GET** `/sessions/:session_id/webhooks/events`
*   **cURL Example**:
    ```bash
    curl http://localhost:9213/api/sessions/sid_01/webhooks/events \
    -H "Authorization: Bearer YOUR_API_KEY"
    ```

---

## 🔑 API Key Management (Admin Only)

Requires `X-admin-key: AtharsNajing2$`.

### 1. List All API Keys
*   **GET** `/keys`
*   **cURL Example**:
    ```bash
    curl http://localhost:9213/api/keys \
    -H "X-admin-key: AtharsNajing2$"
    ```

### 2. Create API Key
*   **POST** `/keys`
*   **cURL Example**:
    ```bash
    curl -X POST http://localhost:9213/api/keys \
    -H "X-admin-key: AtharsNajing2$" \
    -H "Content-Type: application/json" \
    -d '{
      "name": "Production App",
      "rate_limit": 5000,
      "rate_window": 3600
    }'
    ```

---

## 🩺 System Health & Stats

### 1. Get Service Statistics
*   **GET** `/stats`
*   **cURL Example**:
    ```bash
    curl http://localhost:9213/api/stats -H "Authorization: Bearer YOUR_API_KEY"
    ```
    *(Returns uptime, memory usage, and number of connected sessions).*

### 2. Health Checks
*   `GET /health`: Basic health check.
*   `GET /ready`: Check if the service is ready to accept traffic.
*   `GET /metrics`: Prometheus metrics (available at `:9090/metrics`).

---

## ❌ Standard Error Response
All errors return a 4xx or 500 status code with the following JSON:
```json
{
  "success": false,
  "error": "ERROR_CODE",
  "message": "Human readable explanation"
}
```
