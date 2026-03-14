# ZendGo WhatsApp Gateway - Curl Examples

Kumpulan contoh curl command untuk semua endpoint API ZendGo.

## Setup

Ganti `YOUR_API_KEY` dengan API key Anda yang sebenarnya.

```bash
export API_KEY="zendgo_your_actual_api_key_here"
```

---

## API Key Management

### 1. Create API Key

```bash
curl -X POST http://localhost:3000/api/keys \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Production Key",
    "user_id": "user123",
    "rate_limit": 1000,
    "rate_window": 3600
  }'
```

**Response:**
```json
{
  "success": true,
  "data": {
    "api_key": "zendgo_xxxxx...",
    "name": "Production Key",
    "rate_limit": 1000,
    "is_active": true
  },
  "message": "API key created successfully"
}
```

---

### 2. List API Keys

```bash
curl -X GET "http://localhost:3000/api/keys?user_id=user123"
```

---

### 3. Get API Key Details

```bash
curl -X GET http://localhost:3000/api/keys/zendgo_your_api_key
```

---

### 4. Update API Key

```bash
curl -X PUT http://localhost:3000/api/keys/zendgo_your_api_key \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Updated Key Name",
    "rate_limit": 2000,
    "rate_window": 7200
  }'
```

---

### 5. Revoke API Key

```bash
curl -X DELETE http://localhost:3000/api/keys/zendgo_your_api_key
```

---

### 6. Delete API Key (Permanent)

```bash
curl -X DELETE http://localhost:3000/api/keys/zendgo_your_api_key/permanent
```

---

## Session Management

### 1. Create Session

```bash
curl -X POST http://localhost:3000/api/sessions \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "phone_number": "6281234567890"
  }'
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": 1,
    "session_id": "6281234567890_1773456789",
    "phone_number": "6281234567890",
    "status": "pending"
  },
  "message": "Session created successfully. Use the session_id to generate pairing code."
}
```

---

### 2. Generate Pairing Code

```bash
curl -X POST http://localhost:3000/api/sessions/6281234567890_1773456789/pair \
  -H "X-API-Key: $API_KEY"
```

**Response:**
```json
{
  "success": true,
  "data": {
    "session_id": "6281234567890_1773456789",
    "pairing_code": "ABCD-1234",
    "expires_in": 900
  },
  "message": "Pairing code generated successfully",
  "instructions": [
    "Open WhatsApp Web on your phone",
    "Go to Settings > Linked Devices",
    "Tap 'Link a Device'",
    "Enter the pairing code when prompted"
  ]
}
```

---

### 3. Get Session Details

```bash
curl -X GET http://localhost:3000/api/sessions/6281234567890_1773456789 \
  -H "X-API-Key: $API_KEY"
```

---

### 4. Get Session Status

```bash
curl -X GET http://localhost:3000/api/sessions/6281234567890_1773456789/status \
  -H "X-API-Key: $API_KEY"
```

**Response:**
```json
{
  "success": true,
  "data": {
    "session_id": "6281234567890_1773456789",
    "is_connected": true,
    "status": "connected",
    "checked_at": "2026-03-14T03:15:00Z"
  }
}
```

---

### 5. List Sessions

```bash
curl -X GET http://localhost:3000/api/sessions \
  -H "X-API-Key: $API_KEY"
```

---

### 6. Disconnect Session

```bash
curl -X POST http://localhost:3000/api/sessions/6281234567890_1773456789/disconnect \
  -H "X-API-Key: $API_KEY"
```

---

### 7. Delete Session

```bash
curl -X DELETE http://localhost:3000/api/sessions/6281234567890_1773456789 \
  -H "X-API-Key: $API_KEY"
```

---

## Send Messages

### 1. Send Text Message

```bash
curl -X POST http://localhost:3000/api/messages/text \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "message": "Hello from ZendGo!"
  }'
```

**Response:**
```json
{
  "success": true,
  "data": {
    "message_id": "3EB0XXXXXXXXXXXX",
    "recipient": "6289876543210",
    "type": "text"
  },
  "message": "Message sent successfully"
}
```

---

### 2. Send Image Message

```bash
curl -X POST http://localhost:3000/api/messages/image \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "image_url": "https://example.com/image.jpg",
    "caption": "Check this image!"
  }'
```

---

### 3. Send Video Message

```bash
curl -X POST http://localhost:3000/api/messages/video \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "video_url": "https://example.com/video.mp4",
    "caption": "Watch this video!"
  }'
```

---

### 4. Send Document Message

```bash
curl -X POST http://localhost:3000/api/messages/document \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "document_url": "https://example.com/document.pdf",
    "caption": "Here is the document",
    "file_name": "document.pdf"
  }'
```

---

### 5. Send Audio Message

```bash
curl -X POST http://localhost:3000/api/messages/audio \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "audio_url": "https://example.com/audio.mp3",
    "caption": "Listen to this!"
  }'
```

