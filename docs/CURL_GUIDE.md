# ZendGo WhatsApp Gateway - Complete CURL Guide

Panduan lengkap menggunakan CURL untuk ZendGo WhatsApp Gateway API.

---

## 📋 Table of Contents

1. [Setup & Authentication](#setup--authentication)
2. [API Key Management](#api-key-management)
3. [Session Management](#session-management)
4. [Send Messages](#send-messages)
5. [Message History](#message-history)
6. [Utility Endpoints](#utility-endpoints)
7. [Complete Workflow Examples](#complete-workflow-examples)

---

## Setup & Authentication

### Base URL
```
http://localhost:3000
```

### API Key Header
Semua endpoint (kecuali create API key) memerlukan header:
```bash
X-API-Key: your_api_key
```

atau

```bash
Authorization: Bearer your_api_key
```

### Set Environment Variables (Recommended)
```bash
# Set API Key
export ZENDGO_API_KEY="zendgo_cc49c7c58142a7d5841aea1173e8a6a3480a6742f112ea4b87130c2fb726ea07"

# Set Session ID
export ZENDGO_SESSION_ID="6289526974458_1773459297"

# Set recipient number
export RECIPIENT="62895416602000"
```

---

## API Key Management

### 1. Create API Key

**Endpoint:** `POST /api/keys`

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

### 2. List All API Keys

**Endpoint:** `GET /api/keys`

```bash
curl -X GET http://localhost:3000/api/keys
```

**With User Filter:**
```bash
curl -X GET "http://localhost:3000/api/keys?user_id=user123"
```

---

### 3. Get API Key Details

**Endpoint:** `GET /api/keys/:key`

```bash
curl -X GET http://localhost:3000/api/keys/zendgo_your_api_key
```

---

### 4. Update API Key

**Endpoint:** `PUT /api/keys/:key`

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

### 5. Revoke API Key (Soft Delete)

**Endpoint:** `DELETE /api/keys/:key`

```bash
curl -X DELETE http://localhost:3000/api/keys/zendgo_your_api_key
```

---

### 6. Delete API Key Permanently

**Endpoint:** `DELETE /api/keys/:key/permanent`

```bash
curl -X DELETE http://localhost:3000/api/keys/zendgo_your_api_key/permanent
```

---

## Session Management

### 1. Create Session

**Endpoint:** `POST /api/sessions`

```bash
curl -X POST http://localhost:3000/api/sessions \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $ZENDGO_API_KEY" \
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

**Endpoint:** `POST /api/sessions/:session_id/pair`

```bash
curl -X POST http://localhost:3000/api/sessions/6281234567890_1773456789/pair \
  -H "X-API-Key: $ZENDGO_API_KEY"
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

**Endpoint:** `GET /api/sessions/:session_id`

```bash
curl -X GET http://localhost:3000/api/sessions/6281234567890_1773456789 \
  -H "X-API-Key: $ZENDGO_API_KEY"
```

---

### 4. Get Session Connection Status

**Endpoint:** `GET /api/sessions/:session_id/status`

```bash
curl -X GET http://localhost:3000/api/sessions/6281234567890_1773456789/status \
  -H "X-API-Key: $ZENDGO_API_KEY"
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

### 5. List All Sessions

**Endpoint:** `GET /api/sessions`

```bash
curl -X GET http://localhost:3000/api/sessions \
  -H "X-API-Key: $ZENDGO_API_KEY"
```

---

### 6. Disconnect Session

**Endpoint:** `POST /api/sessions/:session_id/disconnect`

```bash
curl -X POST http://localhost:3000/api/sessions/6281234567890_1773456789/disconnect \
  -H "X-API-Key: $ZENDGO_API_KEY"
```

---

### 7. Delete Session

**Endpoint:** `DELETE /api/sessions/:session_id`

```bash
curl -X DELETE http://localhost:3000/api/sessions/6281234567890_1773456789 \
  -H "X-API-Key: $ZENDGO_API_KEY"
```

---

## Send Messages

### 1. Send Text Message

**Endpoint:** `POST /api/messages/text`

```bash
curl -X POST http://localhost:3000/api/messages/text \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $ZENDGO_API_KEY" \
  -d '{
    "session_id": "'$ZENDGO_SESSION_ID'",
    "recipient": "62895416602000",
    "message": "Hello from ZendGo WhatsApp Gateway!"
  }'
```

**Response:**
```json
{
  "success": true,
  "data": {
    "message_id": "3EB0XXXXXXXXXXXX",
    "recipient": "62895416602000",
    "type": "text"
  },
  "message": "Message sent successfully"
}
```

---

### 2. Send Image Message

**Endpoint:** `POST /api/messages/image`

```bash
curl -X POST http://localhost:3000/api/messages/image \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $ZENDGO_API_KEY" \
  -d '{
    "session_id": "'$ZENDGO_SESSION_ID'",
    "recipient": "62895416602000",
    "image_url": "https://example.com/image.jpg",
    "caption": "Check this image!"
  }'
```

---

### 3. Send Video Message

**Endpoint:** `POST /api/messages/video`

```bash
curl -X POST http://localhost:3000/api/messages/video \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $ZENDGO_API_KEY" \
  -d '{
    "session_id": "'$ZENDGO_SESSION_ID'",
    "recipient": "62895416602000",
    "video_url": "https://example.com/video.mp4",
    "caption": "Watch this video!"
  }'
```

---

### 4. Send Document Message

**Endpoint:** `POST /api/messages/document`

```bash
curl -X POST http://localhost:3000/api/messages/document \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $ZENDGO_API_KEY" \
  -d '{
    "session_id": "'$ZENDGO_SESSION_ID'",
    "recipient": "62895416602000",
    "document_url": "https://example.com/document.pdf",
    "caption": "Here is the document",
    "file_name": "document.pdf"
  }'
```

---

### 5. Send Audio Message

**Endpoint:** `POST /api/messages/audio`

```bash
curl -X POST http://localhost:3000/api/messages/audio \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $ZENDGO_API_KEY" \
  -d '{
    "session_id": "'$ZENDGO_SESSION_ID'",
    "recipient": "62895416602000",
    "audio_url": "https://example.com/audio.mp3",
    "caption": "Listen to this!"
  }'
```

---

### 6. Send Location Message

**Endpoint:** `POST /api/messages/location`

```bash
curl -X POST http://localhost:3000/api/messages/location \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $ZENDGO_API_KEY" \
  -d '{
    "session_id": "'$ZENDGO_SESSION_ID'",
    "recipient": "62895416602000",
    "latitude": -6.2088,
    "longitude": 106.8456,
    "name": "Jakarta",
    "address": "Jakarta, Indonesia"
  }'
```

---

### 7. Send Contact Message (VCard)

**Endpoint:** `POST /api/messages/contact`

```bash
curl -X POST http://localhost:3000/api/messages/contact \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $ZENDGO_API_KEY" \
  -d '{
    "session_id": "'$ZENDGO_SESSION_ID'",
    "recipient": "62895416602000",
    "display_name": "John Doe",
    "vcard": "BEGIN:VCARD\nVERSION:3.0\nFN:John Doe\nTEL;TYPE=CELL:+6281234567890\nEND:VCARD"
  }'
