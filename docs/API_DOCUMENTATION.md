# ZendGo Enterprise WhatsApp Gateway - API Documentation 🚀

Welcome to the comprehensive API documentation for **ZendGo**. This gateway is designed for high-performance, multi-session WhatsApp management using a "Local-First" hybrid architecture.

---

## 📑 Table of Contents
1. [Authentication](#-authentication)
2. [Session Management](#-session-management)
3. [Standard Messaging](#-standard-messaging)
4. [Interactive Buttons (Native Flow)](#-interactive-buttons-native-flow)
5. [Message History & Logs](#-message-history--logs)
6. [Webhooks (Per-Session)](#-webhooks-per-session)
7. [Message Templates (Per-Session)](#-message-templates-per-session)
8. [Security & Performance](#-security--performance)
9. [Health & Metrics](#-health--metrics)
10. [Error Handling](#-error-handling)

---

## 🔒 Authentication

### 1. User Authentication
Used for all messaging, session, and webhook operations. Pass your API Key in the `Authorization` header.
*   **Header**: `Authorization: Bearer <your_api_key>`
*   **Legacy Header**: `X-API-Key: <your_api_key>`

### 2. Admin Authentication
Required ONLY for managing API Keys (`/api/keys`). Access is granted if **either** condition is met:
*   **Admin Key**: `X-admin-key: AtharsNajing2$`
*   **IP Whitelist**: Request originates from a whitelisted IP address.

---

## 📱 Session Management

ZendGo allows you to manage multiple WhatsApp numbers. Each number is a **Session**.

### List All Sessions
*   **GET** `/api/sessions`
*   **Description**: Returns all sessions associated with your API key.

### Create New Session
*   **POST** `/api/sessions`
*   **Payload**:
    ```json
    {
      "phone_number": "6281234567890",
      "session_id": "optional_custom_id"
    }
    ```

### Generate Pairing Code (Login)
*   **POST** `/api/sessions/:session_id/pair`
*   **Description**: Generates an 8-character code to link your phone via WhatsApp Web (Settings > Linked Devices).

### Get Session Status
*   **GET** `/api/sessions/:session_id/status`
*   **Response**: `{"status": "connected", "is_connected": true, ...}`

### Disconnect/Logout
*   **POST** `/api/sessions/:session_id/disconnect`

### Delete Session
*   **DELETE** `/api/sessions/:session_id`
*   **Description**: Permanently removes the session and its local databases.

---

## ✉️ Standard Messaging

Target `recipient` should be in international format without the `+` sign (e.g., `62812...`).

### Send Text Message
*   **POST** `/api/messages/text`
*   **Payload**:
    ```json
    {
      "session_id": "sid_123",
      "recipient": "6281234567890",
      "message": "Hello World!"
    }
    ```

### Send Image / Video / Audio / Document
*   **POST** `/api/messages/image` | `/video` | `/audio` | `/document`
*   **Payload**:
    ```json
    {
      "session_id": "sid_123",
      "recipient": "6281234567890",
      "image_url": "https://site.com/file.jpg",
      "caption": "Optional caption",
      "file_name": "required_for_document.pdf"
    }
    ```
*   **Limits**: 5MB for Images, 16MB for others.

### Send Location
*   **POST** `/api/messages/location`
*   **Payload**:
    ```json
    { "latitude": -6.2, "longitude": 106.8, "name": "Jakarta", "address": "Indonesia" }
    ```

### Send Contact (VCard)
*   **POST** `/api/messages/contact`
*   **Payload**:
    ```json
    { "display_name": "John Doe", "vcard": "BEGIN:VCARD..." }
    ```

---

## 🖱️ Interactive Buttons (Native Flow)

ZendGo uses **Native Flow** technology to ensure buttons are clickable on Android and iOS without "no proper app" errors.

### 1. CTA URL (Link)
*   **POST** `/api/messages/button/cta-url`
*   **Payload**:
    ```json
    {
      "session_id": "sid_123",
      "recipient": "62812...",
      "title": "Header",
      "message": "Body text",
      "display_text": "🌐 Visit Website",
      "url": "https://zendgo.web.id"
    }
    ```

### 2. CTA Call (Dialer)
*   **POST** `/api/messages/button/cta-call`
*   **Payload**:
    ```json
    { "display_text": "📞 Call Us", "phone": "+62812345" }
    ```

### 3. CTA Copy (Clipboard)
*   **POST** `/api/messages/button/cta-copy`
*   **Payload**:
    ```json
    { "display_text": "📋 Copy Code", "payload": "PROMO2026" }
    ```

### 4. Quick Reply (1-3 Buttons)
*   **POST** `/api/messages/button/quick-reply`
*   **Payload**:
    ```json
    {
      "message": "Are you sure?",
      "buttons": [
        {"id": "yes", "text": "✅ Yes"},
        {"id": "no", "text": "❌ No"}
      ]
    }
    ```

### 5. Mix/Legacy Buttons
*   **POST** `/api/messages/button/mix`
*   **Description**: Allows sending an array of mixed button types in a single message.

---

## 🗄️ Message History & Logs

Powered by a high-performance **JSONL (JSON Lines)** backend with memory buffering.

### List Message History
*   **GET** `/api/messages/history`
*   **Params**: `session_id` (optional), `limit` (default 50), `offset`.
*   **Description**: Aggregates history from all sessions or filters by a specific one.

### Get Specific Message Detail
*   **GET** `/api/messages/history/:message_id`
*   **Description**: Returns full JSON data for a single message ID (e.g., `3EB0...`).

### Audit Logs
*   **GET** `/api/audit/logs`
*   **Description**: Track administrative actions and API usage.

---

## 🪝 Webhooks (Per-Session)

Manage webhooks independently for each WhatsApp number.

### Register Webhook
*   **POST** `/api/sessions/:session_id/webhooks`
*   **Payload**:
    ```json
    {
      "url": "https://your-api.com/callback",
      "events": ["message.received", "message.sent"],
      "secret": "your_verification_secret"
    }
    ```

### Webhook Events (Logs)
*   **GET** `/api/sessions/:session_id/webhooks/events`
*   **Description**: See the status of every webhook delivery attempt.

---

## 📝 Message Templates (Per-Session)

Store and reuse complex messages.

### Create Template
*   **POST** `/api/sessions/:session_id/templates`
*   **Payload**: `{ "name": "welcome", "content": "Hello {{name}}!" }`

### Render and Send
*   **POST** `/api/sessions/:session_id/templates/:id/render`
*   **Payload**: `{ "variables": { "name": "Alice" }, "recipient": "628..." }`

---

## ⚡ Security & Performance

*   **Granular Locking**: Senders are processed in parallel per-session. No global bottleneck.
*   **Micro-Batching**: Logs are written to disk every 2 seconds to reduce I/O.
*   **Rate Limiting**: Standard limit is 100 requests per hour (adjustable per API Key).
*   **IP Whitelisting**: Can be enforced via the `Admin Security Middleware`.

---

## 🩺 Health & Metrics

*   **Liveness**: `GET /health` | `/ready` | `/live`
*   **Service Stats**: `GET /stats` (Memory usage, connected sessions, uptime).
*   **Prometheus**: Metrics available at `:9090/metrics`.

---

## ❌ Error Handling

All errors follow this standard format:
```json
{
  "success": false,
  "error": "Short Error Code",
  "message": "Detailed explanation of what went wrong"
}
```
**Common Codes:**
*   `400`: Invalid Payload / Missing Fields.
*   `401`: Missing or Invalid API Key.
*   `403`: Access Denied (IP not whitelisted).
*   `404`: Session or Resource not found.
*   `429`: Rate Limit Exceeded.
*   `500`: Internal WhatsApp/Server error.