---

### 6. Send Location Message

```bash
curl -X POST http://localhost:3000/api/messages/location \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "latitude": -6.2088,
    "longitude": 106.8456,
    "name": "Jakarta",
    "address": "Jakarta, Indonesia"
  }'
```

---

### 7. Send Contact Message

```bash
curl -X POST http://localhost:3000/api/messages/contact \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "display_name": "John Doe",
    "vcard": "BEGIN:VCARD\nVERSION:3.0\nFN:John Doe\nTEL;TYPE=CELL:+6281234567890\nEND:VCARD"
  }'
```

---

## Message History

### 1. Get Message History (All Messages)

```bash
curl -X GET "http://localhost:3000/api/messages/history?limit=20&offset=0" \
  -H "X-API-Key: $API_KEY"
```

---

### 2. Get Message History (Filtered by Session)

```bash
curl -X GET "http://localhost:3000/api/messages/history?session_id=6281234567890_1773456789&limit=10" \
  -H "X-API-Key: $API_KEY"
```

---

### 3. Get Message History (Filtered by Recipient)

```bash
curl -X GET "http://localhost:3000/api/messages/history?recipient=628987&message_type=text" \
  -H "X-API-Key: $API_KEY"
```

---

### 4. Get Message History (Filtered by Status)

```bash
curl -X GET "http://localhost:3000/api/messages/history?status=sent&limit=10" \
  -H "X-API-Key: $API_KEY"
```

---

### 5. Get Message Detail by ID

```bash
curl -X GET http://localhost:3000/api/messages/history/16 \
  -H "X-API-Key: $API_KEY"
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": 16,
    "api_key": "zendgo_xxxxx...",
    "session_id": "6289526974458_1773459297",
    "recipient": "62895416602000",
    "message_type": "text",
    "content": "Test message with history",
    "message_id": "3EB0XXXXXXXXXXXX",
    "status": "sent",
    "footer": "Powered by zendgo.web.id",
    "metadata": {
      "character_count": 25,
      "footer": "Powered by zendgo.web.id"
    },
    "retry_count": 0,
    "created_at": "2026-03-14T03:51:06Z"
  }
}
```

---

### 6. Get Message History with Pagination

```bash
curl -X GET "http://localhost:3000/api/messages/history?limit=10&offset=20" \
  -H "X-API-Key: $API_KEY"
```

---

## Utility Endpoints

### Health Check

```bash
curl -X GET http://localhost:3000/health
```

**Response:**
```json
{
  "status": "healthy",
  "service": "ZendGo WhatsApp Gateway",
  "version": "1.0.0"
}
```

---

### API Documentation

```bash
curl -X GET http://localhost:3000/docs
```

**Response:**
```json
{
  "success": true,
  "service": "ZendGo WhatsApp Gateway",
  "version": "1.0.0",
  "documentation": {
    "endpoints": {
      "health": "GET /health",
      "docs": "GET /docs",
      "apiKeys": {...},
      "sessions": {...},
      "messages": {...},
      "history": {...}
    },
    "authentication": "Include API key in X-API-Key header...",
    "footer": "Powered by zendgo.web.id"
  }
}
```

---

## Complete Workflow Example

```bash
# 1. Create API Key
API_KEY=$(curl -X POST http://localhost:3000/api/keys \
  -H "Content-Type: application/json" \
  -d '{"name":"Test Key"}' | jq -r '.data.api_key')

echo "API Key: $API_KEY"

# 2. Create Session
SESSION_ID=$(curl -X POST http://localhost:3000/api/sessions \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{"phone_number":"6281234567890"}' | jq -r '.data.session_id')

echo "Session ID: $SESSION_ID"

# 3. Generate Pairing Code
curl -X POST http://localhost:3000/api/sessions/$SESSION_ID/pair \
  -H "X-API-Key: $API_KEY"

# 4. Wait for pairing, then send message
curl -X POST http://localhost:3000/api/messages/text \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "session_id": "'$SESSION_ID'",
    "recipient": "6289876543210",
    "message": "Hello from ZendGo!"
  }'

# 5. Check message history
curl -X GET "http://localhost:3000/api/messages/history?session_id=$SESSION_ID" \
  -H "X-API-Key: $API_KEY"
```

---

## Notes

1. **Phone Number Format**: Gunakan format internasional tanpa tanda +, -, (), atau spasi
   - ✅ `6281234567890`
   - ❌ `+6281234567890`
   - ❌ `081234567890`

2. **Footer Otomatis**: Semua pesan akan otomatis menambahkan footer:
   ```
   └─ Powered by zendgo.web.id
   ```

3. **Rate Limiting**: Default 100 requests per jam per API key

4. **Session Persistence**: Session tetap tersimpan di database meskipun server restart

---

**Version:** 1.0.0  
**Last Updated:** March 14, 2026  
**Website:** zendgo.web.id