```

---

### 8. Send CTA Button Message

**Endpoint:** `POST /api/messages/cta-button`

```bash
curl -X POST http://localhost:3000/api/messages/cta-button \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $ZENDGO_API_KEY" \
  -d '{
    "session_id": "'$ZENDGO_SESSION_ID'",
    "recipient": "62895416602000",
    "title": "🎉 ZendGo WhatsApp Gateway",
    "message": "Test CTA Button message with interactive buttons",
    "footer": "Button Test",
    "buttons": [
      {
        "id": "btn1",
        "text": "🌐 Visit Website",
        "type": "cta_url",
        "url": "https://zendgo.web.id"
      },
      {
        "id": "btn2",
        "text": "📞 Call Support",
        "type": "call",
        "phone": "6281234567890"
      },
      {
        "id": "btn3",
        "text": "📋 More Info",
        "type": "quick_reply",
        "payload": "INFO"
      }
    ]
  }'
```

**Button Types:**
- `cta_url` - Button dengan URL (requires `url`)
- `call` - Button telepon (requires `phone`)
- `quick_reply` - Button quick reply (requires `payload`)
- `copy_code` - Button copy code (requires `payload`)

**Note:** Maksimal 3 buttons per pesan.

---

### 9. Send List Message

**Endpoint:** `POST /api/messages/list`

```bash
curl -X POST http://localhost:3000/api/messages/list \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $ZENDGO_API_KEY" \
  -d '{
    "session_id": "'$ZENDGO_SESSION_ID'",
    "recipient": "62895416602000",
    "title": "Product Catalog",
    "footer": "Choose your product",
    "button_text": "View Products",
    "sections": [
      {
        "title": "📱 Electronics",
        "rows": [
          {
            "id": "phone_001",
            "title": "Smartphone XYZ",
            "description": "Latest smartphone with AI camera"
          },
          {
            "id": "laptop_001",
            "title": "Laptop Pro",
            "description": "High performance laptop"
          }
        ]
      },
      {
        "title": "👕 Fashion",
        "rows": [
          {
            "id": "shirt_001",
            "title": "Casual Shirt",
            "description": "Comfortable cotton shirt"
          }
        ]
      }
    ]
  }'
