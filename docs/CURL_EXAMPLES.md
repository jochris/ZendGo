# 📡 cURL Examples

Contoh lengkap menggunakan cURL untuk berinteraksi dengan ZendGo API.

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

---

## 📋 Table of Contents

1. [Setup](#setup)
2. [API Key Management](#api-key-management)
3. [Session Management](#session-management)
4. [Send Messages](#send-messages)
5. [Message History](#message-history)
6. [Error Handling](#error-handling)

---

## Setup

### Set Environment Variables

```bash
# Base URL
BASE_URL="http://localhost:3000"

# API Key (replace with your key)
API_KEY="zendgo_xxxxx..."
```

### Helper Function

```bash
# Create API key
create_api_key() {
  curl -X POST "$BASE_URL/api/keys" \
    -H "Content-Type: application/json" \
    -d "{\"name\":\"$1\",\"rate_limit\":${2:-100},\"rate_window\":${3:-3600}}"
}

# Send text message
send_text() {
  curl -X POST "$BASE_URL/api/messages/text" \
    -H "X-API-Key: $API_KEY" \
    -H "Content-Type: application/json" \
    -d "{\"session_id\":\"$1\",\"recipient\":\"$2\",\"message\":\"$3\"}"
}
```

---

## API Key Management

### Create API Key

```bash
curl -X POST http://localhost:3000/api/keys \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Production Key",
    "user_id": "user_123",
    "rate_limit": 1000,
    "rate_window": 3600
  }'
```

**Response**:
```json
{
  "success": true,
  "data": {
    "api_key": "zendgo_cc49c7c58142a7d5841aea1173e8a6a3480a6742f112ea4b87130c2fb726ea07",
    "name": "Production Key",
    "is_active": true
  }
}
```

### List API Keys

```bash
curl http://localhost:3000/api/keys
```

### List Keys by User

```bash
curl "http://localhost:3000/api/keys?user_id=user_123"
```

### Get API Key Details

```bash
curl http://localhost:3000/api/keys/zendgo_xxxxx...
```

### Update API Key

```bash
curl -X PUT http://localhost:3000/api/keys/zendgo_xxxxx... \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Updated Production Key",
    "rate_limit": 2000,
    "rate_window": 7200
  }'
```

### Revoke API Key

```bash
curl -X DELETE http://localhost:3000/api/keys/zendgo_xxxxx...
```

### Delete API Key Permanently

```bash
curl -X DELETE http://localhost:3000/api/keys/zendgo_xxxxx.../permanent
```

---

## Session Management

### Create Session

```bash
curl -X POST http://localhost:3000/api/sessions \
  -H "X-API-Key: $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "phone_number": "6281234567890"
  }'
```

**Response**:
```json
{
  "success": true,
  "data": {
    "id": 1,
    "session_id": "6281234567890_1773456789",
    "phone_number": "6281234567890",
    "status": "pending"
  }
}
```

### List Sessions

```bash
curl http://localhost:3000/api/sessions \
  -H "X-API-Key: $API_KEY"
```

### Get Session Details

```bash
curl http://localhost:3000/api/sessions/6281234567890_1773456789 \
  -H "X-API-Key: $API_KEY"
```

### Get Session Status

```bash
curl http://localhost:3000/api/sessions/6281234567890_1773456789/status \
  -H "X-API-Key: $API_KEY"
```

### Generate Pairing Code

```bash
curl -X POST http://localhost:3000/api/sessions/6281234567890_1773456789/pair \
  -H "X-API-Key: $API_KEY"
```

**Response**:
```json
{
  "success": true,
  "data": {
    "session_id": "6281234567890_1773456789",
    "pairing_code": "ABCD-1234",
    "expires_in": 900
  },
  "instructions": [
    "Open WhatsApp Web on your phone",
    "Go to Settings > Linked Devices",
    "Tap 'Link a Device'",
    "Enter the pairing code when prompted"
  ]
}
```

### Disconnect Session

```bash
curl -X POST http://localhost:3000/api/sessions/6281234567890_1773456789/disconnect \
  -H "X-API-Key: $API_KEY"
```

### Delete Session

```bash
curl -X DELETE http://localhost:3000/api/sessions/6281234567890_1773456789 \
  -H "X-API-Key: $API_KEY"
```

---

## Send Messages

### Send Text Message

```bash
curl -X POST http://localhost:3000/api/messages/text \
  -H "X-API-Key: $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "message": "Hello from ZendGo!"
  }'
```

### Send Image Message

```bash
curl -X POST http://localhost:3000/api/messages/image \
  -H "X-API-Key: $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "image_url": "https://example.com/image.jpg",
    "caption": "Check out this product!"
  }'
```

### Send Video Message

```bash
curl -X POST http://localhost:3000/api/messages/video \
  -H "X-API-Key: $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "video_url": "https://example.com/video.mp4",
    "caption": "Watch this tutorial!"
  }'
```

### Send Document Message

```bash
curl -X POST http://localhost:3000/api/messages/document \
  -H "X-API-Key: $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "document_url": "https://example.com/invoice.pdf",
    "caption": "Your invoice for March 2026",
    "file_name": "Invoice_March2026.pdf"
  }'
```

### Send Audio Message

```bash
curl -X POST http://localhost:3000/api/messages/audio \
  -H "X-API-Key: $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "audio_url": "https://example.com/audio.mp3",
    "caption": "Listen to this podcast!"
  }'
```

### Send Location Message

```bash
curl -X POST http://localhost:3000/api/messages/location \
  -H "X-API-Key: $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "latitude": -6.2088,
    "longitude": 106.8456,
    "name": "Jakarta Office",
    "address": "Jl. Sudirman No. 123, Jakarta"
  }'
```

### Send Contact Message

```bash
curl -X POST http://localhost:3000/api/messages/contact \
  -H "X-API-Key: $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "display_name": "John Doe",
    "vcard": "BEGIN:VCARD\nVERSION:3.0\nFN:John Doe\nTEL;TYPE=CELL:+6281234567890\nEMAIL:john@example.com\nEND:VCARD"
  }'
```

### Send CTA Button Message

```bash
curl -X POST http://localhost:3000/api/messages/cta-button \
  -H "X-API-Key: $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "message": "How can we help you?",
    "footer": "Customer Service",
    "title": "Support Menu",
    "buttons": [
      {
        "id": "btn_1",
        "text": "Visit Website",
        "type": "cta_url",
        "url": "https://zendgo.web.id"
      },
      {
        "id": "btn_2",
        "text": "Call Us",
        "type": "call",
        "phone": "+6281234567890"
      },
      {
        "id": "btn_3",
        "text": "Copy Code",
        "type": "copy_code",
        "payload": "PROMO2026"
      }
    ]
  }'
```

### Send List Message

```bash
curl -X POST http://localhost:3000/api/messages/list \
  -H "X-API-Key: $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "6281234567890_1773456789",
    "recipient": "6289876543210",
    "title": "Restaurant Menu",
    "footer": "Enjoy your meal!",
    "button_text": "View Menu",
    "sections": [
      {
        "title": "Main Courses",
        "rows": [
          {
            "id": "nasi_goreng",
            "title": "Nasi Goreng",
            "description": "Fried rice with egg"
          },
          {
            "id": "mie_goreng",
            "title": "Mie Goreng",
            "description": "Fried noodles"
          }
        ]
      },
      {
        "title": "Drinks",
        "rows": [
          {
            "id": "es_teh",
            "title": "Ice Tea",
            "description": "Sweet iced tea"
          },
          {
            "id": "es_jeruk",
            "title": "Ice Orange",
            "description": "Fresh orange juice"
          }
        ]
      }
    ]
  }'
```

---

## Message History

### Get Message Logs

```bash
curl "http://localhost:3000/api/messages/history" \
  -H "X-API-Key: $API_KEY"
```

### Filter by Session

```bash
curl "http://localhost:3000/api/messages/history?session_id=6281234567890_1773456789" \
  -H "X-API-Key: $API_KEY"
```

### Filter by Recipient

```bash
curl "http://localhost:3000/api/messages/history?recipient=6289876543210" \
  -H "X-API-Key: $API_KEY"
```

### Filter by Message Type

```bash
curl "http://localhost:3000/api/messages/history?message_type=text" \
  -H "X-API-Key: $API_KEY"
```

### Filter by Status

```bash
curl "http://localhost:3000/api/messages/history?status=sent" \
  -H "X-API-Key: $API_KEY"
```

### With Pagination

```bash
curl "http://localhost:3000/api/messages/history?limit=20&offset=0" \
  -H "X-API-Key: $API_KEY"
```

### Get Message Detail

```bash
curl "http://localhost:3000/api/messages/history/16" \
  -H "X-API-Key: $API_KEY"
```

---

## Error Handling

### Verbose Output

```bash
curl -v -X POST http://localhost:3000/api/messages/text \
  -H "X-API-Key: $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"session_id":"xxx","recipient":"xxx","message":"Hello"}'
```

### Show Headers

```bash
curl -i -X POST http://localhost:3000/api/messages/text \
  -H "X-API-Key: $API_KEY" \
  -d '{"session_id":"xxx","recipient":"xxx","message":"Hello"}'
```

### Save Response to File

```bash
curl -X POST http://localhost:3000/api/messages/text \
  -H "X-API-Key: $API_KEY" \
  -d '{"session_id":"xxx","recipient":"xxx","message":"Hello"}' \
  -o response.json
```

### Pretty Print JSON

```bash
curl -s http://localhost:3000/api/sessions \
  -H "X-API-Key: $API_KEY" | jq .
```

---

## Complete Examples

### Full Workflow Script

```bash
#!/bin/bash

BASE_URL="http://localhost:3000"
API_KEY="zendgo_xxxxx..."

echo "=== ZendGo Complete Workflow ==="

# 1. Create API Key
echo -e "\n1. Creating API Key..."
API_RESPONSE=$(curl -s -X POST "$BASE_URL/api/keys" \
  -H "Content-Type: application/json" \
  -d '{"name":"Test Key","rate_limit":100}')
echo $API_RESPONSE | jq .

# Extract API key
API_KEY=$(echo $API_RESPONSE | jq -r '.data.api_key')
echo "API Key: $API_KEY"

# 2. Create Session
echo -e "\n2. Creating Session..."
SESSION_RESPONSE=$(curl -s -X POST "$BASE_URL/api/sessions" \
  -H "X-API-Key: $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"phone_number":"6281234567890"}')
echo $SESSION_RESPONSE | jq .

SESSION_ID=$(echo $SESSION_RESPONSE | jq -r '.data.session_id')
echo "Session ID: $SESSION_ID"

# 3. Generate Pairing Code
echo -e "\n3. Generating Pairing Code..."
curl -s -X POST "$BASE_URL/api/sessions/$SESSION_ID/pair" \
  -H "X-API-Key: $API_KEY" | jq .

echo -e "\n=== Workflow Complete ==="
echo "Next: Enter pairing code on WhatsApp"
```

### Bulk Message Sender

```bash
#!/bin/bash

API_KEY="zendgo_xxxxx..."
SESSION_ID="6281234567890_1773456789"

# Recipients list
RECIPIENTS=(
  "6289876543210"
  "6289876543211"
  "6289876543212"
)

MESSAGE="Hello from ZendGo bulk sender!"

for recipient in "${RECIPIENTS[@]}"; do
  echo "Sending to $recipient..."
  
  curl -s -X POST "http://localhost:3000/api/messages/text" \
    -H "X-API-Key: $API_KEY" \
    -H "Content-Type: application/json" \
    -d "{
      \"session_id\": \"$SESSION_ID\",
      \"recipient\": \"$recipient\",
      \"message\": \"$MESSAGE\"
    }" | jq .
  
  # Rate limiting: wait 1 second between messages
  sleep 1
done

echo "Bulk send complete!"
```

---

**Last Updated**: March 14, 2026  
**Version**: 1.0.0

---

*Powered by zendgo.web.id*
