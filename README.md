# ZendGo - WhatsApp Gateway

ZendGo is a WhatsApp Gateway built with Go (Gin) and Whatsmeow library, featuring pairing code authentication.

## Features

1. **Session Management**: Manage WhatsApp connection sessions
2. **Pairing Code**: Connect WhatsApp using pairing code (no QR scan needed)
3. **Send Messages**: Support for multiple message types:
   - Text messages
   - Images with custom captions
   - Videos with custom captions
   - Documents with custom captions
   - Audio messages
   - Location messages
   - Contact messages (VCard)
4. **API Key Management**: Secure authentication with API keys
5. **Rate Limiting**: Prevent abuse with configurable rate limits
6. **In-Memory Caching**: Fast data caching without Redis
7. **Error Handling**: Informative and debuggable errors
8. **Message Footer**: All messages include "Powered by zendgo.web.id"

## Technology Stack

- **Backend**: Go with Gin Framework
- **WhatsApp Library**: Whatsmeow
- **Database**: PostgreSQL
- **Caching**: In-memory caching

## Installation

### Prerequisites

- Go 1.21+
- PostgreSQL 13+

### 1. Clone and Install Dependencies

```bash
go mod download
```

### 2. Configure Environment

```bash
cp .env.example .env
# Edit .env with your configuration
```

### 3. Setup Database

```sql
CREATE DATABASE zendgo;
```

### 4. Run the Application

```bash
go run main.go
```

The server will start on port 3000 (or configured PORT).

## API Documentation

### Authentication

All protected endpoints require an API key. Include it in the header:
```
X-API-Key: your_api_key
```
or
```
Authorization: Bearer your_api_key
```

### Endpoints

#### Health Check
```
GET /health
```

#### API Key Management

**Create API Key**
```
POST /api/keys
Content-Type: application/json

{
  "name": "My API Key",
  "user_id": "user123",
  "rate_limit": 100,
  "rate_window": 3600
}
```

**List API Keys**
```
GET /api/keys?user_id=user123
```

**Get API Key**
```
GET /api/keys/:key
```

**Revoke API Key**
```
DELETE /api/keys/:key
```

**Update API Key**
```
PUT /api/keys/:key
Content-Type: application/json

{
  "name": "Updated Name",
  "rate_limit": 200,
  "rate_window": 7200
}
```

**Delete API Key (Permanent)**
```
DELETE /api/keys/:key/permanent
```

#### Session Management

**Create Session**
```
POST /api/sessions
X-API-Key: your_api_key
Content-Type: application/json

{
  "phone_number": "6281234567890"
}
```

Phone number format: Only digits with country code (no +, -, (), or spaces)

**Generate Pairing Code**
```
POST /api/sessions/:session_id/pair
X-API-Key: your_api_key
```

Response includes a pairing code to enter on WhatsApp Web.

**Get Session Status**
```
GET /api/sessions/:session_id
X-API-Key: your_api_key
```

**Get Connection Status**
```
GET /api/sessions/:session_id/status
X-API-Key: your_api_key
```

**Disconnect Session**
```
POST /api/sessions/:session_id/disconnect
X-API-Key: your_api_key
```

**Delete Session**
```
DELETE /api/sessions/:session_id
X-API-Key: your_api_key
```

#### Send Messages

**Send Text Message**
```
POST /api/messages/text
X-API-Key: your_api_key
Content-Type: application/json

{
  "session_id": "session_id_here",
  "recipient": "6281234567890",
  "message": "Hello from ZendGo!"
}
```

**Send Image Message**
```
POST /api/messages/image
X-API-Key: your_api_key
Content-Type: application/json

{
  "session_id": "session_id_here",
  "recipient": "6281234567890",
  "image_url": "https://example.com/image.jpg",
  "caption": "Check this out!"
}
```

**Send Video Message**
```
POST /api/messages/video
X-API-Key: your_api_key
Content-Type: application/json

{
  "session_id": "session_id_here",
  "recipient": "6281234567890",
  "video_url": "https://example.com/video.mp4",
  "caption": "Watch this!"
}
```

**Send Document Message**
```
POST /api/messages/document
X-API-Key: your_api_key
Content-Type: application/json

{
  "session_id": "session_id_here",
  "recipient": "6281234567890",
  "document_url": "https://example.com/doc.pdf",
  "caption": "Here's the document",
  "file_name": "document.pdf"
}
```

**Send Audio Message**
```
POST /api/messages/audio
X-API-Key: your_api_key
Content-Type: application/json

{
  "session_id": "session_id_here",
  "recipient": "6281234567890",
  "audio_url": "https://example.com/audio.mp3"
}
```

**Send Location Message**
```
POST /api/messages/location
X-API-Key: your_api_key
Content-Type: application/json

{
  "session_id": "session_id_here",
  "recipient": "6281234567890",
  "latitude": -6.2088,
  "longitude": 106.8456,
  "name": "Jakarta",
  "address": "Jakarta, Indonesia"
}
```

**Send Contact Message**
```
POST /api/messages/contact
X-API-Key: your_api_key
Content-Type: application/json

{
  "session_id": "session_id_here",
  "recipient": "6281234567890",
  "display_name": "John Doe",
  "vcard": "BEGIN:VCARD\nVERSION:3.0\nFN:John Doe\nTEL;TYPE=CELL:+6281234567890\nEND:VCARD"
}
```

**Get Message Logs**
```
GET /api/messages/logs?session_id=session_id_here&limit=50
X-API-Key: your_api_key
```

## Pairing Code Flow

1. Create a new session with your phone number
2. Generate a pairing code for the session
3. Open WhatsApp on your phone
4. Go to Settings > Linked Devices
5. Tap "Link a Device"
6. Enter the pairing code when prompted
7. Session status will update to "paired" when successful

## Phone Number Format

Phone numbers must be in international format with country code:
- ✅ `6281234567890` (Indonesia)
- ✅ `12025551234` (USA)
- ❌ `+6281234567890` (no + prefix)
- ❌ `081234567890` (must include country code)
- ❌ `+62 (812) 3456-7890` (no special characters)

## Rate Limiting

Default rate limit: 100 requests per hour per API key.
Configure via environment variables:
- `RATE_LIMIT_COUNT`: Number of requests allowed
- `RATE_LIMIT_WINDOW`: Time window in seconds

## Message Footer

All messages automatically include the footer:
```
Powered by zendgo.web.id
```

The footer appears 3 lines below the main message content.

## Error Handling

All API responses follow this format:

**Success:**
```json
{
  "success": true,
  "data": { ... },
  "message": "Operation successful"
}
```

**Error:**
```json
{
  "success": false,
  "error": "Error type",
  "message": "Detailed error description"
}
```

## License

MIT License

## Support

For issues and questions, please open an issue on the repository.

---

**Powered by zendgo.web.id**