```

---

## Message History

### 1. Get All Message History

**Endpoint:** `GET /api/messages/history`

```bash
curl -X GET "http://localhost:3000/api/messages/history?limit=20&offset=0" \
  -H "X-API-Key: $ZENDGO_API_KEY"
```

---

### 2. Get Message History by Session

```bash
curl -X GET "http://localhost:3000/api/messages/history?session_id='$ZENDGO_SESSION_ID'&limit=10" \
  -H "X-API-Key: $ZENDGO_API_KEY"
```

---

### 3. Get Message History by Recipient

```bash
curl -X GET "http://localhost:3000/api/messages/history?recipient=628954&message_type=text" \
  -H "X-API-Key: $ZENDGO_API_KEY"
```

---

### 4. Get Message History by Status

```bash
# Get sent messages
curl -X GET "http://localhost:3000/api/messages/history?status=sent&limit=10" \
  -H "X-API-Key: $ZENDGO_API_KEY"

# Get failed messages
curl -X GET "http://localhost:3000/api/messages/history?status=failed&limit=10" \
  -H "X-API-Key: $ZENDGO_API_KEY"
```

---

### 5. Get Message History by Type

```bash
# Text messages only
curl -X GET "http://localhost:3000/api/messages/history?message_type=text&limit=10" \
  -H "X-API-Key: $ZENDGO_API_KEY"

# Image messages only
curl -X GET "http://localhost:3000/api/messages/history?message_type=image&limit=10" \
  -H "X-API-Key: $ZENDGO_API_KEY"
```

---

### 6. Get Message Detail by ID

**Endpoint:** `GET /api/messages/history/:id`

```bash
curl -X GET http://localhost:3000/api/messages/history/16 \
  -H "X-API-Key: $ZENDGO_API_KEY"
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
    "content": "Test message",
    "message_id": "3EB0XXXXXXXXXXXX",
    "status": "sent",
    "footer": "Powered by zendgo.web.id",
    "metadata": {
      "character_count": 12
    },
    "retry_count": 0,
    "created_at": "2026-03-14T03:51:06Z"
  }
}
```

---

### 7. Get Message History with Pagination

```bash
# Page 1 (limit 10, offset 0)
curl -X GET "http://localhost:3000/api/messages/history?limit=10&offset=0" \
  -H "X-API-Key: $ZENDGO_API_KEY"

# Page 2 (limit 10, offset 10)
curl -X GET "http://localhost:3000/api/messages/history?limit=10&offset=10" \
  -H "X-API-Key: $ZENDGO_API_KEY"
```

---

## Utility Endpoints

### Health Check

**Endpoint:** `GET /health`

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

**Endpoint:** `GET /docs`

```bash
curl -X GET http://localhost:3000/docs
```

---

## Complete Workflow Examples

### Example 1: Complete Setup & Send Message

```bash
#!/bin/bash

# 1. Create API Key
echo "Creating API Key..."
API_RESPONSE=$(curl -s -X POST http://localhost:3000/api/keys \
  -H "Content-Type: application/json" \
  -d '{"name":"My First Key","rate_limit":100}')

API_KEY=$(echo $API_RESPONSE | grep -o '"api_key":"[^"]*' | cut -d'"' -f4)
echo "API Key: $API_KEY"

# 2. Create Session
echo "Creating Session..."
SESSION_RESPONSE=$(curl -s -X POST http://localhost:3000/api/sessions \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{"phone_number":"6281234567890"}')

SESSION_ID=$(echo $SESSION_RESPONSE | grep -o '"session_id":"[^"]*' | cut -d'"' -f4)
echo "Session ID: $SESSION_ID"

# 3. Generate Pairing Code
echo "Generating Pairing Code..."
curl -s -X POST http://localhost:3000/api/sessions/$SESSION_ID/pair \
  -H "X-API-Key: $API_KEY"

echo ""
echo "Please pair the device with the pairing code shown above"
echo "Then wait for connection before sending messages..."
```

---

### Example 2: Send Bulk Messages

```bash
#!/bin/bash

API_KEY="zendgo_your_api_key"
SESSION_ID="6281234567890_1773456789"

# List of recipients
RECIPIENTS=(
  "62895416602000"
  "6281234567890"
  "6289876543210"
)

MESSAGE="Hello from ZendGo! This is a bulk message test."

# Send to each recipient
for RECIPIENT in "${RECIPIENTS[@]}"; do
  echo "Sending to $RECIPIENT..."
  
  RESPONSE=$(curl -s -X POST http://localhost:3000/api/messages/text \
    -H "Content-Type: application/json" \
    -H "X-API-Key: $API_KEY" \
    -d "{
      \"session_id\": \"$SESSION_ID\",
      \"recipient\": \"$RECIPIENT\",
      \"message\": \"$MESSAGE\"
    }")
  
  STATUS=$(echo $RESPONSE | grep -o '"success":true')
  
  if [ "$STATUS" == '"success":true' ]; then
    MESSAGE_ID=$(echo $RESPONSE | grep -o '"message_id":"[^"]*' | cut -d'"' -f4)
    echo "✅ Sent to $RECIPIENT (Message ID: $MESSAGE_ID)"
  else
    echo "❌ Failed to send to $RECIPIENT"
    echo "Response: $RESPONSE"
  fi
  
  # Delay to avoid rate limiting
  sleep 1
done

echo ""
echo "Bulk message sending completed!"
```

---

### Example 3: Send CTA Button to Multiple Recipients

```bash
#!/bin/bash

API_KEY="zendgo_your_api_key"
SESSION_ID="6281234567890_1773456789"

RECIPIENTS=("62895416602000" "6281234567890")

for RECIPIENT in "${RECIPIENTS[@]}"; do
  echo "Sending CTA Button to $RECIPIENT..."
  
  curl -s -X POST http://localhost:3000/api/messages/cta-button \
    -H "Content-Type: application/json" \
    -H "X-API-Key: $API_KEY" \
    -d "{
      \"session_id\": \"$SESSION_ID\",
      \"recipient\": \"$RECIPIENT\",
      \"title\": \"🎉 Special Offer\",
      \"message\": \"Get 50% discount on all products!\",
      \"footer\": \"Limited time offer\",
      \"buttons\": [
        {
          \"id\": \"btn1\",
          \"text\": \"🛒 Shop Now\",
          \"type\": \"cta_url\",
          \"url\": \"https://shop.example.com\"
        },
        {
          \"id\": \"btn2\",
          \"text\": \"📞 Contact Us\",
          \"type\": \"call\",
          \"phone\": \"6281234567890\"
        }
      ]
    }"
  
  echo ""
  sleep 2
done

echo "CTA Button messages sent!"
```

---

### Example 4: Check Message Delivery Status

```bash
#!/bin/bash

API_KEY="zendgo_your_api_key"
MESSAGE_ID="16"  # Message log ID

echo "Checking message status..."

curl -s -X GET http://localhost:3000/api/messages/history/$MESSAGE_ID \
  -H "X-API-Key: $API_KEY" | python3 -m json.tool
```

---

## Phone Number Format

**IMPORTANT:** Semua nomor telepon harus dalam format internasional:

✅ **Correct:**
- `6281234567890` (Indonesia)
- `12025551234` (USA)
- `447911123456` (UK)

❌ **Wrong:**
- `+6281234567890` (no + prefix)
- `081234567890` (must include country code)
- `+62 (812) 3456-7890` (no spaces or special characters)

---

## Error Handling

### Common Errors

**400 Bad Request:**
```json
{
  "success": false,
  "error": "Invalid request",
  "message": "Key: 'TextMessageRequest.Message' Error:Field validation for 'Message' failed on the 'required' tag"
}
```
**Fix:** Check required fields in request body.

---

**401 Unauthorized:**
```json
{
  "success": false,
  "error": "Invalid API key",
  "message": "The provided API key is not valid or has been revoked"
}
```
**Fix:** Check API key in header.

---

**429 Too Many Requests:**
```json
{
  "success": false,
  "error": "Rate limit exceeded",
  "message": "You have exceeded your rate limit. Please try again later.",
  "retry_after": 3600
}
```
**Fix:** Wait for retry_after seconds or increase rate limit.

---

**500 Internal Server Error:**
```json
{
  "success": false,
  "error": "Failed to send message",
  "message": "session is not paired"
}
```
**Fix:** Check session status and pair if needed.

---

## Tips & Best Practices

1. **Always check session status** before sending messages
2. **Use environment variables** for API key and session ID
3. **Implement retry logic** for failed messages
4. **Respect rate limits** to avoid being blocked
5. **Log message IDs** for tracking delivery status
6. **Use pagination** when retrieving message history
7. **Test with small batches** before sending bulk messages

---

## Support

For more information, visit:
- **Website:** https://zendgo.web.id
- **Documentation:** `GET /docs`
- **API Docs:** `/docs/API.md`

---

**Version:** 1.0.0  
**Last Updated:** March 14, 2026  
**Powered by:** zendgo.web.id
